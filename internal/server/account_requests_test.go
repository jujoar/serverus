package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"serverus/internal/db"
)

func registerBody(name, role string) string {
	return fmt.Sprintf(`{"username":%q,"password":"password123","requested_role":%q}`, name, role)
}

// noHash fails if a response mentions a password hash.
func noHash(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if body := rec.Body.String(); strings.Contains(body, "password_hash") || strings.Contains(body, "pbkdf2") {
		t.Errorf("response leaks the password hash: %s", body)
	}
}

// register queues a request and returns its id.
func register(t *testing.T, h http.Handler, name, role string) string {
	t.Helper()
	rec := send(h, "POST", "/api/auth/register", "", registerBody(name, role))
	wantStatus(t, rec, http.StatusCreated)
	noHash(t, rec)
	var a accountView
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || a.ID == "" {
		t.Fatalf("bad response %s: %v", rec.Body, err)
	}
	return a.ID
}

func TestRegisterAndApprove(t *testing.T) {
	h, store := authSetup(t)
	_, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)

	for _, tc := range []struct{ name, requested, body, want string }{
		{"asis", "user", "", "user"},
		{"empty", "admin", `{"role":""}`, "admin"},
		{"demoted", "admin", `{"role":"user"}`, "user"},
		{"promoted", "user", `{"role":"admin"}`, "admin"},
	} {
		id := register(t, h, tc.name, tc.requested)
		url := "/api/account-requests/" + id + "/approve"
		rec := send(h, "POST", url, admin, tc.body)
		wantStatus(t, rec, http.StatusOK)
		noHash(t, rec)

		login := send(h, "POST", "/api/auth/login", "",
			fmt.Sprintf(`{"username":%q,"password":"password123"}`, tc.name))
		wantStatus(t, login, http.StatusOK)
		u, found, err := store.GetUserByUsername(context.Background(), tc.name)
		if err != nil || !found || u.Role != tc.want {
			t.Errorf("%s: user %+v, %v; want role %s", tc.name, u, err, tc.want)
		}
		a, _, err := store.GetAccountRequest(context.Background(), id)
		if err != nil || a.PasswordHash != "" || a.AssignedRole != tc.want {
			t.Errorf("%s: request %+v, %v", tc.name, a, err)
		}
		wantStatus(t, send(h, "POST", url, admin, ""), http.StatusConflict)
	}
	list := send(h, "GET", "/api/account-requests?status=approved&limit=2", admin, "")
	wantStatus(t, list, http.StatusOK)
	noHash(t, list)
	if n := strings.Count(list.Body.String(), `"username"`); n != 2 {
		t.Errorf("got %d requests, want 2: %s", n, list.Body)
	}
}

func TestRegisterDenyAndRejections(t *testing.T) {
	h, store := authSetup(t)
	wantStatus(t, send(h, "POST", "/api/auth/register", "", registerBody("early", "user")), http.StatusServiceUnavailable)

	_, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	_, user := newSession(t, store, "plain", db.RoleUser, time.Hour)

	id := register(t, h, "carl", "user")
	for _, name := range []string{"CARL", "Boss"} {
		wantStatus(t, send(h, "POST", "/api/auth/register", "", registerBody(name, "user")), http.StatusConflict)
	}
	for _, body := range []string{
		`{"username":"x","password":"short","requested_role":"user"}`,
		registerBody("x", "root"), registerBody(" ", "user"), `{`,
	} {
		wantStatus(t, send(h, "POST", "/api/auth/register", "", body), http.StatusBadRequest)
	}
	req := httptest.NewRequest("POST", "/api/auth/register", strings.NewReader(registerBody("x", "user")))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	wantStatus(t, rec, http.StatusUnsupportedMediaType)

	wantStatus(t, send(h, "GET", "/api/account-requests", "", ""), http.StatusUnauthorized)
	wantStatus(t, send(h, "GET", "/api/account-requests", user, ""), http.StatusForbidden)
	wantStatus(t, send(h, "GET", "/api/account-requests?status=bad", admin, ""), http.StatusBadRequest)
	wantStatus(t, send(h, "POST", "/api/account-requests/"+id+"/approve", admin, `{"role":"root"}`), http.StatusBadRequest)

	deny := send(h, "POST", "/api/account-requests/"+id+"/deny", admin, "")
	wantStatus(t, deny, http.StatusOK)
	noHash(t, deny)
	if a, _, err := store.GetAccountRequest(context.Background(), id); err != nil || a.PasswordHash != "" || a.Status != db.AccountDenied {
		t.Errorf("request %+v, %v", a, err)
	}
	wantStatus(t, send(h, "POST", "/api/account-requests/"+id+"/deny", admin, ""), http.StatusConflict)
	for _, action := range []string{"approve", "deny"} {
		wantStatus(t, send(h, "POST", "/api/account-requests/nope/"+action, admin, ""), http.StatusNotFound)
	}
}

func TestRegisterCap(t *testing.T) {
	h, store := authSetup(t)
	newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	for i := range db.MaxPendingAccountRequests {
		if _, err := store.CreateAccountRequest(context.Background(), fmt.Sprint("u", i), "h", db.RoleUser); err != nil {
			t.Fatal(err)
		}
	}
	wantStatus(t, send(h, "POST", "/api/auth/register", "", registerBody("extra", "user")), http.StatusTooManyRequests)
}
