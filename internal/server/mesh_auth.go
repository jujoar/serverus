package server

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"serverus/internal/mesh"
)

// The body must be buffered before the sender can be verified, so its size, its
// arrival time and the number buffered at once are all capped.
const (
	maxPeerBody  = 1 << 20
	maxPeerReads = 16
)

var (
	peerBodyTimeout = 10 * time.Second // a variable for tests
	peerReadSlots   = make(chan struct{}, maxPeerReads)
)

type peerKey struct{}

var errReplayed = errors.New("replayed request")

// peerNodeID is the authenticated sender of a request behind RequirePeerAuth.
func peerNodeID(ctx context.Context) string {
	id, _ := ctx.Value(peerKey{}).(string)
	return id
}

// RequirePeerAuth admits requests signed with this node's network key.
func (s *server) RequirePeerAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key, err := mesh.DecodeKey(s.cfg.NetworkKey)
		if err != nil || !s.cfg.HasNetwork() || s.cfg.NodeID == "" {
			writeError(w, http.StatusServiceUnavailable, "mesh network is not configured")
			return
		}
		body, err := readPeerBody(w, r)
		if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		} else if err != nil {
			writeError(w, http.StatusBadRequest, "cannot read request body")
			return
		}
		now := time.Now()
		nodeID, err := mesh.VerifyRequest(r, s.cfg.NetworkID, key, body, now)
		if err == nil && !s.peerNonces.Add(r.Header.Get(mesh.HeaderNonce), now) {
			err = errReplayed
		}
		if err != nil {
			s.logger.Warn("peer authentication failed", "remote", r.RemoteAddr, "reason", err)
			writeError(w, http.StatusUnauthorized, "peer authentication failed")
			return
		}
		if nodeID == s.cfg.NodeID {
			writeError(w, http.StatusBadRequest, "a node cannot peer with itself")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next(w, r.WithContext(context.WithValue(r.Context(), peerKey{}, nodeID)))
	}
}

// readPeerBody buffers the body of a not yet authenticated request.
func readPeerBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	select {
	case peerReadSlots <- struct{}{}:
		defer func() { <-peerReadSlots }()
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	// Writers without deadline support, as in tests, return an error to ignore.
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(peerBodyTimeout))
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPeerBody))
	if err == nil {
		// Left set on failure, so that the rest of a slow body is not awaited.
		_ = rc.SetReadDeadline(time.Time{})
	}
	return body, err
}

// meshPing lets a peer check the link and learn who answers.
func (s *server) meshPing(w http.ResponseWriter, r *http.Request) {
	live := s.cfg.Live()
	writeJSON(w, http.StatusOK, map[string]string{
		"node_id":    s.cfg.NodeID,
		"node_name":  live.NodeName,
		"network_id": s.cfg.NetworkID,
		"sync_mode":  live.SyncMode,
		"time":       time.Now().UTC().Format(time.RFC3339Nano),
	})
}
