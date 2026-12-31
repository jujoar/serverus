package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/updater"
	"serverus/internal/version"
)

func TestUpdateEndpoints(t *testing.T) {
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"tag_name":"v99.0.0","body":"notes","assets":[]}`))
	}))
	t.Cleanup(github.Close)
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := &config.Config{Mode: config.ModeNode, Server: &config.ServerConfig{Port: 8080}}
	if err := config.Save(path, *cfg); err != nil {
		t.Fatal(err)
	}
	up := updater.New(context.Background(), updater.Options{Current: version.Current, Exe: filepath.Join(t.TempDir(), "Serverus.exe"),
		Endpoint: github.URL, TempDir: t.TempDir(), Supported: true,
		AllowURL: func(*url.URL) bool { return false }, Quit: func() {}})
	h := New(cfg, store, WithConfigPath(path), WithUpdater(up))
	_, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	_, user := newSession(t, store, "guest", db.RoleUser, time.Hour)

	const base = "/api/node/update"
	for _, call := range [][2]string{{"GET", base}, {"PATCH", base}, {"POST", base + "/check"}, {"POST", base + "/install"}} {
		wantStatus(t, send(h, call[0], call[1], "", "{}"), http.StatusUnauthorized)
		wantStatus(t, send(h, call[0], call[1], user, "{}"), http.StatusForbidden)
		wantStatus(t, send(New(cfg, store), call[0], call[1], admin, "{}"), http.StatusServiceUnavailable)
	}
	// Anyone signed in may see which version runs.
	if got := decode[map[string]string](t, send(h, "GET", "/api/node/version", user, ""), 200); got["version"] != version.Current {
		t.Errorf("version %v", got)
	}

	if got := decode[updateView](t, send(h, "GET", base, admin, ""), 200); !got.AutoCheck || got.Available || got.Current != version.Current {
		t.Errorf("before checking %+v", got)
	}
	wantStatus(t, send(h, "POST", base+"/install", admin, ""), http.StatusConflict) // nothing newer known
	if got := decode[updateView](t, send(h, "POST", base+"/check", admin, ""), 200); !got.Available || got.Latest.Version != "99.0.0" {
		t.Fatalf("after checking %+v", got)
	}

	wantStatus(t, send(h, "PATCH", base, admin, `{}`), http.StatusBadRequest)
	if got := decode[updateView](t, send(h, "PATCH", base, admin, `{"auto_check":false}`), 200); got.AutoCheck {
		t.Errorf("still on %+v", got)
	}
	if saved, err := config.Load(path); err != nil || !saved.DisableUpdateCheck {
		t.Errorf("file %+v, %v", saved, err)
	}

	// A queued download holds the update back.
	if err := store.CreateDownload(context.Background(), db.Download{ID: "d", GameID: "clone-hero", ProviderID: "p", ProviderSongID: "1"}); err != nil {
		t.Fatal(err)
	}
	refused := decode[map[string]string](t, send(h, "POST", base+"/install", admin, ""), http.StatusConflict)
	if refused["code"] != updater.CodeBusy {
		t.Errorf("with a download: %v", refused)
	}
	if err := store.CompleteDownload(context.Background(), "d"); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, send(h, "POST", base+"/install", admin, ""), http.StatusAccepted)
	up.Wait() // the release has no assets
	if got := decode[updateView](t, send(h, "GET", base, admin, ""), 200); got.State != updater.StateFailed || got.Error != updater.CodeBadRelease {
		t.Errorf("after installing %+v", got)
	}
}

func TestBusyWhileSendingToAPeer(t *testing.T) {
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	s := &server{cfg: &config.Config{}, store: store}
	for _, want := range []bool{false, true} {
		if want {
			s.sending.Add(1)
		}
		if busy, err := s.busy(context.Background()); err != nil || busy != want {
			t.Errorf("busy = %v, %v", busy, err)
		}
	}
}
