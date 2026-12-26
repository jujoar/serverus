package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
)

func unconfigured(t *testing.T) (http.Handler, string) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	path := filepath.Join(t.TempDir(), "config.json")
	return New(config.Default(), store, WithConfigPath(path)), path
}

func TestSetupServer(t *testing.T) {
	h, path := unconfigured(t)
	const body = `{"mode":"server","server":{"songs_dirs":{"clone-hero":"Songs"}},
		"admin_username":"root","admin_password":"password123"}`

	if rec := send(h, "GET", "/api/config/status", "", ""); !strings.Contains(rec.Body.String(), `"has_admin":false`) {
		t.Errorf("status before: %s", rec.Body)
	}
	for _, bad := range []string{
		`{"mode":"server","admin_username":"root","admin_password":"short"}`,
		`{"mode":"server","admin_password":"password123"}`,
		`{"mode":"unconfigured"}`,
		strings.Replace(body, `"songs_dirs"`, `"port":70000,"songs_dirs"`, 1),
	} {
		wantStatus(t, send(h, "POST", "/api/setup", "", bad), 400)
	}
	plain := httptest.NewRecorder() // no Content-Type, as a cross-site form would send
	req := httptest.NewRequest("POST", "/api/setup", strings.NewReader(body))
	req.RemoteAddr = "127.0.0.1:50000"
	h.ServeHTTP(plain, req)
	wantStatus(t, plain, 415)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("config written by a rejected request: %v", err)
	}

	rec := send(h, "POST", "/api/setup", "", body)
	got := decode[struct {
		Token           string   `json:"token"`
		User            userView `json:"user"`
		RestartRequired bool     `json:"restart_required"`
	}](t, rec, 200)
	if got.User.Role != db.RoleAdmin || !got.RestartRequired || len(rec.Result().Cookies()) != 1 {
		t.Fatalf("setup: %s", rec.Body)
	}
	wantStatus(t, send(h, "GET", "/api/users", got.Token, ""), 200)

	cfg, err := config.Load(path)
	if err != nil || cfg.Mode != config.ModeServer || cfg.Server.Port != 8080 ||
		cfg.Server.Host != "localhost" || cfg.Server.SongsDirs["clone-hero"] != "Songs" {
		t.Errorf("saved: %+v, %v", cfg, err)
	}
	status := send(h, "GET", "/api/config/status", "", "").Body.String()
	for _, want := range []string{`"mode":"server"`, `"has_admin":true`, `"restart_required":true`} {
		if !strings.Contains(status, want) {
			t.Errorf("status misses %s: %s", want, status)
		}
	}
	wantStatus(t, send(h, "POST", "/api/setup", "", body), 409)
}

func TestSetupClient(t *testing.T) {
	h, path := unconfigured(t)
	const body = `{"mode":"client","client":{"server_url":"http://pc:8080"}}`
	wantStatus(t, send(h, "POST", "/api/setup", "", body), 200)

	cfg, err := config.Load(path)
	if err != nil || cfg.Mode != config.ModeClient || cfg.Client.ServerURL != "http://pc:8080" {
		t.Errorf("saved: %+v, %v", cfg, err)
	}
}
