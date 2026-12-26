package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
)

const loginBody = `{"username":"root","password":"password123"}`

func wantMessage(t *testing.T, rec *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	wantStatus(t, rec, status)
	if !strings.Contains(rec.Body.String(), message) {
		t.Errorf("got %s, want message %q", rec.Body, message)
	}
}

func wantNotReady(t *testing.T, h http.Handler, message string) {
	t.Helper()
	wantMessage(t, send(h, "POST", "/api/auth/login", "", loginBody), 503, message)
	wantMessage(t, send(h, "POST", "/api/auth/register", "", registerBody("x", "user")), 503, message)
}

func TestNotReady(t *testing.T) {
	h, _ := unconfigured(t)
	wantNotReady(t, h, "server setup is not complete")

	noAdmin, _ := authSetup(t)
	wantNotReady(t, noAdmin, "server setup is not complete")

	wantStatus(t, send(h, "POST", "/api/setup", "", `{"mode":"client"}`), 200)
	wantNotReady(t, h, "server is running in client mode")
}

func TestSetupOnlyFromHost(t *testing.T) {
	h, path := unconfigured(t)
	for addr, local := range map[string]bool{
		"127.0.0.1:1": true, "[::1]:1": true, "192.168.1.20:1": false, "100.64.0.5:1": false, "bad": false,
	} {
		req := httptest.NewRequest("GET", "/api/config/status", nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if want := fmt.Sprintf(`"is_local":%t`, local); !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: status %s, want %s", addr, rec.Body, want)
		}
		if local {
			continue
		}
		req = httptest.NewRequest("POST", "/api/setup", strings.NewReader(`{"mode":"client"}`))
		req.RemoteAddr = addr
		req.Header.Set("Content-Type", "application/json")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		wantMessage(t, rec, http.StatusForbidden, "setup is only allowed from the host machine")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("config written by a remote request: %v", err)
	}
}

func TestCredentialBounds(t *testing.T) {
	setupHandler, _ := unconfigured(t)
	h, store := authSetup(t)
	_, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)

	longName, longPass := strings.Repeat("é", 33), strings.Repeat("p", 129)
	for _, tc := range []struct{ name, password, message string }{
		{longName, "password123", "at most 32 characters"},
		{`a\nb`, "password123", "control characters"},
		{"ok", longPass, "at most 128 bytes"},
		{"ok", "short", "at least 8 bytes"},
	} {
		creds := func(user, pass string) string {
			return fmt.Sprintf(`{%q:"%s",%q:"%s",`, user, tc.name, pass, tc.password)
		}
		wantMessage(t, send(setupHandler, "POST", "/api/setup", "",
			creds("admin_username", "admin_password")+fmt.Sprintf(`"mode":%q}`, config.ModeServer)), 400, tc.message)
		wantMessage(t, send(h, "POST", "/api/auth/register", "",
			creds("username", "password")+`"requested_role":"user"}`), 400, tc.message)
		wantMessage(t, send(h, "POST", "/api/users", admin,
			creds("username", "password")+`"role":"user"}`), 400, tc.message)
	}
	// The limits themselves are accepted.
	wantStatus(t, send(h, "POST", "/api/users", admin, fmt.Sprintf(`{"username":%q,"password":%q,"role":"user"}`,
		strings.Repeat("é", 32), strings.Repeat("p", 128))), http.StatusCreated)
}
