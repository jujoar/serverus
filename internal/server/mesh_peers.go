package server

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"serverus/internal/config"
	"serverus/internal/syncer"
)

// peerAddress validates a peer base URL and returns its normal form.
func peerAddress(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	return u.Scheme + "://" + u.Host, true
}

const badPeer = "address must be like http://host:port or https://host:port"

// readPeer reads {"address": ...}.
func readPeer(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req struct {
		Address string `json:"address"`
	}
	if !readJSON(w, r, &req) {
		return "", false
	}
	address, ok := peerAddress(req.Address)
	if !ok {
		writeError(w, http.StatusBadRequest, badPeer)
	}
	return address, ok
}

// samePeer compares a configured address, which may lack a scheme, to a normal one.
func samePeer(address string) func(string) bool {
	return func(other string) bool { return strings.EqualFold(syncer.BaseURL(other), address) }
}

func (s *server) addPeer(w http.ResponseWriter, r *http.Request) {
	address, ok := readPeer(w, r)
	if !ok {
		return
	}
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	current := s.cfg.Live().Peers
	if !slices.ContainsFunc(current, samePeer(address)) && len(current) >= maxPeers {
		writeError(w, http.StatusConflict, "too many peers")
		return
	}
	live, ok := s.changeSettings(w, func(l *config.Live) {
		if !slices.ContainsFunc(l.Peers, samePeer(address)) {
			l.Peers = append(l.Peers, address)
		}
	})
	if !ok {
		return
	}
	s.triggerSync()
	writeJSON(w, http.StatusOK, map[string]any{"peers": live.Peers})
}

// removePeer also forgets what was learned at the address, which would
// otherwise still be synced with.
func (s *server) removePeer(w http.ResponseWriter, r *http.Request) {
	address, ok := readPeer(w, r)
	if !ok {
		return
	}
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	ctx := context.WithoutCancel(r.Context())
	stored, err := s.store.ListPeers(ctx)
	if err != nil {
		internalError(w, err)
		return
	}
	found := slices.ContainsFunc(s.cfg.Live().Peers, samePeer(address))
	for _, p := range stored {
		if samePeer(address)(p.Address) {
			found = true
			if err := s.store.DeletePeer(ctx, p.NodeID); err != nil {
				internalError(w, err)
				return
			}
		}
	}
	if !found {
		writeError(w, http.StatusNotFound, "peer not found")
		return
	}
	live, ok := s.changeSettings(w, func(l *config.Live) {
		l.Peers = slices.DeleteFunc(l.Peers, samePeer(address))
	})
	if ok {
		writeJSON(w, http.StatusOK, map[string]any{"peers": append([]string{}, live.Peers...)})
	}
}
