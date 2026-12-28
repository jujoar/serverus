package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"serverus/internal/db"
)

type inbox struct {
	Notifications []notificationView `json:"notifications"`
	Unread        int                `json:"unread_count"`
}

func readInbox(t *testing.T, h http.Handler, token string) inbox {
	t.Helper()
	return decode[inbox](t, send(h, "GET", "/api/notifications", token, ""), 200)
}

func TestNotifications(t *testing.T) {
	h, store := authSetup(t)
	_, admin := newSession(t, store, "boss", db.RoleAdmin, sessionTTL)
	user, token := newSession(t, store, "player", db.RoleUser, sessionTTL)
	_, other := newSession(t, store, "other", db.RoleUser, sessionTTL)

	wantStatus(t, send(h, "GET", "/api/notifications", "", ""), 401)
	rec := send(h, "POST", "/api/auth/register", "",
		`{"username":"newbie","password":"password123","requested_role":"user"}`)
	wantStatus(t, rec, 201)

	got := readInbox(t, h, admin)
	if got.Unread != 1 || len(got.Notifications) != 1 || got.Notifications[0].Kind != db.KindAccessRequest ||
		got.Notifications[0].LinkTab != "admin:access" {
		t.Fatalf("admin inbox = %+v", got)
	}
	if got := readInbox(t, h, token); got.Unread != 0 || len(got.Notifications) != 0 {
		t.Fatalf("user sees admin alerts: %+v", got)
	}
	adminAlert := "/api/notifications/" + strconv.FormatInt(got.Notifications[0].ID, 10) + "/read"
	wantStatus(t, send(h, "POST", adminAlert, token, ""), 404)

	ctx := context.Background()
	for _, title := range []string{"first", "second"} {
		if err := store.CreateNotification(ctx, db.Notification{TargetUserSyncID: user.SyncID,
			Kind: db.KindSongRequestUpdate, Title: title}); err != nil {
			t.Fatal(err)
		}
	}
	mine := readInbox(t, h, token)
	if mine.Unread != 2 || mine.Notifications[0].Title != "second" {
		t.Fatalf("user inbox = %+v", mine)
	}
	if got := readInbox(t, h, other); got.Unread != 0 {
		t.Fatalf("another user sees them: %+v", got)
	}
	wantStatus(t, send(h, "POST", "/api/notifications/"+
		strconv.FormatInt(mine.Notifications[0].ID, 10)+"/read", token, ""), 200)
	if got := readInbox(t, h, token); got.Unread != 1 || !got.Notifications[0].Read {
		t.Fatalf("after one read = %+v", got)
	}
	wantStatus(t, send(h, "POST", "/api/notifications/read-all", token, ""), 200)
	if got := readInbox(t, h, token); got.Unread != 0 {
		t.Fatalf("after read-all = %+v", got)
	}
	if got := readInbox(t, h, admin); got.Unread != 1 {
		t.Fatalf("a user's read-all touched admin alerts: %+v", got)
	}
}

func TestSongLabel(t *testing.T) {
	got, _ := json.Marshal([]string{songLabel("", "x"), songLabel("T", ""), songLabel("T", "A")})
	if string(got) != `["a song","T","A - T"]` {
		t.Errorf("labels = %s", got)
	}
}
