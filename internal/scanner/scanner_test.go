package scanner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"serverus/internal/db"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// scan returns the songs under root keyed by FilePath.
func scan(t *testing.T, root string) map[string]db.Song {
	t.Helper()
	songs, err := ScanDir("clone-hero", root)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	byPath := map[string]db.Song{}
	for _, s := range songs {
		if s.GameID != "clone-hero" {
			t.Errorf("GameID = %q", s.GameID)
		}
		byPath[s.FilePath] = s
	}
	return byPath
}

func TestScanDirFolders(t *testing.T) {
	root := t.TempDir()
	// Files sorting before the song folders must not abort the walk.
	write(t, root, "a.zip", "zip")
	write(t, root, "b.backup", "junk")
	write(t, root, "c.txt", "junk")
	write(t, root, "pack/full/SONG.INI", "\ufeff[song]\r\n; name = comment\r\nname = Full\r\nartist=Band\r\n"+
		"album=LP\r\ngenre=Rock\r\nyear=1999\r\ncharter=Ana\r\nfrets=Bob\r\n")
	write(t, root, "pack/full/nested/song.ini", "name=Ignored")
	write(t, root, "pack/full/nested/extra.sng", "ignored")
	write(t, root, "frets/song.ini", "[song]\nfrets=Bob")

	got := scan(t, root)
	if len(got) != 2 {
		t.Fatalf("got %d songs, want 2: %v", len(got), got)
	}

	full := got["pack/full"]
	want := db.Song{Title: "Full", Artist: "Band", Album: "LP", Genre: "Rock", Year: "1999", Charter: "Ana", FileType: "folder"}
	want.GameID, want.FilePath, want.FileHash, want.FileSize = full.GameID, "pack/full", full.FileHash, full.FileSize
	want.ModTime = full.ModTime
	if full != want {
		t.Errorf("got %+v, want %+v", full, want)
	}

	fallback := got["frets"]
	if fallback.Title != "frets" || fallback.Artist != "Unknown" || fallback.Charter != "Bob" {
		t.Errorf("fallbacks: got %+v", fallback)
	}
}

func TestScanDirFolderHash(t *testing.T) {
	root := t.TempDir()
	write(t, root, "s/song.ini", "name=S")
	write(t, root, "s/a/notes.chart", "123")
	write(t, root, "s/a.ogg", "45")

	first := scan(t, root)["s"]
	// "a.ogg" sorts before "a/notes.chart".
	sum := sha256.Sum256([]byte("a.ogg\x0045a/notes.chart\x00123song.ini\x00name=S"))
	if first.FileHash != hex.EncodeToString(sum[:]) {
		t.Errorf("FileHash = %q, want %x", first.FileHash, sum)
	}
	if first.FileSize != 11 {
		t.Errorf("FileSize = %d, want 11", first.FileSize)
	}
	if again := scan(t, root)["s"]; again.FileHash != first.FileHash {
		t.Error("hash changed between identical scans")
	}

	write(t, root, "s/a/notes.chart", "124")
	if edited := scan(t, root)["s"]; edited.FileHash == first.FileHash {
		t.Error("hash unchanged after file edit")
	}
}

func TestScanDirSng(t *testing.T) {
	root := t.TempDir()
	content := "SNGPKG\x00\xff opaque"
	write(t, root, "sub/My Song.SNG", content)

	got := scan(t, root)["sub/My Song.SNG"]
	sum := sha256.Sum256([]byte(content))
	if got.Title != "My Song" || got.Artist != "Unknown" || got.FileType != "sng" {
		t.Errorf("metadata: got %+v", got)
	}
	if got.FileHash != hex.EncodeToString(sum[:]) || got.FileSize != int64(len(content)) {
		t.Errorf("hash/size: got %q/%d", got.FileHash, got.FileSize)
	}
}

func TestScanAndSync(t *testing.T) {
	ctx := context.Background()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	root := t.TempDir()
	write(t, root, "keep/song.ini", "name=Keep")
	write(t, root, "gone.sng", "data")

	check := func(want int) {
		t.Helper()
		n, err := ScanAndSync(ctx, store, "clone-hero", root)
		if err != nil {
			t.Fatalf("ScanAndSync: %v", err)
		}
		songs, err := store.ListSongsByGame(ctx, "clone-hero")
		if err != nil {
			t.Fatal(err)
		}
		if n != want || len(songs) != want {
			t.Fatalf("synced %d, stored %d, want %d", n, len(songs), want)
		}
	}

	check(2)
	if err := os.Remove(filepath.Join(root, "gone.sng")); err != nil {
		t.Fatal(err)
	}
	check(1)

	// A missing root must error out without pruning the library.
	if _, err := ScanAndSync(ctx, store, "clone-hero", filepath.Join(root, "nope")); err == nil {
		t.Fatal("expected error for missing root")
	}
	if songs, err := store.ListSongsByGame(ctx, "clone-hero"); err != nil || len(songs) != 1 {
		t.Fatalf("after failed scan: %d songs, err %v", len(songs), err)
	}
}
