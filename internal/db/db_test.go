package db

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestMemoryMigrations(t *testing.T) {
	store, err := Memory()
	if err != nil {
		t.Fatalf("Memory() failed: %v", err)
	}
	defer store.Close()

	for _, table := range []string{"schema_migrations", "songs", "downloads"} {
		var name string
		err := store.db.QueryRow(
			`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table,
		).Scan(&name)
		if err != nil {
			t.Fatalf("expected table %q to exist: %v", table, err)
		}
	}

	var version string
	if err := store.db.QueryRow(`SELECT version FROM schema_migrations WHERE version = '001_init.sql'`).Scan(&version); err != nil {
		t.Fatalf("expected 001_init.sql to be recorded in schema_migrations: %v", err)
	}
}

func TestOpenWALAndIdempotentMigrations(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "serverus.db")

	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}

	var journalMode string
	if err := store.db.QueryRow(`PRAGMA journal_mode;`).Scan(&journalMode); err != nil {
		store.Close()
		t.Fatalf("query journal_mode failed: %v", err)
	}
	if strings.ToLower(journalMode) != "wal" {
		store.Close()
		t.Fatalf("expected journal_mode=wal, got %q", journalMode)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}

	// Re-opening must skip already applied migrations without error.
	reopened, err := Open(dbPath)
	if err != nil {
		t.Fatalf("re-opening DB failed: %v", err)
	}
	defer reopened.Close()

	var count int
	if err := reopened.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatalf("count schema_migrations failed: %v", err)
	}
	if count != 13 {
		t.Fatalf("expected 13 applied migrations, got %d", count)
	}
}

func TestSongUpsertListAndPrune(t *testing.T) {
	store, err := Memory()
	if err != nil {
		t.Fatalf("Memory() failed: %v", err)
	}
	defer store.Close()

	ctx := context.Background()

	folderSong := Song{
		GameID:   "clone-hero",
		Title:    "Venice Queen",
		Artist:   "Red Hot Chili Peppers",
		Album:    "By the Way",
		FileType: "folder",
		FilePath: "RHCP/Venice Queen",
		FileHash: "hash-v1",
		FileSize: 1024,
	}
	sngSong := Song{
		GameID:   "clone-hero",
		Title:    "With You",
		Artist:   "Linkin Park",
		FileType: "sng",
		FilePath: "Linkin Park - With You.sng",
		FileHash: "hash-sng",
		FileSize: 2048,
	}
	otherGameSong := Song{
		GameID:   "beat-saber",
		Title:    "Other Track",
		Artist:   "Other Artist",
		FileType: "folder",
		FilePath: "other-track",
		FileHash: "hash-other",
		FileSize: 512,
	}

	for _, s := range []Song{folderSong, sngSong, otherGameSong} {
		if err := store.UpsertSong(ctx, s); err != nil {
			t.Fatalf("UpsertSong(%q) failed: %v", s.FilePath, err)
		}
	}

	// Update existing folder song on same (game_id, file_path).
	folderSong.Title = "Venice Queen (Updated)"
	folderSong.FileHash = "hash-v2"
	folderSong.FileSize = 4096
	if err := store.UpsertSong(ctx, folderSong); err != nil {
		t.Fatalf("UpsertSong update failed: %v", err)
	}

	songs, err := store.ListSongsByGame(ctx, "clone-hero")
	if err != nil {
		t.Fatalf("ListSongsByGame failed: %v", err)
	}
	if len(songs) != 2 {
		t.Fatalf("expected 2 clone-hero songs, got %d", len(songs))
	}

	var updated Song
	for _, s := range songs {
		if s.FilePath == "RHCP/Venice Queen" {
			updated = s
		}
	}
	if updated.Title != "Venice Queen (Updated)" || updated.FileHash != "hash-v2" || updated.FileSize != 4096 {
		t.Fatalf("unexpected updated song: %+v", updated)
	}

	// Keep ONLY the folder path (no .sng extension) and prune the .sng file.
	deleted, err := store.PruneSongs(ctx, "clone-hero", []string{"RHCP/Venice Queen"})
	if err != nil {
		t.Fatalf("PruneSongs failed: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("expected 1 deleted song, got %d", deleted)
	}

	remaining, err := store.ListSongsByGame(ctx, "clone-hero")
	if err != nil {
		t.Fatalf("ListSongsByGame after prune failed: %v", err)
	}
	if len(remaining) != 1 || remaining[0].FilePath != "RHCP/Venice Queen" {
		t.Fatalf("expected only folder song to remain, got %+v", remaining)
	}

	// Other games must remain untouched.
	otherSongs, err := store.ListSongsByGame(ctx, "beat-saber")
	if err != nil {
		t.Fatalf("ListSongsByGame(beat-saber) failed: %v", err)
	}
	if len(otherSongs) != 1 {
		t.Fatalf("expected beat-saber song untouched, got %d", len(otherSongs))
	}
}
