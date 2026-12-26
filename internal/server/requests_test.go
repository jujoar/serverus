package server

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/providers"
)

// moderation returns a server-mode handler over dir, with a user and an admin
// token. The worker is not running, so approved downloads stay queued.
func moderation(t *testing.T, dir string) (h http.Handler, store *db.DB, user, admin string) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	registry := providers.NewRegistry()
	registry.Register(providers.NewEnchorProvider())
	dirs := map[string]string{"clone-hero": dir}
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{SongsDirs: dirs}}
	h = New(cfg, store, WithDownloads(registry, downloader.New(store, registry, dirs)))
	_, user = newSession(t, store, "player", db.RoleUser, time.Hour)
	_, admin = newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	return h, store, user, admin
}

func decodeJSON[T any](t *testing.T, body []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return v
}

func TestSongRequests(t *testing.T) {
	h, _, user, admin := moderation(t, t.TempDir())
	url := gameURL + "requests"
	create := func(id string) requestView {
		t.Helper()
		rec := send(h, "POST", url, user, `{"provider_song_id":"`+id+`","title":"Song"}`)
		wantStatus(t, rec, http.StatusCreated)
		return decodeJSON[requestView](t, rec.Body.Bytes())
	}
	first, duplicate, third := create("abc"), create("abc"), create("def")
	if first.Status != db.RequestPending || first.RequestedByUsername != "player" || first.ProviderID == "" {
		t.Errorf("created %+v", first)
	}
	wantStatus(t, send(h, "POST", url, user, `{}`), http.StatusBadRequest)
	wantStatus(t, send(h, "POST", url, user, `{"provider_song_id":"x","provider_id":"nope"}`), http.StatusNotFound)
	wantStatus(t, send(h, "POST", url, "", `{"provider_song_id":"x"}`), http.StatusUnauthorized)
	wantStatus(t, send(h, "GET", url+"?status=bogus", user, ""), http.StatusBadRequest)
	wantStatus(t, send(h, "GET", url+"?limit=0", user, ""), http.StatusBadRequest)

	approve := url + "/" + first.ID + "/approve"
	wantStatus(t, send(h, "POST", approve, user, ""), http.StatusForbidden)
	rec := send(h, "POST", approve, admin, "")
	wantStatus(t, rec, http.StatusOK)
	got := decodeJSON[requestView](t, rec.Body.Bytes())
	if got.Status != db.RequestApproved || got.DownloadID == "" || got.ReviewedBy == 0 {
		t.Errorf("approved %+v", got)
	}
	wantStatus(t, send(h, "POST", approve, admin, ""), http.StatusConflict)
	wantStatus(t, send(h, "POST", url+"/"+first.ID+"/deny", admin, ""), http.StatusConflict)
	wantStatus(t, send(h, "POST", url+"/"+duplicate.ID+"/approve", admin, ""), http.StatusConflict) // already queued
	wantStatus(t, send(h, "POST", url+"/missing/approve", admin, ""), http.StatusNotFound)
	wantStatus(t, send(h, "POST", url+"/"+third.ID+"/deny", admin, ""), http.StatusOK)

	for status, want := range map[string]int{"": 3, "pending": 1, "approved": 1, "denied": 1} {
		rec := send(h, "GET", url+"?status="+status, user, "")
		wantStatus(t, rec, http.StatusOK)
		list := decodeJSON[struct{ Requests []requestView }](t, rec.Body.Bytes())
		if len(list.Requests) != want {
			t.Errorf("status %q: %d requests, want %d", status, len(list.Requests), want)
		}
	}
}
