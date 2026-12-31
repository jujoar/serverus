package server

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/sng/sngtest"
)

type iniView struct {
	FileHash string `json:"file_hash"`
	Editable bool
	Reason   string
	Fields   map[string]string
}

const oldIni = "[song]\r\nname = Old\r\nartist = Band\r\nfrets = Someone\r\n; keep me\r\ndiff_guitar = 3\r\n" +
	"video_start_time = -100\r\nmy_key = 1\r\n"

func catalog(t *testing.T, h http.Handler, store *db.DB, admin string) map[string]db.Song {
	t.Helper()
	songs, err := store.ListSongsByGame(context.Background(), "clone-hero")
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]db.Song{}
	for _, s := range songs {
		byPath[s.FilePath] = s
	}
	return byPath
}

func TestEditSongIni(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "one", "Song.ini"), oldIni)
	write(t, filepath.Join(root, "one", "notes.chart"), "n")
	write(t, filepath.Join(root, "two.sng"), string(sngtest.Build([]string{"name", "Packed", "charter", "C"})))
	h, store, _, admin := moderation(t, root)
	rescanned(t, h, admin)
	before := catalog(t, h, store, admin)
	ids := songIDs(t, store)
	url := gameURL + "songs/" + ids["one"] + "/ini"

	rec := send(h, "GET", url, admin, "")
	wantStatus(t, rec, http.StatusOK)
	view := decodeJSON[iniView](t, rec.Body.Bytes())
	if !view.Editable || view.Fields["name"] != "Old" || view.Fields["charter"] != "Someone" || view.FileHash == "" {
		t.Fatalf("view %+v", view)
	}

	for _, body := range []string{
		`{"fields":{"name":""}}`, `{"fields":{"album":"a\nmy_key = 2"}}`, `{"fields":{"song_length":"-1"}}`,
		`{"fields":{"delay":"soon"}}`, `{"fields":{"preview_start_time":"-2"}}`, `{"fields":{"diff_guitar":"1"}}`,
	} {
		wantStatus(t, send(h, "PATCH", url, admin, body), http.StatusBadRequest)
	}
	wantStatus(t, send(h, "PATCH", url, admin, `{"fields":{"name":"New"},"file_hash":"stale"}`), http.StatusConflict)

	rec = send(h, "PATCH", url, admin,
		`{"fields":{"name":" New ","charter":"Me","delay":"-25","year":""},"file_hash":"`+view.FileHash+`"}`)
	wantStatus(t, rec, http.StatusOK)
	data, err := os.ReadFile(filepath.Join(root, "one", "Song.ini"))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer("name = Old", "name = New", "frets = Someone", "frets = Me").Replace(oldIni) +
		"charter = Me\r\ndelay = -25\r\n"
	if string(data) != want {
		t.Errorf("song.ini %q\nwant %q", data, want)
	}
	entries, _ := os.ReadDir(filepath.Join(root, "one"))
	if len(entries) != 2 {
		t.Errorf("temporary files left: %v", entries)
	}
	after := catalog(t, h, store, admin)["one"]
	if after.ID != before["one"].ID || after.Title != "New" || after.Charter != "Me" ||
		after.FileHash == before["one"].FileHash || !after.ModifiedAt.After(before["one"].ModifiedAt) {
		t.Errorf("catalog %+v", after)
	}

	// A .sng is shown, never rewritten.
	sngURL := gameURL + "songs/" + ids["two.sng"]
	packed, _ := os.ReadFile(filepath.Join(root, "two.sng"))
	rec = send(h, "GET", sngURL+"/ini", admin, "")
	wantStatus(t, rec, http.StatusOK)
	if v := decodeJSON[iniView](t, rec.Body.Bytes()); v.Editable || v.Reason != "sng" || v.Fields["name"] != "Packed" {
		t.Errorf("sng view %+v", v)
	}
	wantStatus(t, send(h, "PATCH", sngURL+"/ini", admin, `{"fields":{"name":"x"}}`), http.StatusConflict)
	wantStatus(t, send(h, "POST", sngURL+"/move", admin, `{"folder":"x"}`), http.StatusConflict)
	if now, _ := os.ReadFile(filepath.Join(root, "two.sng")); string(now) != string(packed) {
		t.Error("the package changed")
	}
}

