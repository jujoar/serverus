package scanner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/db"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func scanned(t *testing.T, store *db.DB, root string) db.Song {
	t.Helper()
	ctx := context.Background()
	if _, err := ScanAndSync(ctx, store, "clone-hero", root); err != nil {
		t.Fatal(err)
	}
	songs, err := store.ListSongsByGame(ctx, "clone-hero")
	if err != nil || len(songs) != 1 {
		t.Fatalf("songs %+v %v", songs, err)
	}
	return songs[0]
}

func newSong(t *testing.T) (*db.DB, string, string) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	root := t.TempDir()
	dir := filepath.Join(root, "Song")
	writeFile(t, filepath.Join(dir, "song.ini"), "[song]\nname = Song\n")
	writeFile(t, filepath.Join(dir, "notes.chart"), "notes")
	return store, root, dir
}

func TestSongVideoIsNotPartOfTheChart(t *testing.T) {
	store, root, dir := newSong(t)
	before := scanned(t, store, root)

	for _, name := range []string{"video.mp4", "Video.WEBM", "video.ogv", "video.avi"} {
		writeFile(t, filepath.Join(dir, name), "a video")
		got := scanned(t, store, root)
		if got.FileHash != before.FileHash || got.FileSize != before.FileSize || !got.ModifiedAt.Equal(before.ModifiedAt) {
			t.Errorf("%s changed the chart: %+v, was %+v", name, got, before)
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
		if got := scanned(t, store, root); got.FileHash != before.FileHash || !got.ModifiedAt.Equal(before.ModifiedAt) {
			t.Errorf("removing %s changed the chart", name)
		}
	}
	// Only the video the game plays: other files still count.
	for _, name := range []string{"videos.mp4", "video.mov", filepath.Join("extra", "video.mp4")} {
		writeFile(t, filepath.Join(dir, name), "not the song video")
		if got := scanned(t, store, root); got.FileHash == before.FileHash {
			t.Errorf("%s is part of the song", name)
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
}

// asStored16 leaves the song as v1.6 had catalogued it: hashed with its video.
func asStored16(t *testing.T, store *db.DB, root, dir string, modified time.Time) {
	t.Helper()
	song := scanned(t, store, root)
	full, err := FullHash(os.DirFS(root), "Song")
	if err != nil {
		t.Fatal(err)
	}
	video, err := os.Stat(filepath.Join(dir, "video.mp4"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.DeleteSong(context.Background(), "clone-hero", song.ID); err != nil {
		t.Fatal(err)
	}
	song.FileHash, song.ModifiedAt = full, modified
	song.FileSize += video.Size()
	song.ModTime = max(song.ModTime, video.ModTime().UnixNano())
	if err := store.UpsertSong(context.Background(), song); err != nil {
		t.Fatal(err)
	}
}

func TestUpgradeKeepsModifiedAt(t *testing.T) {
	old := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	t.Run("unchanged", func(t *testing.T) {
		store, root, dir := newSong(t)
		writeFile(t, filepath.Join(dir, "video.mp4"), "a video")
		asStored16(t, store, root, dir, old)

		got := scanned(t, store, root)
		core, err := ScanOne("clone-hero", os.DirFS(root), "Song", true)
		if err != nil {
			t.Fatal(err)
		}
		if got.FileHash != core.FileHash || !got.ModifiedAt.Equal(old) {
			t.Errorf("hash %s modified %s, want %s and %s", got.FileHash, got.ModifiedAt, core.FileHash, old)
		}
	})
	t.Run("changed too", func(t *testing.T) {
		store, root, dir := newSong(t)
		writeFile(t, filepath.Join(dir, "video.mp4"), "a video")
		asStored16(t, store, root, dir, old)
		writeFile(t, filepath.Join(dir, "notes.chart"), "other notes")

		if got := scanned(t, store, root); !got.ModifiedAt.After(old) {
			t.Error("a real change was not dated")
		}
	})
}
