package server

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"serverus/internal/db"
	"serverus/internal/scanner"
)

func TestRescanAndDelete(t *testing.T) {
	root := t.TempDir()
	h, store, user, admin := moderation(t, root)
	ctx := context.Background()
	write(t, filepath.Join(root, "one.sng"), "data")
	write(t, filepath.Join(root, "pack", "two", "song.ini"), "name=Two\nartist=Band")
	write(t, filepath.Join(root, "pack", "keep.txt"), "keep")

	wantStatus(t, send(h, "POST", gameURL+"rescan", user, ""), http.StatusForbidden)
	rec := send(h, "POST", gameURL+"rescan", admin, "")
	wantStatus(t, rec, http.StatusOK)
	if got := decodeJSON[struct{ Synced int }](t, rec.Body.Bytes()); got.Synced != 2 {
		t.Fatalf("synced %d, want 2", got.Synced)
	}

	rec = send(h, "GET", gameURL+"scan-status", user, "")
	wantStatus(t, rec, http.StatusOK)
	want := scanner.Status{GameID: "clone-hero", Phase: scanner.PhaseIdle, Processed: 2, Total: 2, Percent: 100}
	if got := decodeJSON[scanner.Status](t, rec.Body.Bytes()); got != want {
		t.Fatalf("scan status %+v, want %+v", got, want)
	}
	wantStatus(t, send(h, "GET", gameURL+"scan-status", "", ""), http.StatusUnauthorized)

	ids := songIDs(t, store)
	if err := store.RecordPlay(ctx, playOf("clone-hero", ids, "pack/two")); err != nil {
		t.Fatal(err)
	}
	songURL := func(path string) string { return gameURL + "songs/" + ids[path] }
	wantStatus(t, send(h, "DELETE", songURL("one.sng"), user, ""), http.StatusForbidden)
	for _, path := range []string{"one.sng", "pack/two"} {
		wantStatus(t, send(h, "DELETE", songURL(path), admin, ""), http.StatusOK)
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); !os.IsNotExist(err) {
			t.Errorf("%s still on disk: %v", path, err)
		}
		wantStatus(t, send(h, "DELETE", songURL(path), admin, ""), http.StatusNotFound)
	}
	if _, err := os.Stat(filepath.Join(root, "pack", "keep.txt")); err != nil {
		t.Error("sibling file removed:", err)
	}
	plays, err := store.ListPlaysByGame(ctx, "clone-hero", "", 0)
	if err != nil || len(plays) != 1 || plays[0].SongID != 0 {
		t.Errorf("history %+v, %v; want one play without song", plays, err)
	}
}

func playOf(gameID string, ids map[string]string, path string) db.Play {
	id, _ := strconv.ParseInt(ids[path], 10, 64)
	return db.Play{GameID: gameID, SongID: id, Title: "Two", DeviceName: "pc"}
}

func TestDeleteSongSafety(t *testing.T) {
	root := t.TempDir()
	h, store, _, admin := moderation(t, root)
	outside := filepath.Join(filepath.Dir(root), "outside.sng")
	write(t, outside, "precious")
	for _, path := range []string{"../outside.sng", ".", "gone.sng"} {
		err := store.UpsertSong(context.Background(), db.Song{GameID: "clone-hero", FileType: "sng", FilePath: path})
		if err != nil {
			t.Fatal(err)
		}
	}
	ids := songIDs(t, store)
	for path, want := range map[string]int{
		"../outside.sng": http.StatusBadRequest,
		".":              http.StatusBadRequest,
		"gone.sng":       http.StatusOK, // already removed from disk
	} {
		wantStatus(t, send(h, "DELETE", gameURL+"songs/"+ids[path], admin, ""), want)
	}
	for _, p := range []string{outside, root} {
		if _, err := os.Stat(p); err != nil {
			t.Error(err)
		}
	}
}
