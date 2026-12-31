package server

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/recycle"
)

// fakeBin records what would have gone to the Recycle Bin during one test.
func fakeBin(t *testing.T, fail error) *[]string {
	t.Helper()
	moved, previous := &[]string{}, recycle.Trash
	recycle.Trash = func(path string) error {
		if fail != nil {
			return fail
		}
		*moved = append(*moved, filepath.Base(path))
		return os.RemoveAll(path)
	}
	t.Cleanup(func() { recycle.Trash = previous })
	return moved
}

// healthy writes a playable song folder.
func healthy(t *testing.T, root, dir, name string) {
	t.Helper()
	write(t, filepath.Join(root, filepath.FromSlash(dir), "song.ini"), "[song]\nname = "+name+"\nartist = Band\n")
	write(t, filepath.Join(root, filepath.FromSlash(dir), "notes.chart"), "[ExpertSingle]\n{\n0 = N 0 0\n}\n")
	write(t, filepath.Join(root, filepath.FromSlash(dir), "song.ogg"), "audio of "+name)
}

func rescanned(t *testing.T, h http.Handler, admin string) {
	t.Helper()
	wantStatus(t, send(h, "POST", gameURL+"rescan", admin, ""), http.StatusOK)
}

type deleteReply struct{ Results []removal }

func deletePaths(t *testing.T, h http.Handler, admin, mode string, paths ...string) map[string]string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"paths": paths, "mode": mode})
	rec := send(h, "POST", gameURL+"doctor/delete", admin, string(body))
	wantStatus(t, rec, http.StatusOK)
	got := map[string]string{}
	for _, r := range decodeJSON[deleteReply](t, rec.Body.Bytes()).Results {
		got[r.Path] = r.Status + " " + r.Code
	}
	return got
}

func TestLibraryToolsAreAdminOnly(t *testing.T) {
	root := t.TempDir()
	healthy(t, root, "one", "One")
	h, store, user, admin := moderation(t, root)
	rescanned(t, h, admin)
	song := gameURL + "songs/" + songIDs(t, store)["one"]
	for _, c := range [][3]string{
		{"GET", gameURL + "doctor", ""},
		{"POST", gameURL + "doctor/delete", `{"paths":["one"],"mode":"recycle"}`},
		{"GET", song + "/ini", ""},
		{"PATCH", song + "/ini", `{"fields":{"name":"x"}}`},
		{"POST", song + "/move", `{"folder":"two"}`},
	} {
		wantStatus(t, send(h, c[0], c[1], user, c[2]), http.StatusForbidden)
		wantStatus(t, send(h, c[0], c[1], "", c[2]), http.StatusUnauthorized)
	}
	if _, err := os.Stat(filepath.Join(root, "one", "song.ini")); err != nil {
		t.Fatal(err)
	}
}

func TestDoctorScanAndDelete(t *testing.T) {
	moved := fakeBin(t, nil)
	root := t.TempDir()
	healthy(t, root, "Pack/Original", "Same")
	healthy(t, root, "Pack/Original (copy)", "Same")
	write(t, filepath.Join(root, "Pack", "noini", "notes.chart"), "n")
	write(t, filepath.Join(root, "bad.sng"), "broken")
	outside := filepath.Join(filepath.Dir(root), "outside.sng")
	write(t, outside, "precious")
	h, store, _, admin := moderation(t, root)
	rescanned(t, h, admin)
	store.SetPublisher("me")
	ids := songIDs(t, store)
	if err := store.RecordPlay(context.Background(), playOf("clone-hero", ids, "Pack/Original (copy)")); err != nil {
		t.Fatal(err)
	}

	rec := send(h, "GET", gameURL+"doctor", admin, "")
	wantStatus(t, rec, http.StatusOK)
	type found struct {
		Path        string
		SongID      int64 `json:"song_id"`
		Recommended bool
		Reasons     []string
	}
	report := decodeJSON[struct {
		Checked    int
		Duplicates []struct{ Copies []found }
		Broken     []found
	}](t, rec.Body.Bytes())
	if report.Checked != 4 || len(report.Duplicates) != 1 || len(report.Broken) != 2 {
		t.Fatalf("report %s", rec.Body)
	}
	copies := report.Duplicates[0].Copies
	if copies[0].Path != "Pack/Original" || !copies[0].Recommended || copies[1].Recommended || copies[1].SongID == 0 {
		t.Errorf("copies %+v", copies)
	}

	got := deletePaths(t, h, admin, "recycle",
		"Pack/Original (copy)", "Pack/noini", "bad.sng", "Pack", "../outside.sng", ".", "gone", "bad.sng")
	for path, want := range map[string]string{
		"Pack/Original (copy)": "deleted ", "Pack/noini": "deleted ", "bad.sng": "deleted ", "gone": "deleted ",
		"Pack": "failed holds_songs", "../outside.sng": "failed unsafe_path", ".": "failed unsafe_path",
	} {
		if got[path] != want {
			t.Errorf("%s: %q, want %q", path, got[path], want)
		}
	}
	if len(*moved) != 3 {
		t.Errorf("moved to the bin: %v", *moved)
	}
	for _, p := range []string{outside, filepath.Join(root, "Pack", "Original", "song.ini")} {
		if _, err := os.Stat(p); err != nil {
			t.Error(err)
		}
	}
	after := songIDs(t, store)
	if len(after) != 1 || after["Pack/Original"] == "" {
		t.Errorf("catalog %v", after)
	}
	tombstones, err := store.ListTombstones(context.Background(), time.Time{})
	if err != nil || len(tombstones) == 0 {
		t.Errorf("nothing to tell peers: %v %v", tombstones, err)
	}
	for _, body := range []string{`{"paths":[]}`, `{`} {
		wantStatus(t, send(h, "POST", gameURL+"doctor/delete", admin, body), http.StatusBadRequest)
	}
}

func TestDoctorDeleteHonorsDeleteMode(t *testing.T) {
	root := t.TempDir()
	healthy(t, root, "one", "One")
	healthy(t, root, "two", "Two")
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": root}}}
	h := New(cfg, store)
	_, admin := newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	rescanned(t, h, admin)

	// No bin for this drive: the song stays, on disk and in the catalog.
	fakeBin(t, recycle.ErrUnavailable)
	if got := deletePaths(t, h, admin, "recycle", "one"); got["one"] != "failed recycle_unavailable" {
		t.Errorf("unavailable: %v", got)
	}
	if ids := songIDs(t, store); ids["one"] == "" {
		t.Error("gone from the catalog")
	}
	if _, err := os.Stat(filepath.Join(root, "one")); err != nil {
		t.Error(err)
	}

	// The setting changed after the admin was told the files would be kept.
	cfg.DeleteMode = config.DeletePermanent
	cfg.SetLive(config.Live{DeleteMode: config.DeletePermanent})
	wantStatus(t, send(h, "POST", gameURL+"doctor/delete", admin, `{"paths":["one"],"mode":"recycle"}`), http.StatusConflict)
	if _, err := os.Stat(filepath.Join(root, "one")); err != nil {
		t.Error("deleted although refused:", err)
	}
	// Permanent deletion does not touch the bin, which fails here.
	if got := deletePaths(t, h, admin, "permanent", "one", "two"); got["one"] != "deleted " || got["two"] != "deleted " {
		t.Errorf("permanent: %v", got)
	}
}
