package server

import (
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"serverus/internal/config"
	"serverus/internal/discovery"
	"serverus/internal/mesh"
	"serverus/internal/syncer"
)

const (
	maxPeers     = 32
	maxNameRunes = 64
)

type lanDiscovery interface{ Nodes() []discovery.Node }

// WithDiscovery lists the nodes found on the LAN; nil means none.
func WithDiscovery(d *discovery.Service) Option {
	return func(s *server) {
		if d != nil {
			s.discovery = d
		}
	}
}

// WithReload is called once a network has been created or joined, so that the
// new settings apply without a manual restart. It must not block.
func WithReload(reload func()) Option {
	return func(s *server) { s.reload = reload }
}

func (s *server) discovered() []discovery.Node {
	if s.discovery == nil {
		return []discovery.Node{}
	}
	return s.discovery.Nodes()
}

// meshDiscover is open while there is no account to sign in with.
func (s *server) meshDiscover(w http.ResponseWriter, r *http.Request) {
	list := func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"nodes": s.discovered()})
	}
	if s.mode() == config.ModeUnconfigured {
		list(w, r)
		return
	}
	s.RequireAuth(list)(w, r)
}

type peerView struct {
	NodeID     string    `json:"node_id"`
	NodeName   string    `json:"node_name"`
	Address    string    `json:"address"`
	SyncMode   string    `json:"sync_mode"`
	Status     string    `json:"status"`
	LastSeenAt time.Time `json:"last_seen_at"`
	LastSyncAt time.Time `json:"last_sync_at"`
	// Absent if the peer did not answer or has not been measured; the time
	// tells which.
	LatencyMS        *int64    `json:"latency_ms,omitempty"`
	LatencyCheckedAt time.Time `json:"latency_checked_at,omitzero"`
}

// meshInfo includes the Join Code, so it is for admins only.
func (s *server) meshInfo(w http.ResponseWriter, r *http.Request) {
	stored, err := s.store.ListPeers(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	var latencies map[string]syncer.Latency
	var probing bool
	if s.syncer != nil {
		latencies, probing = s.syncer.Latencies()
	}
	peers := make([]peerView, 0, len(stored))
	for _, p := range stored {
		latency := latencies[p.NodeID]
		peers = append(peers, peerView{NodeID: p.NodeID, NodeName: p.Name, Address: p.Address,
			SyncMode: p.SyncMode, Status: p.Status, LastSeenAt: p.LastSeenAt, LastSyncAt: p.LastSyncAt,
			LatencyMS: latency.MS, LatencyCheckedAt: latency.CheckedAt})
	}
	live := s.cfg.Live()
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"node_id": s.cfg.NodeID, "node_name": live.NodeName, "network_id": s.cfg.NetworkID,
		"network_name": s.cfg.NetworkName, "sync_mode": live.SyncMode, "join_code": s.joinCode(),
		"static_peers": append([]string{}, live.Peers...), "peers": peers, "discovered_lan": s.discovered(),
		"latency_probing": probing,
	})
}

// joinCode is empty for a node without a network.
func (s *server) joinCode() string {
	if !s.cfg.HasNetwork() {
		return ""
	}
	return mesh.JoinCode{NetworkID: s.cfg.NetworkID, NetworkName: s.cfg.NetworkName,
		NetworkKey: s.cfg.NetworkKey}.Encode()
}

// changeSettings applies change to the running node and saves it to the config
// file, writing the error response on failure. The caller holds setupMu.
func (s *server) changeSettings(w http.ResponseWriter, change func(*config.Live)) (config.Live, bool) {
	if !s.cfg.HasNetwork() {
		writeError(w, http.StatusConflict, "this node is not in a network")
		return config.Live{}, false
	}
	if s.configPath == "" {
		writeError(w, http.StatusServiceUnavailable, "settings cannot be saved")
		return config.Live{}, false
	}
	live := s.cfg.Live()
	change(&live)
	// Saved over the file, not the running config, which has env overrides applied.
	file, err := config.Load(s.configPath)
	if err == nil {
		file.NodeName, file.SyncMode, file.Peers = live.NodeName, live.SyncMode, live.Peers
		err = config.Save(s.configPath, *file)
	}
	if err != nil {
		internalError(w, err)
		return config.Live{}, false
	}
	s.cfg.SetLive(live)
	return live, true
}

func (s *server) triggerSync() {
	if s.syncer != nil {
		s.syncer.Trigger()
	}
}

// validName trims a node or network name, writing a 400 if it is unusable.
func validName(w http.ResponseWriter, field, name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxNameRunes || strings.ContainsFunc(name, unicode.IsControl) {
		writeError(w, http.StatusBadRequest, field+" must have 1 to 64 printable characters")
		return "", false
	}
	return name, true
}

func (s *server) meshSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NodeName *string `json:"node_name"`
		SyncMode *string `json:"sync_mode"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.NodeName != nil {
		name, ok := validName(w, "node_name", *req.NodeName)
		if !ok {
			return
		}
		req.NodeName = &name
	}
	if req.SyncMode != nil && !config.ValidSyncMode(*req.SyncMode) {
		writeError(w, http.StatusBadRequest, "sync_mode must be read_write or read_only")
		return
	}
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	live, ok := s.changeSettings(w, func(l *config.Live) {
		if req.NodeName != nil {
			l.NodeName = *req.NodeName
		}
		if req.SyncMode != nil {
			l.SyncMode = *req.SyncMode
		}
	})
	if !ok {
		return
	}
	publisher := s.cfg.NodeID
	if live.SyncMode == config.SyncReadOnly {
		publisher = ""
	}
	s.store.SetPublisher(publisher)
	s.triggerSync()
	writeJSON(w, http.StatusOK, map[string]string{"node_name": live.NodeName, "sync_mode": live.SyncMode})
}
