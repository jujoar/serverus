package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/mesh"
)

type testNode struct {
	http.Handler
	store   *db.DB
	path    string
	reloads int
}

// newTestNode serves cfg, or an unconfigured node if cfg is nil.
func newTestNode(t *testing.T, cfg *config.Config) *testNode {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	_, path := unconfigured(t)
	if cfg == nil {
		cfg = config.Default()
	}
	n := &testNode{store: store, path: path}
	n.Handler = New(cfg, store, WithConfigPath(path), WithLogger(slog.New(slog.DiscardHandler)),
		WithReload(func() { n.reloads++ }))
	return n
}

// restart serves the saved config, as the reload would.
func (n *testNode) restart(t *testing.T) *config.Config {
	t.Helper()
	cfg, err := config.Load(n.path)
	if err != nil {
		t.Fatal(err)
	}
	n.Handler = New(cfg, n.store, WithConfigPath(n.path), WithLogger(slog.New(slog.DiscardHandler)))
	return cfg
}

type setupResult struct {
	NodeID      string `json:"node_id"`
	NetworkID   string `json:"network_id"`
	NetworkName string `json:"network_name"`
	SyncMode    string `json:"sync_mode"`
	JoinCode    string `json:"join_code"`
	Token       string `json:"token"`
	PeerReached bool   `json:"peer_reached"`
}

