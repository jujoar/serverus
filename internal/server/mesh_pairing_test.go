package server

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/db"
	"serverus/internal/mesh"
	"serverus/internal/syncer"
)

const (
	joinRequests = "/api/mesh/join-requests"
	joinStatus   = "/api/setup/request-join/status"
)

type joinStarted struct {
	Code    string `json:"verification_code"`
	Network string `json:"network_name"`
}

type pendingJoins struct {
	Requests []inboundJoin `json:"requests"`
}

type tabCounts struct {
	Tabs pendingTabs `json:"pending_tabs"`
}

// startPairing creates a network on one node and has another ask to join it.
func startPairing(t *testing.T, songsA, songsB string) (a, b *testNode, admin string, started joinStarted) {
	t.Helper()
	a = newTestNode(t, nil)
	admin = decode[setupResult](t, send(a, "POST", create, "",
		setupBody(t, map[string]any{"songs_dir": songsA})), 200).Token
	a.restart(t)
	srv := httptest.NewServer(a)
	t.Cleanup(srv.Close)
	b = newTestNode(t, nil)
	body := `{"peer_url":"` + srv.URL + `","node_name":"Deck","sync_mode":"read_write","songs_dir":"` +
		filepath.ToSlash(songsB) + `"}`
	started = decode[joinStarted](t, send(b, "POST", "/api/setup/request-join", "", body), 200)
	return a, b, admin, started
}

func TestRequestToJoin(t *testing.T) {
	songsA, songsB := t.TempDir(), t.TempDir()
	song := filepath.Join(songsA, "Anthem")
	if err := os.Mkdir(song, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"song.ini": "[song]\nname = Anthem\n", "notes.chart": "notes"} {
		if err := os.WriteFile(filepath.Join(song, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a, b, admin, started := startPairing(t, songsA, songsB)
	wantStatus(t, send(a, "POST", "/api/games/clone-hero/rescan", admin, ""), 200)

	list := decode[pendingJoins](t, send(a, "GET", joinRequests, admin, ""), 200).Requests
	if len(list) != 1 || list[0].NodeName != "Deck" || list[0].VerificationCode != started.Code ||
		started.Code == "" || started.Network != "Home" {
		t.Fatalf("pending = %+v, started = %+v", list, started)
	}
	if got := decode[tabCounts](t, send(a, "GET", "/api/notifications", admin, ""), 200); got.Tabs.Network < 1 {
		t.Errorf("pending tabs = %+v", got.Tabs)
	}
	if alert := readInbox(t, a, admin).Notifications[0]; alert.Kind != db.KindJoinRequest || alert.LinkTab != "network" {
		t.Errorf("alert = %+v", alert)
	}
	cluster, err := a.store.ExportCluster(t.Context())
	if err != nil || len(cluster.Notifications) != 0 {
		t.Errorf("a join request alert would leave this node: %+v %v", cluster.Notifications, err)
	}

	if got := decode[joinPoll](t, send(b, "GET", joinStatus, "", ""), 200); got.Status != "pending" {
		t.Fatalf("before approval: %+v", got)
	}
	approve := joinRequests + "/" + list[0].ID + "/approve"
	wantStatus(t, send(a, "POST", approve, "", ""), 401)
	wantStatus(t, send(a, "POST", approve, admin, ""), 200)
	wantStatus(t, send(a, "POST", approve, admin, ""), 409)
	if got := decode[joinPoll](t, send(b, "GET", joinStatus, "", ""), 200); got.Status != "joined" || b.reloads != 1 {
		t.Fatalf("after approval: %+v, reloads %d", got, b.reloads)
	}
	// Handed out once.
	wantStatus(t, send(a, "GET", joinRequests+"/"+list[0].ID, "", ""), 404)

	cfg := b.restart(t)
	if cfg.NetworkKey == "" || cfg.NodeName != "Deck" || len(cfg.Peers) != 1 {
		t.Fatalf("saved = %+v", cfg)
	}
	wantStatus(t, send(b, "POST", "/api/auth/login", "", `{"username":"root","password":"password123"}`), 200)
	if err := syncer.New(cfg, b.store, slog.New(slog.DiscardHandler)).SyncNow(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(songsB, "Anthem", "notes.chart")); err != nil || string(got) != "notes" {
		t.Fatalf("song not synced: %q %v", got, err)
	}
}

func TestDeniedAndCancelledJoinRequest(t *testing.T) {
	a, b, admin, _ := startPairing(t, t.TempDir(), t.TempDir())
	id := decode[pendingJoins](t, send(a, "GET", joinRequests, admin, ""), 200).Requests[0].ID
	// Neither the joining node's endpoints nor the admin's are open to others.
	remote := httptest.NewRecorder()
	b.ServeHTTP(remote, httptest.NewRequest("GET", joinStatus, nil))
	wantStatus(t, remote, 403)
	_, user := newSession(t, a.store, "player", db.RoleUser, sessionTTL)
	wantStatus(t, send(a, "GET", joinRequests, user, ""), 403)
	wantStatus(t, send(a, "POST", joinRequests+"/"+id+"/approve", user, ""), 403)

	wantStatus(t, send(a, "POST", joinRequests+"/"+id+"/deny", admin, ""), 200)
	if got := decode[joinPoll](t, send(b, "GET", joinStatus, "", ""), 200); got.Status != "denied" || b.reloads != 0 {
		t.Fatalf("denied: %+v", got)
	}
	wantStatus(t, send(b, "GET", joinStatus, "", ""), 404)
	wantStatus(t, send(b, "POST", "/api/setup/request-join/cancel", "", "{}"), 200)
}

func TestJoinRequestLimits(t *testing.T) {
	a, _, admin, _ := startPairing(t, t.TempDir(), t.TempDir())
	post := func(h http.Handler) int {
		req := httptest.NewRequest("POST", joinRequests, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	for i := range 5 {
		if code := post(a); code != 400 {
			t.Fatalf("attempt %d = %d", i, code)
		}
	}
	if code := post(a); code != 429 {
		t.Errorf("over the limit = %d", code)
	}
	if code := post(newTestNode(t, nil)); code != 503 {
		t.Errorf("without a network = %d", code)
	}

	_, user := newSession(t, a.store, "player", db.RoleUser, sessionTTL)
	wantStatus(t, send(a, "POST", "/api/auth/register", "",
		`{"username":"newbie","password":"password123","requested_role":"user"}`), 201)
	if got := decode[tabCounts](t, send(a, "GET", "/api/notifications", user, ""), 200); got.Tabs != (pendingTabs{}) {
		t.Errorf("user tabs = %+v", got.Tabs)
	}
	if got := decode[tabCounts](t, send(a, "GET", "/api/notifications", admin, ""), 200); got.Tabs != (pendingTabs{Network: 1, Admin: 1, AdminAccess: 1}) {
		t.Errorf("admin tabs = %+v", got.Tabs)
	}
}

func TestJoinStore(t *testing.T) {
	s := newJoinStore()
	now := time.Now()
	s.now = func() time.Time { return now }
	for range maxJoinRequests {
		if _, err := s.add(inboundJoin{ID: mesh.NewUUID()}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.add(inboundJoin{ID: "one-more"}); err != errJoinFull {
		t.Errorf("full store: %v", err)
	}
	// Requests that are never revealed free their place early.
	now = now.Add(revealTTL)
	if _, err := s.add(inboundJoin{ID: "one-more"}); err != nil {
		t.Errorf("after the reveal window: %v", err)
	}
}
