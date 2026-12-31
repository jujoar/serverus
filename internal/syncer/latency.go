package syncer

import (
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"sync"
	"time"

	"serverus/internal/db"
)

const (
	pingCooldown = 2 * time.Second // requests this soon after a measurement reuse it
	maxPingBytes = 4 << 10
)

var pingTimeout = 4 * time.Second // a variable for tests

// Latency is the last round trip measured to a peer.
type Latency struct {
	MS        *int64 // nil: the peer did not answer
	CheckedAt time.Time
}

type pinger struct {
	mu      sync.Mutex
	results map[string]Latency // by node ID; replaced, never changed
	busy    bool
	last    time.Time // end of the last measurement
}

// Latencies returns the last measurements by node ID, and whether new ones are
// under way.
func (s *Syncer) Latencies() (map[string]Latency, bool) {
	s.ping.mu.Lock()
	defer s.ping.mu.Unlock()
	return maps.Clone(s.ping.results), s.ping.busy
}

// Ping measures every known peer in the background and returns at once. Calls
// made while that runs, or just after, are merged into it.
func (s *Syncer) Ping() {
	if !s.cfg.HasNetwork() || s.cfg.NodeID == "" {
		return
	}
	s.ping.mu.Lock()
	defer s.ping.mu.Unlock()
	if s.ping.busy || time.Since(s.ping.last) < pingCooldown {
		return
	}
	s.ping.busy = true
	go s.pingPeers()
}

// pingPeers measures all peers at once, so that one that is off delays no other.
// It is bounded by pingTimeout.
func (s *Syncer) pingPeers() {
	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()
	peers, err := s.store.ListPeers(ctx)

	var results map[string]Latency
	var mu sync.Mutex
	if err == nil {
		results = map[string]Latency{}
		var wg sync.WaitGroup
		for _, p := range peers {
			if p.NodeID == s.cfg.NodeID {
				continue
			}
			wg.Go(func() {
				latency := s.measure(ctx, p)
				mu.Lock()
				defer mu.Unlock()
				results[p.NodeID] = latency
			})
		}
		wg.Wait()
	} else {
		s.logger.Warn("latency check failed", "err", err)
	}

	s.ping.mu.Lock()
	defer s.ping.mu.Unlock()
	if results != nil {
		s.ping.results = results
	}
	s.ping.busy, s.ping.last = false, time.Now()
}

// measure times a signed ping. An answer from another node, which now has the
// address, does not count.
func (s *Syncer) measure(ctx context.Context, p db.Peer) Latency {
	start := time.Now()
	resp, _, err := s.get(ctx, p, "/api/mesh/ping", nil)
	if err != nil {
		return Latency{CheckedAt: time.Now()}
	}
	defer resp.Body.Close()
	var pong struct {
		NodeID string `json:"node_id"`
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, maxPingBytes)).Decode(&pong)
	elapsed := time.Since(start).Milliseconds()
	if err != nil || resp.StatusCode != http.StatusOK || pong.NodeID != p.NodeID {
		return Latency{CheckedAt: time.Now()}
	}
	return Latency{MS: &elapsed, CheckedAt: time.Now()}
}