func TestReadOnlyNodeDoesNotEdit(t *testing.T) {
	root := t.TempDir()
	healthy(t, root, "one", "One")
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	cfg := &config.Config{Mode: config.ModeNode, SyncMode: config.SyncReadOnly,
		Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": root}}}
	h := New(cfg, store)
	_, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	rescanned(t, h, admin)
	song := gameURL + "songs/" + songIDs(t, store)["one"]
	rec := send(h, "GET", song+"/ini", admin, "")
	if v := decodeJSON[iniView](t, rec.Body.Bytes()); v.Editable || v.Reason != "read_only" {
		t.Errorf("view %+v", v)
	}
	wantStatus(t, send(h, "PATCH", song+"/ini", admin, `{"fields":{"name":"x"}}`), http.StatusForbidden)
	wantStatus(t, send(h, "POST", song+"/move", admin, `{"folder":"two"}`), http.StatusForbidden)
}

func TestMoveSongFolder(t *testing.T) {
	root := t.TempDir()
	healthy(t, root, "Pack/One", "One")
	healthy(t, root, "Two", "Two")
	h, store, _, admin := moderation(t, root)
	rescanned(t, h, admin)
	store.SetPublisher("me")
	ctx := context.Background()
	before := catalog(t, h, store, admin)["Pack/One"]
	ids := songIDs(t, store)
	if err := store.RecordPlay(ctx, playOf("clone-hero", ids, "Pack/One")); err != nil {
		t.Fatal(err)
	}
	url := gameURL + "songs/" + ids["Pack/One"] + "/move"

	for folder, status := range map[string]int{
		"../escape": http.StatusBadRequest, "/abs": http.StatusBadRequest, `C:\\abs`: http.StatusBadRequest,
		"": http.StatusBadRequest, "Pack/One/inside": http.StatusBadRequest,
		"Two": http.StatusConflict, "Two/inside": http.StatusConflict,
	} {
		wantStatus(t, send(h, "POST", url, admin, `{"folder":"`+folder+`"}`), status)
	}
	wantStatus(t, send(h, "POST", url, admin, `{"folder":"Pack/One"}`), http.StatusOK) // nothing to do

	rec := send(h, "POST", url, admin, `{"folder":"Artist: X/One?"}`)
	wantStatus(t, rec, http.StatusOK)
	if got := decodeJSON[struct {
		Path string `json:"file_path"`
	}](t, rec.Body.Bytes()); got.Path != "Artist- X/One_" {
		t.Fatalf("path %q", got.Path)
	}
	after := catalog(t, h, store, admin)["Artist- X/One_"]
	if after.ID != before.ID || after.FileHash != before.FileHash {
		t.Errorf("catalog %+v", after)
	}
	if _, err := os.Stat(filepath.Join(root, "Pack")); !os.IsNotExist(err) {
		t.Errorf("empty pack left: %v", err)
	}
	plays, err := store.ListPlaysByGame(ctx, "clone-hero", "", 0)
	if err != nil || len(plays) != 1 || plays[0].SongID != before.ID {
		t.Errorf("history %+v %v", plays, err)
	}
	tombs := func() map[string]time.Time {
		list, err := store.ListTombstones(ctx, time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]time.Time{}
		for _, tomb := range list {
			m[tomb.EntityType+" "+tomb.EntityKey] = tomb.DeletedAt
		}
		return m
	}
	// The old path only: a tombstone for the hash would delete the song itself.
	if m := tombs(); len(m) != 1 || m["song clone-hero/Pack/One"].IsZero() {
		t.Errorf("tombstones %v", m)
	}
	// A rescan neither duplicates it nor forgets it.
	rescanned(t, h, admin)
	if c := catalog(t, h, store, admin); len(c) != 2 || c["Artist- X/One_"].ID != before.ID {
		t.Errorf("after rescan %v", c)
	}

	wantStatus(t, send(h, "POST", url, admin, `{"folder":"Pack/One"}`), http.StatusOK)
	back := catalog(t, h, store, admin)["Pack/One"]
	m := tombs()
	if len(m) != 1 || m["song clone-hero/Artist- X/One_"].IsZero() || !back.ModifiedAt.After(before.ModifiedAt) {
		t.Errorf("moved back: %v, %+v", m, back)
	}
}
