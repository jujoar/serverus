package server

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"serverus/internal/db"
)

func TestUpdateRoleAndDeleteUser(t *testing.T) {
	h, store := authSetup(t)
	boss, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	other, token := newSession(t, store, "other", db.RoleUser, time.Hour)
	self := fmt.Sprintf("/api/users/%d", boss.ID)
	url := fmt.Sprintf("/api/users/%d", other.ID)

	wantStatus(t, send(h, "PATCH", url, token, `{"role":"admin"}`), http.StatusForbidden)
	wantStatus(t, send(h, "PATCH", url, admin, `{"role":"admin"}`), http.StatusOK)
	wantStatus(t, send(h, "GET", "/api/users", token, ""), http.StatusOK)
	wantStatus(t, send(h, "PATCH", url, admin, `{"role":"user","active":false}`), http.StatusOK)
	got, _, err := store.GetUserByID(context.Background(), other.ID)
	if err != nil || got.Role != db.RoleUser || got.Active {
		t.Errorf("user %+v, %v", got, err)
	}
	wantStatus(t, send(h, "GET", "/api/auth/me", token, ""), http.StatusUnauthorized)

	for _, body := range []string{`{}`, `{"role":"root"}`} {
		wantStatus(t, send(h, "PATCH", url, admin, body), http.StatusBadRequest)
	}
	// boss is now the only active admin and may not give that up.
	for _, body := range []string{`{"role":"user"}`, `{"active":false}`} {
		wantStatus(t, send(h, "PATCH", self, admin, body), http.StatusBadRequest)
	}
	wantStatus(t, send(h, "DELETE", self, admin, ""), http.StatusBadRequest)

	wantStatus(t, send(h, "PATCH", "/api/users/999", admin, `{"role":"user"}`), http.StatusNotFound)
	wantStatus(t, send(h, "DELETE", url, admin, ""), http.StatusOK)
	wantStatus(t, send(h, "DELETE", url, admin, ""), http.StatusNotFound)
	wantStatus(t, send(h, "DELETE", "/api/users/abc", admin, ""), http.StatusBadRequest)
}
