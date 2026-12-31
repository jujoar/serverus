package server

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"serverus/internal/db"
)

func TestCancelDownloadPermissions(t *testing.T) {
	h, store, user, admin := moderation(t, t.TempDir())
	_, other := newSession(t, store, "rival", db.RoleUser, time.Hour)

	// The admin approves the user's request and queues one of their own.
	rec := send(h, "POST", gameURL+"requests", user, `{"provider_song_id":"abc","title":"Song"}`)
	wantStatus(t, rec, http.StatusCreated)
	request := decodeJSON[requestView](t, rec.Body.Bytes()).ID
	rec = send(h, "POST", gameURL+"requests/"+request+"/approve", admin, "")
	wantStatus(t, rec, http.StatusOK)
	mine := decodeJSON[requestView](t, rec.Body.Bytes()).DownloadID
	theirs := decode[downloadView](t, send(h, "POST", gameURL+"downloads", admin, `{"provider_song_id":"def"}`), 202)
	if theirs.Status != db.StatusPending || !theirs.CanCancel || theirs.SpeedBPS != 0 {
		t.Errorf("queued = %+v", theirs)
	}

	mayCancel := func(token string) map[string]bool {
		t.Helper()
		out := map[string]bool{}
		for _, d := range decode[struct{ Downloads []downloadView }](t, send(h, "GET", gameURL+"downloads", token, ""), 200).Downloads {
			out[d.ID] = d.CanCancel
		}
		return out
	}
	for token, want := range map[string][2]bool{admin: {true, true}, user: {true, false}, other: {false, false}} {
		if got := mayCancel(token); got[mine] != want[0] || got[theirs.ID] != want[1] {
			t.Errorf("can_cancel = %v, want %v", got, want)
		}
	}

	url := func(id string) string { return gameURL + "downloads/" + id + "/cancel" }
	wantStatus(t, send(h, "POST", url(mine), "", ""), http.StatusUnauthorized)
	wantStatus(t, send(h, "POST", url(mine), other, ""), http.StatusForbidden)
	wantStatus(t, send(h, "POST", url(theirs.ID), user, ""), http.StatusForbidden)
	wantStatus(t, send(h, "POST", url("nope"), admin, ""), http.StatusNotFound)
	wantStatus(t, send(h, "POST", "/api/games/beat-saber/downloads/"+mine+"/cancel", admin, ""), http.StatusNotFound)
	wantStatus(t, send(h, "GET", url(mine), admin, ""), http.StatusMethodNotAllowed)

	// By its requester, then again, then by an admin: all the same answer.
	for _, token := range []string{user, user, admin} {
		rec := send(h, "POST", url(mine), token, "")
		got := decode[downloadView](t, rec, 200)
		if got.Status != statusCancelled || got.ErrorMessage != "" || got.CanCancel {
			t.Errorf("cancelled = %+v", got)
		}
		if !strings.Contains(rec.Body.String(), `"speed_bps":0`) {
			t.Errorf("no speed_bps: %s", rec.Body)
		}
	}
	decode[downloadView](t, send(h, "POST", url(theirs.ID), admin, ""), 200)

	// A finished download cannot be cancelled.
	done := db.Download{ID: "done", GameID: "clone-hero", ProviderID: "enchor", ProviderSongID: "x", Status: db.StatusCompleted}
	if err := store.CreateDownload(context.Background(), done); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, send(h, "POST", url("done"), admin, ""), http.StatusConflict)
}
