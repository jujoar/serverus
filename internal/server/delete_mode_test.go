package server

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/recycle"
)

// fakeTrash records what would go to the Recycle Bin, or fails with err.
func fakeTrash(t *testing.T, err error) *[]string {
	t.Helper()
	trashed := &[]string{}
	saved := recycle.Trash
	recycle.Trash = func(path string) error {
		if err != nil {
			return err
		}
		*trashed = append(*trashed, path)
		return os.RemoveAll(path)
	}
	t.Cleanup(func() { recycle.Trash = saved })
	return trashed
}

// deleteSetup is a node with a config file, two songs and an admin.
func deleteSetup(t *testing.T) (h http.Handler, store *db.DB, root, path, admin, user string) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	root, path = t.TempDir(), filepath.Join(t.TempDir(), "config.json")
	cfg := &config.Config{Mode: config.ModeNode, NodeName: "PC",
		Server: &config.ServerConfig{Port: 8080, SongsDirs: map[string]string{"clone-hero": root}}}
	if err := config.Save(path, *cfg); err != nil {
		t.Fatal(err)
	}
	h = New(cfg, store, WithConfigPath(path))
	_, admin = newSession(t, store, "boss", db.RoleAdmin, time.Hour)
	_, user = newSession(t, store, "guest", db.RoleUser, time.Hour)
	write(t, filepath.Join(root, "one.sng"), "data")
	write(t, filepath.Join(root, "two", "song.ini"), "name=Two\n")
	wantStatus(t, send(h, "POST", gameURL+"rescan", admin, ""), http.StatusOK)
	return h, store, root, path, admin, user
}

func TestDeleteModeSetting(t *testing.T) {
	h, store, _, path, admin, user := deleteSetup(t)
	trashed := fakeTrash(t, nil)
	const url = "/api/node/delete-mode"
	mode := func(rec any) string { return fmt.Sprint(rec) }

	wantStatus(t, send(h, "GET", url, "", ""), http.StatusUnauthorized)
	wantStatus(t, send(h, "PATCH", url, user, `{"mode":"permanent"}`), http.StatusForbidden)
	if got := decode[map[string]string](t, send(h, "GET", url, admin, ""), 200); got["mode"] != "recycle" {
		t.Errorf("default %v", mode(got))
	}
	wantStatus(t, send(h, "PATCH", url, admin, `{"mode":"shred"}`), http.StatusBadRequest)

	ids := songIDs(t, store)
	wantStatus(t, send(h, "DELETE", gameURL+"songs/"+ids["one.sng"], admin, ""), http.StatusOK)
	if len(*trashed) != 1 || filepath.Base((*trashed)[0]) != "one.sng" {
		t.Fatalf("recycle mode trashed %v", *trashed)
	}

	wantStatus(t, send(h, "PATCH", url, admin, `{"mode":"permanent"}`), http.StatusOK)
	if saved, err := config.Load(path); err != nil || saved.DeleteMode != "permanent" || saved.NodeName != "PC" {
		t.Errorf("file %+v, %v", saved, err)
	}
	wantStatus(t, send(h, "DELETE", gameURL+"songs/"+ids["two"], admin, ""), http.StatusOK)
	if len(*trashed) != 1 {
		t.Errorf("permanent mode used the bin: %v", *trashed)
	}
}

func TestDeleteKeepsWhatTheBinCannotTake(t *testing.T) {
	for code, err := range map[string]error{
		"recycle_unavailable": fmt.Errorf("%w: it is on a network share", recycle.ErrUnavailable),
		"recycle_failed":      recycle.ErrFailed,
	} {
		h, store, root, _, admin, _ := deleteSetup(t)
		fakeTrash(t, err)
		ids := songIDs(t, store)
		rec := send(h, "DELETE", gameURL+"songs/"+ids["two"], admin, "")
		if got := decode[map[string]string](t, rec, http.StatusConflict); got["code"] != code {
			t.Errorf("%s: %v", code, got)
		}
		if _, statErr := os.Stat(filepath.Join(root, "two", "song.ini")); statErr != nil || len(songIDs(t, store)) != 2 {
			t.Errorf("%s: the song did not stay: %v", code, statErr)
		}
	}
}
