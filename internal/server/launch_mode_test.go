package server

import (
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
)

func TestLaunchModeSetting(t *testing.T) {
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := &config.Config{Mode: config.ModeNode, NodeName: "PC", Server: &config.ServerConfig{Port: 8080}}
	if err := config.Save(path, *cfg); err != nil {
		t.Fatal(err)
	}
	h := New(cfg, store, WithConfigPath(path))
	_, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	_, user := newSession(t, store, "guest", db.RoleUser, time.Hour)

	const url = "/api/node/launch-mode"
	wantStatus(t, send(h, "GET", url, "", ""), http.StatusUnauthorized)
	wantStatus(t, send(h, "PATCH", url, user, `{"mode":"kiosk"}`), http.StatusForbidden)
	if got := decode[launchModeView](t, send(h, "GET", url, admin, ""), 200); got.Mode != "browser" {
		t.Errorf("default %+v", got)
	}
	wantStatus(t, send(h, "PATCH", url, admin, `{"mode":"fullscreen"}`), http.StatusBadRequest)
	wantStatus(t, send(h, "PATCH", url, admin, `{}`), http.StatusBadRequest)
	if got := decode[launchModeView](t, send(h, "PATCH", url, admin, `{"mode":"kiosk"}`), 200); got.Mode != "kiosk" {
		t.Errorf("saved %+v", got)
	}
	saved, err := config.Load(path)
	if err != nil || saved.LaunchMode != "kiosk" || saved.NodeName != "PC" {
		t.Errorf("file %+v, %v", saved, err)
	}
	if got := decode[launchModeView](t, send(h, "GET", url, admin, ""), 200); got.Mode != "kiosk" {
		t.Errorf("after saving %+v", got)
	}
}
