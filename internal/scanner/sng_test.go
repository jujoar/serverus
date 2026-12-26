package scanner

import (
	"context"
	"encoding/binary"
	"testing"

	"serverus/internal/db"
)

func sngFile(pairs ...string) string {
	b := append([]byte("SNGPKG"), make([]byte, 4+16+8)...)
	b = binary.LittleEndian.AppendUint64(b, uint64(len(pairs)/2))
	for _, s := range pairs {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(s)))
		b = append(b, s...)
	}
	return string(b)
}

func TestScanDirSngMetadata(t *testing.T) {
	root := t.TempDir()
	write(t, root, "full.sng", sngFile("name", " Song ", "artist", "Band", "charter", "<color=#f00>Ana</color>"))
	write(t, root, "partial.sng", sngFile("name", "Only Name", "artist", "<b> </b>"))
	write(t, root, "corrupt.sng", sngFile("name", "Lost")[:40])

	got := scan(t, root)
	for path, want := range map[string][3]string{
		"full.sng":    {"Song", "Band", "Ana"},
		"partial.sng": {"Only Name", "Unknown", ""},
		"corrupt.sng": {"corrupt", "Unknown", ""},
	} {
		s := got[path]
		if have := [3]string{s.Title, s.Artist, s.Charter}; have != want {
			t.Errorf("%s: got %q, want %q", path, have, want)
		}
	}
}

func TestScanAndSyncSngMatchesMetadata(t *testing.T) {
	ctx := context.Background()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	root := t.TempDir()
	content := sngFile("name", "Song", "artist", "Band", "charter", "Ana")
	write(t, root, "file.sng", content)
	if _, err := ScanAndSync(ctx, store, "clone-hero", root); err != nil {
		t.Fatal(err)
	}
	indexed, found, err := store.FindSongByMetadata(ctx, "clone-hero", "Song", "Band", "Ana")
	if err != nil || !found {
		t.Fatalf("scanned .sng not found: %v", err)
	}

	// Simulate a row indexed before headers were read: same hash, filename metadata.
	stale := indexed
	stale.Title, stale.Artist, stale.Charter = "file", "Unknown", ""
	if err := store.UpsertSong(ctx, stale); err != nil {
		t.Fatal(err)
	}
	if _, err := ScanAndSync(ctx, store, "clone-hero", root); err != nil {
		t.Fatal(err)
	}
	fixed, found, err := store.FindSongByMetadata(ctx, "clone-hero", "Song", "Band", "Ana")
	if err != nil || !found || fixed.ID != indexed.ID {
		t.Fatalf("stale row not updated in place: found=%v id=%d err=%v", found, fixed.ID, err)
	}
}
