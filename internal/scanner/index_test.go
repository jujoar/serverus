package scanner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/db"
)

const testGame = "clone-hero"

func memory(t *testing.T) *db.DB {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

// syncDir scans root and returns the stored songs keyed by FilePath.
func syncDir(t *testing.T, store *db.DB, root string) map[string]db.Song {
	t.Helper()
	if _, err := ScanAndSync(context.Background(), store, testGame, root); err != nil {
		t.Fatal(err)
	}
	return stored(t, store)
}

func stored(t *testing.T, store *db.DB) map[string]db.Song {
	t.Helper()
	songs, err := store.ListSongsByGame(context.Background(), testGame)
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]db.Song{}
	for _, s := range songs {
		byPath[s.FilePath] = s
	}
	return byPath
}

func setTime(t *testing.T, root, rel string, at time.Time) {
	t.Helper()
	if err := os.Chtimes(filepath.Join(root, filepath.FromSlash(rel)), at, at); err != nil {
		t.Fatal(err)
	}
}

func TestWarmRescanSkipsUnchanged(t *testing.T) {
	store, root := memory(t), t.TempDir()
	at := time.Now().Add(-time.Hour).Truncate(time.Second)
	pin := func() {
		for _, rel := range []string{"one.sng", "two/notes.chart", "two/song.ini", "two"} {
			setTime(t, root, rel, at)
		}
	}
	write(t, root, "one.sng", "aaaa")
	write(t, root, "two/song.ini", "name=Two")
	write(t, root, "two/notes.chart", "1111")
	pin()
	first := syncDir(t, store, root)

	// Same size and mtime: the bytes must not be read again.
	write(t, root, "one.sng", "bbbb")
	write(t, root, "two/notes.chart", "2222")
	pin()
	warm := syncDir(t, store, root)
	for path, s := range first {
		if s.FileHash == "" || warm[path].FileHash != s.FileHash || !warm[path].ModifiedAt.Equal(s.ModifiedAt) {
			t.Errorf("%s: rehashed an unchanged fingerprint: %+v / %+v", path, s, warm[path])
		}
	}

	// A new mtime with the same content rehashes without counting as a change.
	later := at.Add(time.Minute)
	write(t, root, "one.sng", "aaaa")
	setTime(t, root, "one.sng", later)
	same := syncDir(t, store, root)["one.sng"]
	if same.FileHash != first["one.sng"].FileHash || !same.ModifiedAt.Equal(first["one.sng"].ModifiedAt) {
		t.Errorf("touched file: %+v / %+v", first["one.sng"], same)
	}

	write(t, root, "one.sng", "cccc") // mtime changes
	write(t, root, "two/notes.chart", "22222")
	setTime(t, root, "two/notes.chart", at) // size changes
	changed := syncDir(t, store, root)
	for path, s := range first {
		if got := changed[path]; got.FileHash == "" || got.FileHash == s.FileHash || !got.ModifiedAt.After(s.ModifiedAt) {
			t.Errorf("%s: change not rehashed: %+v / %+v", path, s, got)
		}
	}
}

func TestTempFilesIgnored(t *testing.T) {
	store, root := memory(t), t.TempDir()
	write(t, root, "song/song.ini", "name=Song")
	first := syncDir(t, store, root)["song"]

	write(t, root, ".serverus-1.sng", "tmp")
	write(t, root, ".serverus-backup-1/old/song.ini", "name=Old")
	write(t, root, "song/.serverus-notes.chart", "staged")
	write(t, root, "song/.serverus-stage/notes.mid", "staged")
	got := syncDir(t, store, root)
	if len(got) != 1 || got["song"].FileHash != first.FileHash || got["song"].FileSize != first.FileSize {
		t.Errorf("temporary files were indexed: %+v", got)
	}
}

func TestTwoPhaseScan(t *testing.T) {
	store, root := memory(t), manySongs(t, hashBatch+4)
	var between map[string]db.Song
	var status Status
	afterMetadata = func() {
		defer Lock()() // the lock is free between the phases
		between, status = stored(t, store), Progress(testGame)
	}
	t.Cleanup(func() { afterMetadata = func() {} })

	done := syncDir(t, store, root)
	if len(between) != hashBatch+4 || len(done) != len(between) {
		t.Fatalf("listed %d after metadata, %d at the end", len(between), len(done))
	}
	for path, s := range between {
		if s.Title == "" || s.FileHash != "" || done[path].FileHash == "" {
			t.Errorf("%s: before %+v after %+v", path, s, done[path])
		}
	}
	want := Indexing{Active: true, Phase: PhaseHashing, Total: hashBatch + 4}
	if status.Indexing != want {
		t.Errorf("between phases: %+v, want %+v", status.Indexing, want)
	}
}

func TestRenameKeepsNoHashTombstone(t *testing.T) {
	store, root := memory(t), t.TempDir()
	store.SetPublisher("node")
	write(t, root, "old.sng", "data")
	syncDir(t, store, root)
	if err := os.Rename(filepath.Join(root, "old.sng"), filepath.Join(root, "new.sng")); err != nil {
		t.Fatal(err)
	}
	syncDir(t, store, root)
	tombs, err := store.ListTombstones(context.Background(), time.Time{})
	if err != nil || len(tombs) != 1 || tombs[0].EntityType != db.EntitySong {
		t.Errorf("tombstones %+v, %v; want only the old path", tombs, err)
	}
}
