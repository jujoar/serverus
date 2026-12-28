package server

import (
	"context"
	"net/http"
	"time"

	"serverus/internal/db"
	"serverus/internal/mesh"
)

// joinPoll is the part of a peer's answer that only says how a request stands.
type joinPoll struct {
	Status string `json:"status"`
}

// The joining node's side of "request to join". Its one pending request is held
// in memory and guarded by setupMu.
type outboundJoin struct {
	id, peerURL string
	secret      []byte
	joinCode    string // once approved
	setup       nodeSetup
	expires     time.Time
}

func (s *server) requestJoin(w http.ResponseWriter, r *http.Request) {
	if !s.meshSetupOpen(w, r) {
		return
	}
	defer s.setupMu.Unlock()
	var req struct {
		PeerURL  string `json:"peer_url"`
		NodeName string `json:"node_name"`
		SongsDir string `json:"songs_dir"`
		SyncMode string `json:"sync_mode"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	peer, ok := peerAddress(req.PeerURL)
	if !ok {
		writeError(w, http.StatusBadRequest, badPeer)
		return
	}
	setup := nodeSetup{SongsDir: req.SongsDir, NodeName: req.NodeName, SyncMode: req.SyncMode}
	cfg, ok := s.newNodeConfig(w, &setup) // validates, and resolves the defaults
	if !ok {
		return
	}
	setup.NodeName = cfg.NodeName
	key, err := mesh.NewEphemeralKeyPair()
	if err != nil {
		internalError(w, err)
		return
	}
	hash, nonce, err := mesh.NewCommitment(key.PublicKey().Bytes())
	if err != nil {
		internalError(w, err)
		return
	}
	s.withdrawOutbound(r.Context()) // a new request replaces the old one
	id := mesh.NewUUID()
	var reply joinRequestReply
	status, err := callPeer(r.Context(), http.MethodPost, peer+"/api/mesh/join-requests", joinRequestBody{
		RequestID: id, NodeName: setup.NodeName, SyncMode: setup.SyncMode, Commitment: hash,
	}, http.StatusAccepted, &reply)
	switch {
	case status == http.StatusTooManyRequests:
		writeError(w, http.StatusTooManyRequests, "that device has too many join requests, try again later")
		return
	case status == http.StatusServiceUnavailable:
		writeError(w, http.StatusBadGateway, "that device is not in a network")
		return
	case err != nil || status != http.StatusAccepted:
		writeError(w, http.StatusBadGateway, "could not reach a Serverus network at that address")
		return
	}
	secret, err := mesh.ComputeSharedSecret(key, reply.PeerPubKey)
	if err != nil {
		writeError(w, http.StatusBadGateway, "that device sent an invalid key")
		return
	}
	var revealed joinPoll
	status, err = callPeer(r.Context(), http.MethodPost, peer+"/api/mesh/join-requests/"+id+"/reveal",
		joinReveal{PubKey: key.PublicKey().Bytes(), CommitmentNonce: nonce}, http.StatusOK, &revealed)
	if err != nil || status != http.StatusOK {
		writeError(w, http.StatusBadGateway, "that device did not accept the request, try again")
		return
	}
	s.outbound = &outboundJoin{id: id, peerURL: peer, secret: secret, setup: setup,
		expires: time.Now().Add(joinTTL)}
	writeJSON(w, http.StatusOK, map[string]string{"request_id": id, "status": db.RequestPending,
		"verification_code": mesh.DeriveVerificationCode(secret, id), "network_name": reply.NetworkName})
}

// requestJoinStatus asks the peer for the outcome, and joins once approved.
func (s *server) requestJoinStatus(w http.ResponseWriter, r *http.Request) {
	if !s.lockSetup(w, r) {
		return
	}
	defer s.setupMu.Unlock()
	o := s.outbound
	if o == nil {
		writeError(w, http.StatusNotFound, "no join request in progress")
		return
	}
	answer := func(status string) {
		if status != db.RequestPending {
			s.clearOutbound()
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": status})
	}
	if o.joinCode == "" {
		if !time.Now().Before(o.expires) {
			answer("expired")
			return
		}
		var out joinOutcome
		status, err := callPeer(r.Context(), http.MethodGet, o.peerURL+"/api/mesh/join-requests/"+o.id,
			nil, http.StatusOK, &out)
		switch {
		case status == http.StatusNotFound:
			answer("expired")
			return
		case err != nil || status != http.StatusOK: // unreachable for now
			answer(db.RequestPending)
			return
		case out.Status != db.RequestApproved:
			answer(out.Status)
			return
		}
		// Kept: the peer hands it out once, and joining may need another try.
		o.joinCode, err = mesh.DecryptJoinCode(o.secret, o.id, out.EncryptedJoinCode, out.Nonce)
		if err != nil {
			s.clearOutbound()
			writeError(w, http.StatusBadGateway, "the approval could not be verified, send a new request")
			return
		}
	}
	code, err := mesh.Decode(o.joinCode)
	if err != nil {
		s.clearOutbound()
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	setup := o.setup
	cfg, ok := s.newNodeConfig(w, &setup)
	if !ok {
		return
	}
	cfg.NetworkID, cfg.NetworkName, cfg.NetworkKey = code.NetworkID, code.NetworkName, code.NetworkKey
	cfg.Peers = []string{o.peerURL}
	s.activateJoin(w, r, cfg, setup, cfg.Peers,
		"approved, but no admin account could be synced from the network yet; retrying",
		map[string]any{"status": "joined"})
	if s.savedMode.Load() != nil {
		s.clearOutbound()
	}
}

func (s *server) cancelRequestJoin(w http.ResponseWriter, r *http.Request) {
	if !s.meshSetupOpen(w, r) {
		return
	}
	defer s.setupMu.Unlock()
	s.withdrawOutbound(r.Context())
	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}

// withdrawOutbound tells the peer to forget the pending request, best-effort
// since it expires anyway, and clears it. The caller holds setupMu.
func (s *server) withdrawOutbound(ctx context.Context) {
	if o := s.outbound; o != nil {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		var out joinPoll
		if _, err := callPeer(ctx, http.MethodDelete, o.peerURL+"/api/mesh/join-requests/"+o.id, nil,
			http.StatusOK, &out, cancelHeader, mesh.CancelToken(o.secret, o.id)); err != nil {
			s.logger.Debug("join request not withdrawn", "err", err)
		}
		s.clearOutbound()
	}
}

// clearOutbound wipes the pending request. The caller holds setupMu.
func (s *server) clearOutbound() {
	if s.outbound != nil {
		clear(s.outbound.secret)
		s.outbound = nil
	}
}
