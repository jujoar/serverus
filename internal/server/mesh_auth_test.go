package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/mesh"
)

func meshConfig() *config.Config {
	return &config.Config{Mode: config.ModeNode, NodeID: "local", NodeName: "PC",
		NetworkID: "net", NetworkKey: mesh.NewNetworkKey()}
}

func TestMeshPing(t *testing.T) {
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	cfg := meshConfig()
	h := New(cfg, store, WithLogger(slog.New(slog.DiscardHandler)))
	key, _ := mesh.DecodeKey(cfg.NetworkKey)
	other, _ := mesh.DecodeKey(mesh.NewNetworkKey())

	ping := func(h http.Handler, key []byte, at time.Time, tamper func(*http.Request)) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/api/mesh/ping", nil)
		mesh.SignRequest(req, "net", "remote", key, nil, at)
		if tamper != nil {
			tamper(req)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}

	w := ping(h, key, time.Now(), nil)
	var got map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != 200 {
		t.Fatalf("ping = %d %s", w.Code, w.Body)
	}
	if got["node_id"] != "local" || got["node_name"] != "PC" || got["network_id"] != "net" ||
		got["sync_mode"] != "read_write" || got["time"] == "" || len(got) != 5 {
		t.Errorf("ping body = %v", got)
	}

	for name, w := range map[string]*httptest.ResponseRecorder{
		"unsigned":  ping(h, key, time.Now(), func(r *http.Request) { r.Header = http.Header{} }),
		"wrong key": ping(h, other, time.Now(), nil),
		"expired":   ping(h, key, time.Now().Add(-6*time.Minute), nil),
		"tampered":  ping(h, key, time.Now(), func(r *http.Request) { r.Header.Set(mesh.HeaderNode, "evil") }),
		"query":     ping(h, key, time.Now(), func(r *http.Request) { r.URL.RawQuery = "a=1" }),
	} {
		if w.Code != 401 || !strings.Contains(w.Body.String(), `"error"`) {
			t.Errorf("%s = %d %s", name, w.Code, w.Body)
		}
	}

	var signed http.Header
	if w := ping(h, key, time.Now(), func(r *http.Request) { signed = r.Header.Clone() }); w.Code != 200 {
		t.Fatalf("before replay = %d", w.Code)
	}
	if w := ping(h, key, time.Now(), func(r *http.Request) { r.Header = signed }); w.Code != 401 {
		t.Errorf("replay = %d", w.Code)
	}

	for name, cfg := range map[string]*config.Config{
		"no network": {Mode: config.ModeServer},
		"bad key":    {NodeID: "local", NetworkID: "net", NetworkKey: "short"},
	} {
		if w := ping(New(cfg, store), key, time.Now(), nil); w.Code != 503 {
			t.Errorf("%s = %d", name, w.Code)
		}
	}
}

func TestRequirePeerAuthBody(t *testing.T) {
	cfg := meshConfig()
	s := &server{cfg: cfg, logger: slog.New(slog.DiscardHandler)}
	key, _ := mesh.DecodeKey(cfg.NetworkKey)
	h := s.RequirePeerAuth(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Write([]byte(peerNodeID(r.Context()) + ":" + string(body)))
	})

	for _, tt := range []struct {
		body, sent string
		code       int
	}{
		{"hello", "hello", 200},
		{"hello", "hellO", 401},
		{strings.Repeat("a", maxPeerBody+1), strings.Repeat("a", maxPeerBody+1), 413},
	} {
		req := httptest.NewRequest("POST", "/x", strings.NewReader(tt.sent))
		mesh.SignRequest(req, "net", "remote", key, []byte(tt.body), time.Now())
		w := httptest.NewRecorder()
		h(w, req)
		if w.Code != tt.code || (tt.code == 200 && w.Body.String() != "remote:hello") {
			t.Errorf("code = %d, want %d", w.Code, tt.code)
		}
	}
}

func TestRequirePeerAuthSlowBody(t *testing.T) {
	old := peerBodyTimeout
	peerBodyTimeout = 100 * time.Millisecond
	t.Cleanup(func() { peerBodyTimeout = old })

	s := &server{cfg: meshConfig(), logger: slog.New(slog.DiscardHandler)}
	srv := httptest.NewServer(logRequests(s.logger, s.RequirePeerAuth(s.meshPing)))
	t.Cleanup(srv.Close)

	body, stall := io.Pipe() // never completed
	t.Cleanup(func() { stall.Close() })
	go stall.Write([]byte("a"))
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Post(srv.URL, "application/json", body)
	if err != nil {
		t.Fatalf("stalled body was not cut off: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d", res.StatusCode)
	}
}
