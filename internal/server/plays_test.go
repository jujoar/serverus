package server

import (
	"context"
	"net/http"
	"testing"

	"serverus/internal/db"
)

func TestPlays(t *testing.T) {
	h, store, user, _ := moderation(t, t.TempDir())
	err := store.UpsertSong(context.Background(), db.Song{
		GameID: "clone-hero", Title: "Known", Artist: "Band", FileType: "sng", FilePath: "known.sng",
	})
	if err != nil {
		t.Fatal(err)
	}
	url := gameURL + "plays"
	wantStatus(t, send(h, "POST", url, user, `{"device_name":"deck","title":"known","artist":"BAND"}`), http.StatusCreated)
	wantStatus(t, send(h, "POST", url, user, `{"device_name":"pc","title":"Unknown"}`), http.StatusCreated)
	wantStatus(t, send(h, "POST", url, user, `{"device_name":" ","title":"x"}`), http.StatusBadRequest)
	wantStatus(t, send(h, "POST", url, user, `{"device_name":"pc"}`), http.StatusBadRequest)
	wantStatus(t, send(h, "GET", url, "", ""), http.StatusUnauthorized)

	list := func(query string) []playView {
		t.Helper()
		rec := send(h, "GET", url+query, user, "")
		wantStatus(t, rec, http.StatusOK)
		return decodeJSON[struct{ Plays []playView }](t, rec.Body.Bytes()).Plays
	}
	all := list("")
	if len(all) != 2 || all[0].Title != "Unknown" || all[0].SongID != nil || all[1].SongID == nil {
		t.Errorf("plays %+v", all)
	}
	if got := list("?device=deck"); len(got) != 1 || got[0].DeviceName != "deck" {
		t.Errorf("by device %+v", got)
	}
	if got := list("?limit=1"); len(got) != 1 {
		t.Errorf("limit: %+v", got)
	}
}
