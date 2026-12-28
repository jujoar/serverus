package server

import (
	"context"
	"net/http"
	"testing"
	"time"

	"serverus/internal/db"
)

type refInbox struct {
	Notifications []notificationView `json:"notifications"`
	Tabs          pendingTabs        `json:"pending_tabs"`
}

func adminInbox(t *testing.T, h http.Handler, token string) refInbox {
	t.Helper()
	return decode[refInbox](t, send(h, "GET", "/api/notifications", token, ""), 200)
}

// actionStatuses maps each notification's ref_id to its action_status.
func actionStatuses(in refInbox) map[string]string {
	out := map[string]string{}
	for _, n := range in.Notifications {
		out[n.RefID] = n.ActionStatus
	}
	return out
}

func TestNotificationRefsAndPendingCounts(t *testing.T) {
	h, _, user, admin := moderation(t, t.TempDir())
	account := register(t, h, "ann", "user")
	rec := send(h, "POST", gameURL+"requests", user, `{"provider_song_id":"abc","title":"Song"}`)
	wantStatus(t, rec, http.StatusCreated)
	song := decodeJSON[requestView](t, rec.Body.Bytes()).ID
	register(t, h, "ben", "user")

	got := adminInbox(t, h, admin)
	if got.Tabs != (pendingTabs{Admin: 3, AdminSongs: 1, AdminAccess: 2}) {
		t.Errorf("tabs = %+v", got.Tabs)
	}
	for _, n := range got.Notifications {
		want := "admin:access"
		if n.Kind == db.KindSongRequest {
			want = "admin:songs"
		}
		if n.RefID == "" || n.LinkTab != want || n.ActionStatus != "pending" {
			t.Errorf("notification %+v", n)
		}
	}

	wantStatus(t, send(h, "POST", "/api/account-requests/"+account+"/approve", admin, ""), http.StatusOK)
	wantStatus(t, send(h, "POST", gameURL+"requests/"+song+"/deny", admin, ""), http.StatusOK)
	got = adminInbox(t, h, admin)
	if s := actionStatuses(got); s[account] != "approved" || s[song] != "denied" {
		t.Errorf("action statuses = %v", s)
	}
	if got.Tabs != (pendingTabs{Admin: 1, AdminAccess: 1}) {
		t.Errorf("tabs after review = %+v", got.Tabs)
	}
}

func TestReopenAndRevokeAccountRequest(t *testing.T) {
	h, store := authSetup(t)
	_, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	id := register(t, h, "carl", "user")
	url := "/api/account-requests/" + id + "/"
	login := func() int {
		return send(h, "POST", "/api/auth/login", "", `{"username":"carl","password":"password123"}`).Code
	}

	wantStatus(t, send(h, "POST", url+"revoke", admin, ""), http.StatusConflict) // still pending
	wantStatus(t, send(h, "POST", url+"deny", admin, ""), http.StatusOK)
	// Twice round, so that a revoked request proves it can be approved again.
	for range 2 {
		wantStatus(t, send(h, "POST", url+"approve", admin, ""), http.StatusOK)
		if code := login(); code != http.StatusOK {
			t.Fatalf("login after approval = %d", code)
		}
		rec := send(h, "POST", url+"revoke", admin, "")
		wantStatus(t, rec, http.StatusOK)
		noHash(t, rec)
		if code := login(); code != http.StatusUnauthorized {
			t.Fatalf("login after revocation = %d", code)
		}
	}

	// The name was taken in the meantime.
	newSession(t, store, "Carl", db.RoleUser, time.Hour)
	wantStatus(t, send(h, "POST", url+"approve", admin, ""), http.StatusConflict)
}

func TestRevokeProtectsAdmins(t *testing.T) {
	h, store := authSetup(t)
	ctx := context.Background()
	boss, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	id := register(t, h, "dana", "admin")
	url := "/api/account-requests/" + id + "/"
	wantStatus(t, send(h, "POST", url+"approve", admin, ""), http.StatusOK)
	dana, _, err := store.GetUserByUsername(ctx, "dana")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := store.RevokeAccountRequest(ctx, id, dana.ID); err == nil {
		t.Error("an admin revoked their own account")
	}
	wantStatus(t, send(h, "POST", url+"revoke", admin, ""), http.StatusConflict) // admin role
	if err := store.DeleteUser(ctx, boss.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RevokeAccountRequest(ctx, id, boss.ID); err == nil {
		t.Error("revoked the last admin")
	}
	if _, found, err := store.GetUserByID(ctx, dana.ID); err != nil || !found {
		t.Errorf("the account is gone: %v", err)
	}
}

func TestReopenAndRevokeSongRequest(t *testing.T) {
	h, store, user, admin := moderation(t, t.TempDir())
	rec := send(h, "POST", gameURL+"requests", user, `{"provider_song_id":"abc","title":"Song"}`)
	wantStatus(t, rec, http.StatusCreated)
	url := gameURL + "requests/" + decodeJSON[requestView](t, rec.Body.Bytes()).ID + "/"
	approve := func() requestView {
		t.Helper()
		rec := send(h, "POST", url+"approve", admin, "")
		wantStatus(t, rec, http.StatusOK)
		return decodeJSON[requestView](t, rec.Body.Bytes())
	}

	wantStatus(t, send(h, "POST", url+"revoke", admin, ""), http.StatusConflict) // still pending
	wantStatus(t, send(h, "POST", url+"deny", admin, ""), http.StatusOK)
	first := approve()
	if first.Status != db.RequestApproved || first.DownloadID == "" {
		t.Fatalf("approved %+v", first)
	}

	wantStatus(t, send(h, "POST", url+"revoke", user, ""), http.StatusForbidden)
	rec = send(h, "POST", url+"revoke", admin, "")
	wantStatus(t, rec, http.StatusOK)
	if got := decodeJSON[requestView](t, rec.Body.Bytes()); got.Status != db.RequestDenied || got.DownloadID != "" {
		t.Errorf("revoked %+v", got)
	}
	queued, _, err := store.GetDownload(context.Background(), first.DownloadID)
	if err != nil || queued.Status != db.StatusFailed || queued.ErrorMessage != "cancelled" {
		t.Errorf("download %+v, %v", queued, err)
	}
	if second := approve(); second.DownloadID == first.DownloadID {
		t.Errorf("no new download: %+v", second)
	}
}
