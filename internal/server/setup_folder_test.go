package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
)

// folderServer never touches the real dialog or registry.
func folderServer(t *testing.T, cfg *config.Config, pick folderPicker) (http.Handler, *db.DB, string) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	path := filepath.Join(t.TempDir(), "config.json")
	h := New(cfg, store, WithConfigPath(path), func(s *server) {
		s.pickFolder, s.installDirs = pick, func() []string { return nil }
	})
	return h, store, path
}

func sendFrom(h http.Handler, addr, method, url string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = addr
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

const (
	defaultsURL = "/api/setup/defaults"
	browseURL   = "/api/setup/browse-folder"
)

func TestSetupFolderGuards(t *testing.T) {
	pick := func(context.Context) (string, error) {
		t.Error("dialog opened by a rejected request")
		return "", nil
	}
	h, store, _ := folderServer(t, config.Default(), pick)
	for _, addr := range []string{"192.168.1.20:5000", "[2001:db8::1]:5000", "garbage"} {
		wantStatus(t, sendFrom(h, addr, "GET", defaultsURL), 403)
		wantStatus(t, sendFrom(h, addr, "POST", browseURL), 403)
	}
	plain := httptest.NewRequest("POST", browseURL, nil) // as a cross-site form would send
	plain.RemoteAddr = "127.0.0.1:5000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, plain)
	wantStatus(t, rec, 415)

	if _, err := store.CreateUser(t.Context(), "root", "hash", db.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	done, _, _ := folderServer(t, &config.Config{Mode: config.ModeServer}, pick)
	wantStatus(t, sendFrom(done, "127.0.0.1:5000", "GET", defaultsURL), 200) // no users yet: still open
	h = New(&config.Config{Mode: config.ModeServer}, store, func(s *server) { s.pickFolder = pick })
	wantStatus(t, sendFrom(h, "127.0.0.1:5000", "GET", defaultsURL), 409)
	wantStatus(t, sendFrom(h, "127.0.0.1:5000", "POST", browseURL), 409)
}

func TestBrowseFolder(t *testing.T) {
	for picked, want := range map[string]string{
		`C:\Música\Songs`: `{"cancelled":false,"path":"C:\\Música\\Songs"}`,
		"":                `{"cancelled":true,"path":""}`,
	} {
		h, _, _ := folderServer(t, config.Default(), func(context.Context) (string, error) { return picked, nil })
		rec := sendFrom(h, "[::1]:5000", "POST", browseURL)
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != 200 || got != want {
			t.Errorf("got %d %s, want %s", rec.Code, got, want)
		}
	}
	h, _, _ := folderServer(t, config.Default(), nil)
	wantStatus(t, sendFrom(h, "127.0.0.1:5000", "POST", browseURL), 501)
}

func TestSetupKeepsServerSettings(t *testing.T) {
	h, _, path := folderServer(t, config.Default(), nil)
	old := config.Config{Mode: config.ModeUnconfigured, Server: &config.ServerConfig{
		Port: 9000, Host: "0.0.0.0", LocalPlay: &config.LocalPlayConfig{DeviceName: "deck"},
	}}
	if err := config.Save(path, old); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, send(h, "POST", "/api/setup", "", `{"mode":"server","server":{"songs_dirs":{"clone-hero":"New"}},
		"admin_username":"root","admin_password":"password123"}`), 200)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	s := cfg.Server
	if s.Port != 9000 || s.Host != "0.0.0.0" || s.LocalPlay == nil || s.LocalPlay.DeviceName != "deck" || s.SongsDirs["clone-hero"] != "New" {
		t.Errorf("saved: %+v", s)
	}
}
