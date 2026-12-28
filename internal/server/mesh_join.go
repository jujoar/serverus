package server

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"serverus/internal/auth"
	"serverus/internal/db"
	"serverus/internal/mesh"
	"serverus/internal/syncer"
)

const joinTimeout = 20 * time.Second

func (s *server) joinNetwork(w http.ResponseWriter, r *http.Request) {
	if !s.meshSetupOpen(w, r) {
		return
	}
	defer s.setupMu.Unlock()
	var req struct {
		nodeSetup
		JoinCode string   `json:"join_code"`
		Peers    []string `json:"peers"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	code, err := mesh.Decode(req.JoinCode)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.AdminUsername = strings.TrimSpace(req.AdminUsername)
	fallback := req.AdminUsername != "" || req.AdminPassword != ""
	if fallback && !validCredentials(w, req.AdminUsername, req.AdminPassword) {
		return
	}
	var peers []string
	for _, raw := range req.Peers {
		address, ok := peerAddress(raw)
		if !ok {
			writeError(w, http.StatusBadRequest, badPeer)
			return
		}
		if !slices.ContainsFunc(peers, samePeer(address)) {
			peers = append(peers, address)
		}
	}
	if len(peers) > maxPeers {
		writeError(w, http.StatusBadRequest, "too many peers")
		return
	}
	cfg, ok := s.newNodeConfig(w, &req.nodeSetup)
	if !ok {
		return
	}
	cfg.NetworkID, cfg.NetworkName, cfg.NetworkKey = code.NetworkID, code.NetworkName, code.NetworkKey
	cfg.Peers = peers

	addresses := slices.Clone(peers)
	for _, node := range s.discovered() {
		if node.NetworkID == code.NetworkID && len(addresses) < maxPeers {
			addresses = append(addresses, node.URL)
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), joinTimeout)
	defer cancel()
	reached := syncer.Bootstrap(ctx, cfg, s.store, s.logger, addresses)

	// Without an admin, from a peer or given here, nobody could manage the node.
	admins, err := s.store.CountActiveAdmins(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	hash := ""
	if !reached || admins == 0 {
		if !fallback {
			writeError(w, http.StatusUnprocessableEntity,
				"no admin account received from a peer: admin_username and admin_password are required")
			return
		}
		_, taken, err := s.store.GetUserByUsername(r.Context(), req.AdminUsername)
		if err == nil && !taken {
			hash, err = auth.HashPassword(req.AdminPassword)
		} else if err == nil && admins == 0 {
			writeError(w, http.StatusConflict, db.ErrUsernameTaken.Error())
			return
		}
		if err != nil {
			internalError(w, err)
			return
		}
	}
	s.finishSetup(w, r, cfg, req.nodeSetup, hash, s.store.CreateFallbackAdmin,
		map[string]any{"peer_reached": reached})
}