func setupBody(t *testing.T, fields map[string]any) string {
	t.Helper()
	body := map[string]any{"songs_dir": t.TempDir(), "node_name": "PC", "network_name": "Home",
		"admin_username": "root", "admin_password": "password123"}
	for k, v := range fields {
		body[k] = v
	}
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const (
	create = "/api/setup/create-network"
	join   = "/api/setup/join-network"
)

func TestCreateNetwork(t *testing.T) {
	n := newTestNode(t, nil)
	wantStatus(t, send(n, "GET", "/api/mesh/discover", "", ""), 200)
	for name, fields := range map[string]map[string]any{
		"relative dir": {"songs_dir": "Songs"},
		"missing dir":  {"songs_dir": t.TempDir() + "/nope"},
		"sync mode":    {"sync_mode": "readonly"},
		"network name": {"network_name": " "},
		"password":     {"admin_password": "short"},
	} {
		if rec := send(n, "POST", create, "", setupBody(t, fields)); rec.Code != 400 {
			t.Errorf("%s = %d %s", name, rec.Code, rec.Body)
		}
	}
	remote := httptest.NewRequest("POST", create, strings.NewReader(setupBody(t, nil)))
	remote.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	n.ServeHTTP(rec, remote)
	wantStatus(t, rec, 403)

	got := decode[setupResult](t, send(n, "POST", create, "", setupBody(t, nil)), 200)
	code, err := mesh.Decode(got.JoinCode)
	if err != nil || code.NetworkID != got.NetworkID || got.NodeID == "" || got.NetworkName != "Home" ||
		got.SyncMode != config.SyncReadWrite || got.Token == "" || n.reloads != 1 {
		t.Fatalf("result = %+v, reloads %d, %v", got, n.reloads, err)
	}
	wantStatus(t, send(n, "POST", create, "", setupBody(t, nil)), 409)

	cfg := n.restart(t)
	if cfg.Mode != config.ModeNode || cfg.Server.Host != "0.0.0.0" || cfg.NetworkKey != code.NetworkKey ||
		cfg.NodeID != got.NodeID || cfg.Server.SongsDirs["clone-hero"] == "" {
		t.Fatalf("saved = %+v %+v", cfg, cfg.Server)
	}
	// Discovery then needs a session, and the Join Code an admin's.
	wantStatus(t, send(n, "GET", "/api/mesh/discover", "", ""), 401)
	wantStatus(t, send(n, "GET", "/api/mesh/info", "", ""), 401)
	info := send(n, "GET", "/api/mesh/info", got.Token, "")
	if info.Code != 200 || !strings.Contains(info.Body.String(), got.JoinCode) {
		t.Fatalf("info = %d %s", info.Code, info.Body)
	}
	_, user := newSession(t, n.store, "player", db.RoleUser, sessionTTL)
	wantStatus(t, send(n, "GET", "/api/mesh/discover", user, ""), 200)
	rec = send(n, "GET", "/api/mesh/info", user, "")
	if rec.Code != 403 || strings.Contains(rec.Body.String(), "svrs1_") {
		t.Errorf("user info = %d %s", rec.Code, rec.Body)
	}
	for _, method := range []string{"POST", "DELETE"} {
		wantStatus(t, send(n, method, "/api/mesh/peers", user, `{"address":"http://a"}`), 403)
	}
	wantStatus(t, send(n, "PATCH", "/api/mesh/settings", user, `{}`), 403)
}

func TestJoinNetworkOnline(t *testing.T) {
	first := newTestNode(t, nil)
	created := decode[setupResult](t, send(first, "POST", create, "", setupBody(t, nil)), 200)
	first.restart(t)
	srv := httptest.NewServer(first)
	defer srv.Close()

	n := newTestNode(t, nil)
	// No credentials of its own are needed: they come from the peer.
	got := decode[setupResult](t, send(n, "POST", join, "", setupBody(t, map[string]any{
		"join_code": created.JoinCode, "peers": []string{srv.URL}, "sync_mode": "read_only",
		"admin_username": "", "admin_password": ""})), 200)
	if !got.PeerReached || got.NetworkID != created.NetworkID || got.NetworkName != "Home" ||
		got.SyncMode != "read_only" || got.NodeID == created.NodeID || n.reloads != 1 {
		t.Fatalf("join = %+v", got)
	}
	cfg := n.restart(t)
	if len(cfg.Peers) != 1 || cfg.Peers[0] != srv.URL || cfg.Server.Host != "0.0.0.0" {
		t.Fatalf("saved = %+v", cfg)
	}
	login := send(n, "POST", "/api/auth/login", "", `{"username":"root","password":"password123"}`)
	wantStatus(t, login, 200)

	// The first node tells its admins about the newcomer, once.
	alerts := readInbox(t, first, created.Token)
	if alerts.Unread != 1 || alerts.Notifications[0].Kind != db.KindPeerJoined ||
		alerts.Notifications[0].LinkTab != "network" {
		t.Errorf("alerts = %+v", alerts)
	}
}

func TestJoinNetworkOffline(t *testing.T) {
	code := mesh.JoinCode{NetworkID: "net", NetworkName: "Home", NetworkKey: mesh.NewNetworkKey()}.Encode()
	down := httptest.NewServer(http.NotFoundHandler())
	down.Close()
	fields := map[string]any{"join_code": code, "peers": []string{down.URL}}

	n := newTestNode(t, nil)
	without := map[string]any{"join_code": code, "admin_username": "", "admin_password": ""}
	wantStatus(t, send(n, "POST", join, "", setupBody(t, without)), 422)
	wantStatus(t, send(n, "POST", join, "", setupBody(t, map[string]any{"join_code": "nope"})), 400)
	wantStatus(t, send(n, "POST", join, "",
		setupBody(t, map[string]any{"join_code": code, "peers": []string{"ftp://a"}})), 400)
	if users, _ := n.store.CountUsers(t.Context()); users != 0 || n.reloads != 0 {
		t.Fatalf("changed by rejected joins: %d users, %d reloads", users, n.reloads)
	}

	got := decode[setupResult](t, send(n, "POST", join, "", setupBody(t, fields)), 200)
	if got.PeerReached || got.Token == "" || got.NetworkID != "net" || got.JoinCode != "" {
		t.Fatalf("join = %+v", got)
	}
	n.restart(t)
	wantStatus(t, send(n, "GET", "/api/users", got.Token, ""), 200)
}

// The password given while offline must never replace the network's.
func TestJoinNetworkOfflineAdminYields(t *testing.T) {
	first := newTestNode(t, nil)
	created := decode[setupResult](t, send(first, "POST", create, "", setupBody(t, nil)), 200)
	first.restart(t)

	n := newTestNode(t, nil)
	decode[setupResult](t, send(n, "POST", join, "", setupBody(t,
		map[string]any{"join_code": created.JoinCode, "admin_password": "temporary123"})), 200)
	n.restart(t)

	// The first sync, in both directions.
	for _, pair := range [][2]*testNode{{n, first}, {first, n}} {
		cluster, err := pair[1].store.ExportCluster(t.Context())
		if err == nil {
			err = pair[0].store.MergeCluster(t.Context(), cluster, nil)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	for name, node := range map[string]*testNode{"joined": n, "first": first} {
		for password, want := range map[string]int{"password123": 200, "temporary123": 401} {
			rec := send(node, "POST", "/api/auth/login", "", `{"username":"root","password":"`+password+`"}`)
			if rec.Code != want {
				t.Errorf("%s node, %s = %d, want %d", name, password, rec.Code, want)
			}
		}
	}
}
