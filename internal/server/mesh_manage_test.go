package server

import (
	"encoding/json"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
)

func TestPeerAndSettingsManagement(t *testing.T) {
	n := newTestNode(t, nil)
	created := decode[setupResult](t, send(n, "POST", create, "", setupBody(t, nil)), 200)
	n.restart(t)
	admin := created.Token

	for _, bad := range []string{"", "host:8080", "ftp://a", "http://", "http://u:p@a", "http://a/path", "http://a?x=1"} {
		body, _ := json.Marshal(map[string]string{"address": bad})
		wantStatus(t, send(n, "POST", "/api/mesh/peers", admin, string(body)), 400)
	}
	for range 2 { // adding twice keeps one
		wantStatus(t, send(n, "POST", "/api/mesh/peers", admin, `{"address":"http://100.64.0.2:8080/"}`), 200)
	}
	cfg, err := config.Load(n.path)
	if err != nil || len(cfg.Peers) != 1 || cfg.Peers[0] != "http://100.64.0.2:8080" {
		t.Fatalf("saved peers = %v, %v", cfg.Peers, err)
	}
	if err := n.store.UpsertPeer(t.Context(), db.Peer{NodeID: "p", Address: "http://100.64.0.2:8080"}); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, send(n, "DELETE", "/api/mesh/peers", admin, `{"address":"http://100.64.0.2:8080"}`), 200)
	wantStatus(t, send(n, "DELETE", "/api/mesh/peers", admin, `{"address":"http://100.64.0.2:8080"}`), 404)
	stored, _ := n.store.ListPeers(t.Context())
	if cfg, _ = config.Load(n.path); len(cfg.Peers) != 0 || len(stored) != 0 {
		t.Fatalf("left after delete: %v %v", cfg.Peers, stored)
	}

	wantStatus(t, send(n, "PATCH", "/api/mesh/settings", admin, `{"sync_mode":"nope"}`), 400)
	wantStatus(t, send(n, "PATCH", "/api/mesh/settings", admin, `{"node_name":""}`), 400)
	wantStatus(t, send(n, "PATCH", "/api/mesh/settings", admin, `{"node_name":"Deck","sync_mode":"read_only"}`), 200)
	cfg, _ = config.Load(n.path)
	info := send(n, "GET", "/api/mesh/info", admin, "").Body.String()
	if cfg.NodeName != "Deck" || cfg.SyncMode != config.SyncReadOnly ||
		!strings.Contains(info, `"node_name":"Deck"`) || !strings.Contains(info, `"sync_mode":"read_only"`) {
		t.Errorf("settings = %+v, info = %s", cfg, info)
	}
}
