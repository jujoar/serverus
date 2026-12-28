package server

import (
	"crypto/sha256"
	"errors"
	"net"
	"net/http"
	"regexp"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/mesh"
)

var validRequestID = regexp.MustCompile(`^[A-Za-z0-9-]{16,64}$`)

// cancelHeader carries the token that authorizes withdrawing a request.
const cancelHeader = "X-Serverus-Cancel-Token"

type joinRequestBody struct {
	RequestID  string `json:"request_id"`
	NodeName   string `json:"node_name"`
	SyncMode   string `json:"sync_mode"`
	Commitment []byte `json:"commitment"` // SHA-256(pub_key || commitment_nonce)
}

type joinReveal struct {
	PubKey          []byte `json:"pub_key"`
	CommitmentNonce []byte `json:"commitment_nonce"`
}

type joinRequestReply struct {
	RequestID   string    `json:"request_id"`
	PeerPubKey  []byte    `json:"peer_pub_key"`
	NetworkName string    `json:"network_name"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type joinOutcome struct {
	Status            string `json:"status"`
	EncryptedJoinCode []byte `json:"encrypted_join_code,omitempty"`
	Nonce             []byte `json:"nonce,omitempty"`
}

// createJoinRequest is open to anyone on the network: it grants nothing until an
// admin approves it.
func (s *server) createJoinRequest(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.HasNetwork() {
		writeError(w, http.StatusServiceUnavailable, "that device is not in a network")
		return
	}
	var req joinRequestBody
	if !requireJSON(w, r) || !readJSON(w, r, &req) {
		return
	}
	name, ok := validName(w, "node_name", req.NodeName)
	if !ok {
		return
	}
	if !config.ValidSyncMode(req.SyncMode) || !validRequestID.MatchString(req.RequestID) ||
		len(req.Commitment) != sha256.Size {
		writeError(w, http.StatusBadRequest, "invalid sync_mode, request_id or commitment")
		return
	}
	// Our key is fixed now, before the other side reveals its own.
	key, err := mesh.NewEphemeralKeyPair()
	if err != nil {
		internalError(w, err)
		return
	}
	remote, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		remote = r.RemoteAddr
	}
	expires, err := s.joins.add(inboundJoin{ID: req.RequestID, NodeName: name, SyncMode: req.SyncMode,
		RemoteAddr: remote, commitment: req.Commitment, key: key})
	if err != nil {
		writeJoinError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, joinRequestReply{RequestID: req.RequestID,
		PeerPubKey: key.PublicKey().Bytes(), NetworkName: s.cfg.NetworkName, ExpiresAt: expires})
}

// revealJoinRequest completes a request: only now does an admin hear of it.
func (s *server) revealJoinRequest(w http.ResponseWriter, r *http.Request) {
	var req joinReveal
	if !requireJSON(w, r) || !readJSON(w, r, &req) {
		return
	}
	j, err := s.joins.reveal(r.PathValue("id"), req.PubKey, req.CommitmentNonce)
	if err != nil {
		writeJoinError(w, err)
		return
	}
	s.notify(r.Context(), db.Notification{TargetRole: db.RoleAdmin, Kind: db.KindJoinRequest,
		Title: "Request to join the network", LinkTab: "network",
		Body: j.NodeName + " wants to join. Compare its verification code before approving."})
	writeJSON(w, http.StatusOK, map[string]string{"status": db.RequestPending})
}

func (s *server) cancelJoinRequest(w http.ResponseWriter, r *http.Request) {
	if err := s.joins.cancel(r.PathValue("id"), r.Header.Get(cancelHeader)); err != nil {
		writeJoinError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}

func (s *server) joinRequestStatus(w http.ResponseWriter, r *http.Request) {
	status, encrypted, nonce, ok := s.joins.collect(r.PathValue("id"))
	if !ok {
		writeJoinError(w, errJoinUnknown)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, joinOutcome{Status: status, EncryptedJoinCode: encrypted, Nonce: nonce})
}

func (s *server) listJoinRequests(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"requests": s.joins.pending()})
}

func (s *server) reviewJoinRequest(approve bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code, status := "", db.RequestDenied
		if approve {
			if code = s.joinCode(); code == "" {
				writeError(w, http.StatusConflict, "this node is not in a network")
				return
			}
			status = db.RequestApproved
		}
		if err := s.joins.review(r.PathValue("id"), code); err != nil {
			writeJoinError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": status})
	}
}

func writeJoinError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errJoinUnknown):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, errJoinMismatch), errors.Is(err, errJoinToken):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, errJoinReviewed), errors.Is(err, errJoinDuplicate):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, errJoinFull):
		writeError(w, http.StatusTooManyRequests, err.Error())
	default:
		internalError(w, err)
	}
}
