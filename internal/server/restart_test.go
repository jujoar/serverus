package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
)

const applyURL = "/api/node/launch-mode/apply"

// restartSetup is a server whose restarts are only counted.
func restartSetup(t *testing.T, opts ...Option) (h http.Handler, store *db.DB, path, admin, user string) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	path = filepath.Join(t.TempDir(), "config.json")
	cfg := &config.Config{Mode: config.ModeNode, NodeName: "PC", Server: &config.ServerConfig{Port: 8080}}
	if err := config.Save(path, *cfg); err != nil {
		t.Fatal(err)
	}
	h = New(cfg, store, append(opts, WithConfigPath(path))...)
	_, admin = newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	_, user = newSession(t, store, "guest", db.RoleUser, time.Hour)
	return h, store, path, admin, user
}

func savedMode(t *testing.T, path string) string {
	t.Helper()
	saved, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return saved.LaunchMode
}

func TestApplyLaunchMode(t *testing.T) {
	restarts := 0
	h, _, path, admin, user := restartSetup(t, WithRestart(func() { restarts++ }))

	wantStatus(t, send(h, "POST", applyURL, "", `{"mode":"kiosk"}`), http.StatusUnauthorized)
	wantStatus(t, send(h, "POST", applyURL, user, `{"mode":"kiosk"}`), http.StatusForbidden)
	for _, bad := range []string{"", "{}", `{"mode":"fullscreen"}`, `{"mode":"app","x":1}`} {
		wantStatus(t, send(h, "POST", applyURL, admin, bad), http.StatusBadRequest)
	}
	// Another site's page may post plain text with the cookie, but not JSON.
	req := httptest.NewRequest("POST", applyURL, strings.NewReader(`{"mode":"kiosk"}`))
	req.Header.Set("Content-Type", "text/plain")
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: admin})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	wantStatus(t, rec, http.StatusUnsupportedMediaType)
	if restarts != 0 || savedMode(t, path) != "" {
		t.Fatalf("refused requests changed things: %d restarts, mode %q", restarts, savedMode(t, path))
	}

	before := decode[launchModeView](t, send(h, "GET", "/api/node/launch-mode", admin, ""), 200)
	got := decode[launchModeView](t, send(h, "POST", applyURL, admin, `{"mode":"kiosk"}`), http.StatusAccepted)
	if got.Mode != "kiosk" || got.Instance == "" || got.Instance != before.Instance {
		t.Errorf("answer %+v, before %+v", got, before)
	}
	if restarts != 1 || savedMode(t, path) != "kiosk" {
		t.Errorf("%d restarts, saved %q", restarts, savedMode(t, path))
	}
	// A second press while it shuts down neither saves nor restarts.
	wantStatus(t, send(h, "POST", applyURL, admin, `{"mode":"app"}`), http.StatusConflict)
	if restarts != 1 || savedMode(t, path) != "kiosk" {
		t.Errorf("second press: %d restarts, saved %q", restarts, savedMode(t, path))
	}
}

func TestApplyLaunchModeRefusals(t *testing.T) {
	h, _, path, admin, _ := restartSetup(t) // no hook
	wantStatus(t, send(h, "POST", applyURL, admin, `{"mode":"app"}`), http.StatusServiceUnavailable)
	if savedMode(t, path) != "" {
		t.Error("saved without being able to restart")
	}

	restarts := 0
	h, store, path, admin, _ := restartSetup(t, WithRestart(func() { restarts++ }))
	if err := store.CreateDownload(t.Context(), db.Download{ID: "d", GameID: "clone-hero", ProviderID: "p", ProviderSongID: "s"}); err != nil {
		t.Fatal(err)
	}
	got := decode[map[string]string](t, send(h, "POST", applyURL, admin, `{"mode":"app"}`), http.StatusConflict)
	if got["code"] != codeRestartBusy || restarts != 0 || savedMode(t, path) != "" {
		t.Errorf("busy: %v, %d restarts", got, restarts)
	}
	// It may be pressed again once the download is over.
	if err := store.CompleteDownload(t.Context(), "d"); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, send(h, "POST", applyURL, admin, `{"mode":"app"}`), http.StatusAccepted)
	if restarts != 1 {
		t.Errorf("%d restarts", restarts)
	}
}
