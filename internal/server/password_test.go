package server

import (
	"context"
	"net/http"
	"testing"
	"time"

	"serverus/internal/auth"
	"serverus/internal/db"
)

func TestChangePassword(t *testing.T) {
	h, store := authSetup(t)
	newSession(t, store, "boss", db.RoleAdmin, time.Hour) // login needs a set-up node
	ctx := context.Background()
	hash, err := auth.HashPassword("old password")
	if err != nil {
		t.Fatal(err)
	}
	user, err := store.CreateUser(ctx, "carol", hash, db.RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	login := func(password string, status int) {
		t.Helper()
		wantStatus(t, send(h, "POST", "/api/auth/login", "", `{"username":"carol","password":"`+password+`"}`), status)
	}
	_, token := newSessionFor(t, store, user, "current")
	_, other := newSessionFor(t, store, user, "other")
	change := func(token, current, next string, status int) {
		t.Helper()
		body := `{"current_password":"` + current + `","new_password":"` + next + `"}`
		wantStatus(t, send(h, "POST", "/api/auth/password", token, body), status)
	}

	change("", "old password", "new password", http.StatusUnauthorized)
	change(token, "wrong password", "new password", http.StatusBadRequest)
	change(token, "old password", "short", http.StatusBadRequest)
	login("old password", http.StatusOK)

	change(token, "old password", "new password", http.StatusOK)
	login("old password", http.StatusUnauthorized)
	login("new password", http.StatusOK)
	wantStatus(t, send(h, "GET", "/api/auth/me", token, ""), http.StatusOK)
	wantStatus(t, send(h, "GET", "/api/auth/me", other, ""), http.StatusUnauthorized)

	// Peers only take the hash if it is newer than theirs.
	cluster, err := store.ExportCluster(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range cluster.Users {
		if u.SyncID == user.SyncID && !auth.VerifyPassword("new password", u.PasswordHash) {
			t.Fatal("exported hash was not updated")
		}
	}
}

// newSessionFor logs an existing user in under a token of its own.
func newSessionFor(t *testing.T, store *db.DB, u db.User, token string) (db.User, string) {
	t.Helper()
	err := store.CreateSession(context.Background(), db.Session{
		TokenHash: auth.HashToken(token), UserID: u.ID, ExpiresAt: time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	return u, token
}
