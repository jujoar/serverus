package server

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/syncer"
)

type pingStub struct {
	meshSyncer
	pings   int
	results map[string]syncer.Latency
}

func (p *pingStub) Ping() { p.pings++ }
func (p *pingStub) Latencies() (map[string]syncer.Latency, bool) {
	return p.results, p.pings > 0
}

func TestMeshLatency(t *testing.T) {
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	for _, id := range []string{"up", "down", "new"} {
		if err := store.UpsertPeer(context.Background(), db.Peer{NodeID: id, Name: id, Address: "http://" + id}); err != nil {
			t.Fatal(err)
		}
	}
	zero := int64(0) // a round trip under a millisecond is still sent
	stub := &pingStub{results: map[string]syncer.Latency{
		"up": {MS: &zero, CheckedAt: time.Now()}, "down": {CheckedAt: time.Now()},
	}}
	cfg := &config.Config{Mode: config.ModeNode, NodeID: "self", NetworkID: "net", NetworkKey: "key"}
	h := New(cfg, store, func(s *server) { s.syncer = stub })
	_, user := newSession(t, store, "player", db.RoleUser, time.Hour)
	_, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)

	wantStatus(t, send(h, "POST", "/api/mesh/latency", "", ""), http.StatusUnauthorized)
	wantStatus(t, send(h, "POST", "/api/mesh/latency", user, ""), http.StatusForbidden)
	if stub.pings != 0 {
		t.Fatal("pinged without permission")
	}
	wantStatus(t, send(h, "POST", "/api/mesh/latency", admin, ""), http.StatusAccepted)

	rec := send(h, "GET", "/api/mesh/info", admin, "")
	wantStatus(t, rec, http.StatusOK)
	var info struct {
		Probing bool             `json:"latency_probing"`
		Peers   []map[string]any `json:"peers"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil || !info.Probing || stub.pings != 1 {
		t.Fatalf("info = %s (%v)", rec.Body, err)
	}
	for _, p := range info.Peers {
		ms, hasMS := p["latency_ms"]
		_, checked := p["latency_checked_at"]
		id := p["node_id"]
		if hasMS != (id == "up") || checked != (id != "new") || (id == "up" && ms != float64(0)) {
			t.Errorf("%v: %v", id, p)
		}
	}
}
