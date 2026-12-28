package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"serverus/internal/auth"
	"serverus/internal/config"
	"serverus/internal/db"
)

// newSession creates a user with an unusable password and returns a session token.
func newSession(t *testing.T, store *db.DB, name, role string, ttl time.Duration) (db.User, string) {
	t.Helper()
	u, err := store.CreateUser(context.Background(), name, "unused", role)
	if err != nil {
		t.Fatal(err)
	}
	token := auth.GenerateSessionToken()
	err = store.CreateSession(context.Background(), db.Session{
		TokenHash: auth.HashToken(token), UserID: u.ID, ExpiresAt: time.Now().Add(ttl),
	})
	if err != nil {
		t.Fatal(err)
	}
	return u, token
}

// asAdmin authenticates every request that reaches h as a fresh admin.
func asAdmin(t *testing.T, store *db.DB, h http.Handler) http.Handler {
	t.Helper()
	_, token := newSession(t, store, "test-admin", db.RoleAdmin, time.Hour)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+token)
		h.ServeHTTP(w, r)
	})
}

var lastIP atomic.Uint32

func send(h http.Handler, method, url, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	// A new loopback IP per request keeps unrelated tests under the rate limits.
	n := lastIP.Add(1)
	req.RemoteAddr = fmt.Sprintf("127.0.%d.%d:50000", n>>8&255, n&255)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("got %d %s, want %d", rec.Code, rec.Body, status)
	}
}

func authSetup(t *testing.T) (http.Handler, *db.DB) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{
		SongsDirs: map[string]string{"clone-hero": t.TempDir()},
	}}
	return New(cfg, store), store
}

func TestGuards(t *testing.T) {
	h, store := authSetup(t)
	_, user := newSession(t, store, "u", db.RoleUser, time.Hour)
	_, expired := newSession(t, store, "old", db.RoleAdmin, -time.Hour)
	gone, inactive := newSession(t, store, "gone", db.RoleAdmin, time.Hour)
	if err := store.SetUserActive(context.Background(), gone.ID, false); err != nil {
		t.Fatal(err)
	}

	protected := []string{"manifest", "songs/1/download", "search?q=a", "downloads", "downloads/x"}
	for _, path := range protected {
		for _, token := range []string{"", "nope", expired, inactive} {
			wantStatus(t, send(h, "GET", gameURL+path, token, ""), 401)
		}
	}
	wantStatus(t, send(h, "GET", gameURL+"manifest", user, ""), 200)
	wantStatus(t, send(h, "GET", "/api/auth/me", "", ""), 401)
	wantStatus(t, send(h, "GET", "/api/health", "", ""), 200)

	for _, route := range [][2]string{
		{"POST", gameURL + "downloads"}, {"GET", "/api/users"},
		{"POST", "/api/users"}, {"PATCH", "/api/users/1"},
	} {
		wantStatus(t, send(h, route[0], route[1], "", "{}"), 401)
		wantStatus(t, send(h, route[0], route[1], user, "{}"), 403)
	}
}

func TestLoginLogout(t *testing.T) {
	h, store := authSetup(t)
	hash, err := auth.HashPassword("password123")
	if err != nil {
		t.Fatal(err)
	}
	u, err := store.CreateUser(context.Background(), "Ana", hash, db.RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	newSession(t, store, "root", db.RoleAdmin, time.Hour) // login needs an admin
	const good = `{"username":"ana","password":"password123"}`
	wantStatus(t, send(h, "POST", "/api/auth/login", "", `{"username":"ana","password":"wrong-pass"}`), 401)
	wantStatus(t, send(h, "POST", "/api/auth/login", "", `{"username":"bob","password":"password123"}`), 401)
	wantStatus(t, send(h, "POST", "/api/auth/login", "", `{`), 400)
	wantStatus(t, send(h, "GET", "/api/auth/login", "", ""), 405)

	rec := send(h, "POST", "/api/auth/login", "", good)
	body := decode[struct {
		User  userView `json:"user"`
		Token string   `json:"token"`
	}](t, rec, 200)
	if body.User.ID != u.ID || body.Token == "" || strings.Contains(rec.Body.String(), "pbkdf2") {
		t.Fatalf("login: %s", rec.Body)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies: %v", cookies)
	}
	c := cookies[0]
	if c.Name != sessionCookie || c.Value != body.Token || !c.HttpOnly || c.Path != "/" ||
		c.SameSite != http.SameSiteLaxMode || c.MaxAge <= 0 {
		t.Errorf("cookie: %+v", c)
	}
	if _, found, _ := store.GetSessionByTokenHash(context.Background(), body.Token); found {
		t.Error("plaintext token stored")
	}

	withCookie := func(method, url string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, url, nil)
		req.AddCookie(c)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	wantStatus(t, withCookie("GET", "/api/auth/me"), 200)
	wantStatus(t, send(h, "GET", "/api/auth/me", body.Token, ""), 200)
	out := withCookie("POST", "/api/auth/logout")
	wantStatus(t, out, 200)
	if cleared := out.Result().Cookies(); len(cleared) != 1 || cleared[0].MaxAge >= 0 {
		t.Errorf("cookie not cleared: %v", cleared)
	}
	wantStatus(t, withCookie("GET", "/api/auth/me"), 401)

	if err := store.SetUserActive(context.Background(), u.ID, false); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, send(h, "POST", "/api/auth/login", "", good), 401)
}

func TestUserManagement(t *testing.T) {
	h, store := authSetup(t)
	admin, token := newSession(t, store, "root", db.RoleAdmin, time.Hour)

	const bob = `{"username":" bob ","password":"password123","role":"user"}`
	created := decode[userView](t, send(h, "POST", "/api/users", token, bob), 201)
	if created.Username != "bob" || created.Role != db.RoleUser || !created.Active {
		t.Errorf("created: %+v", created)
	}
	wantStatus(t, send(h, "POST", "/api/users", token, strings.Replace(bob, " bob ", "BOB", 1)), 409)
	for _, bad := range []string{
		`{"username":" ","password":"password123","role":"user"}`,
		`{"username":"c","password":"short","role":"user"}`,
		`{"username":"c","password":"password123","role":"root"}`,
	} {
		wantStatus(t, send(h, "POST", "/api/users", token, bad), 400)
	}

	rec := send(h, "GET", "/api/users", token, "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"bob"`) || strings.Contains(rec.Body.String(), "password") {
		t.Errorf("list: %d %s", rec.Code, rec.Body)
	}

	url := "/api/users/" + strconv.FormatInt(created.ID, 10)
	if u := decode[userView](t, send(h, "PATCH", url, token, `{"active":false}`), 200); u.Active {
		t.Error("still active")
	}
	self := "/api/users/" + strconv.FormatInt(admin.ID, 10)
	wantStatus(t, send(h, "PATCH", self, token, `{"active":false}`), 400)
	wantStatus(t, send(h, "PATCH", url, token, `{}`), 400)
	wantStatus(t, send(h, "PATCH", "/api/users/999", token, `{"active":true}`), 404)
}
