package syncer_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/mediasync"
	"serverus/internal/mesh"
	"serverus/internal/syncer"
)

func shaOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func signed(t *testing.T, from *node, target string) *http.Response {
	t.Helper()
	key, err := mesh.DecodeKey(from.cfg.NetworkKey)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		t.Fatal(err)
	}
	mesh.SignRequest(req, from.cfg.NetworkID, from.cfg.NodeID, key, nil, time.Now())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func signedGet(t *testing.T, from *node, target string) []byte {
	t.Helper()
	resp := signed(t, from, target)
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("%s = %d %s %v", target, resp.StatusCode, body, err)
	}
	return body
}

func signedStatus(t *testing.T, from *node, target string) int {
	return signed(t, from, target).StatusCode
}

func get(t *testing.T, target string) int {
	t.Helper()
	resp, err := http.Get(target)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

// mock is a peer that says whatever a test has it say.
type mock struct {
	mu        sync.Mutex
	state     syncer.State
	inventory mediasync.Inventory
	file      func(w http.ResponseWriter, r *http.Request) // serves media files
	zips      map[string][]byte                            // songs by rel_path
	hits      map[string]int                               // requests by path
}

// mockPeer makes b sync from a mock only. Change it before each sync.
func mockPeer(t *testing.T, b *node, features ...string) *mock {
	t.Helper()
	m := &mock{zips: map[string][]byte{}, hits: map[string]int{},
		state: syncer.State{NodeID: "mock", NodeName: "mock", SyncMode: config.SyncReadWrite,
			Songs: []syncer.Song{}, Features: features}}
	key, err := mesh.DecodeKey(b.cfg.NetworkKey)
	if err != nil {
		t.Fatal(err)
	}
	seal := func(w http.ResponseWriter, r *http.Request, v any) {
		body, err := json.Marshal(v)
		if err != nil {
			t.Error(err)
		}
		nonce := r.Header.Get(mesh.HeaderNonce)
		sealed, err := mesh.EncryptPayload(key, body, mesh.StateAAD(b.cfg.NetworkID, "mock", nonce))
		if err != nil {
			t.Error(err)
		}
		mesh.SignResponse(w.Header(), http.StatusOK, nonce, "mock", key, sealed)
		w.Write(sealed)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.hits[r.URL.Path]++
		state, inventory, file, zipped := m.state, m.inventory, m.file, m.zips[r.URL.Query().Get("rel_path")]
		m.mu.Unlock()
		switch r.URL.Path {
		case "/api/mesh/state":
			seal(w, r, state)
		case "/api/mesh/media":
			seal(w, r, inventory)
		case "/api/mesh/media/file":
			file(w, r)
		case "/api/mesh/songs/download":
			w.Write(zipped)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	b.cfg.Peers = []string{srv.URL}
	return m
}
