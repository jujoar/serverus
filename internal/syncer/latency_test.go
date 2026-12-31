package syncer

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/mesh"
)

func TestPingPeers(t *testing.T) {
	old := pingTimeout
	pingTimeout = time.Second
	defer func() { pingTimeout = old }()

	ctx := context.Background()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	cfg := &config.Config{Mode: config.ModeNode, NodeID: "self", NetworkID: "net",
		NetworkKey: mesh.NewNetworkKey(), Server: &config.ServerConfig{}}
	sy := newSyncer(cfg, store, slog.New(slog.NewTextHandler(io.Discard, nil)))

	key, err := mesh.DecodeKey(cfg.NetworkKey)
	if err != nil {
		t.Fatal(err)
	}
	// peer answers a signed ping as nodeID, after delay.
	peer := func(nodeID string, delay time.Duration) string {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, err := mesh.VerifyRequest(r, "net", key, nil, time.Now()); err != nil || r.URL.Path != "/api/mesh/ping" {
				t.Errorf("bad ping %s: %v", r.URL.Path, err)
			}
			select {
			case <-time.After(delay):
				_, _ = io.WriteString(w, `{"node_id":"`+nodeID+`"}`)
			case <-r.Context().Done():
			}
		}))
		t.Cleanup(srv.Close)
		return srv.URL
	}
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()

	const delay = 150 * time.Millisecond
	for id, address := range map[string]string{
		"fast": peer("fast", 0), "slow": peer("slow", delay), "hung": peer("hung", time.Minute),
		"moved": peer("someone-else", 0), "closed": closed.URL,
	} {
		if err := store.UpsertPeer(ctx, db.Peer{NodeID: id, Address: address}); err != nil {
			t.Fatal(err)
		}
	}

	start := time.Now()
	sy.Ping()
	sy.Ping() // merged into the first
	if _, busy := sy.Latencies(); !busy || time.Since(start) > 500*time.Millisecond {
		t.Errorf("Ping waited for the peers, or is not busy: %v", time.Since(start))
	}
	wait := func() map[string]Latency {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			got, busy := sy.Latencies()
			if !busy {
				return got
			}
			if time.Now().After(deadline) {
				t.Fatal("measurement did not end")
			}
		}
	}
	got := wait()
	if len(got) != 5 {
		t.Fatalf("results = %+v", got)
	}
	for _, id := range []string{"fast", "slow"} {
		if got[id].MS == nil || got[id].CheckedAt.IsZero() {
			t.Fatalf("%s = %+v", id, got[id])
		}
	}
	if fast, slow := *got["fast"].MS, *got["slow"].MS; fast < 0 || slow < delay.Milliseconds()-20 || fast >= slow {
		t.Errorf("fast %d ms, slow %d ms", fast, slow)
	}
	for _, id := range []string{"hung", "moved", "closed"} {
		if got[id].MS != nil || got[id].CheckedAt.IsZero() {
			t.Errorf("%s = %+v, want unreachable", id, got[id])
		}
	}

	// Just measured: another request does not ping the peers again.
	sy.Ping()
	if _, busy := sy.Latencies(); busy {
		t.Error("measured again within the cooldown")
	}
}
