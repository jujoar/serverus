package scanner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"serverus/internal/db"
)

func manySongs(t *testing.T, n int) string {
	t.Helper()
	root := t.TempDir()
	for i := range n {
		name := filepath.Join(root, fmt.Sprintf("song-%03d.sng", i))
		if i%2 == 0 {
			dir := filepath.Join(root, fmt.Sprintf("folder-%03d", i))
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			name = filepath.Join(dir, "song.ini")
		}
		if err := os.WriteFile(name, fmt.Appendf(nil, "name=Song %d", i), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestParallelScanIsDeterministic(t *testing.T) {
	root := manySongs(t, 60)
	first, err := ScanDir("clone-hero", root)
	if err != nil || len(first) != 60 {
		t.Fatalf("got %d songs, %v", len(first), err)
	}
	second, err := ScanDir("clone-hero", root)
	if err != nil {
		t.Fatal(err)
	}
	for i := range first {
		if first[i] != second[i] || first[i].FileHash == "" || first[i].GameID != "clone-hero" {
			t.Fatalf("song %d differs or incomplete: %+v / %+v", i, first[i], second[i])
		}
		if i > 0 && first[i-1].FilePath >= first[i].FilePath {
			t.Fatalf("not in walk order: %q before %q", first[i-1].FilePath, first[i].FilePath)
		}
	}
}

func TestProgress(t *testing.T) {
	const game = "progress-game"
	if got := Progress(game); got != (Status{GameID: game, Phase: PhaseIdle}) {
		t.Fatalf("before any scan: %+v", got)
	}
	startProgress(game)
	setTotal(game, 4)
	songDone(game)
	want := Status{GameID: game, Running: true, Phase: PhaseScanning, Processed: 1, Total: 4, Percent: 25}
	if got := Progress(game); got != want {
		t.Fatalf("mid scan: %+v", got)
	}

	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := ScanAndSync(context.Background(), store, game, manySongs(t, 10)); err != nil {
		t.Fatal(err)
	}
	want = Status{GameID: game, Phase: PhaseIdle, Processed: 10, Total: 10, Percent: 100}
	if got := Progress(game); got != want {
		t.Fatalf("after scan: %+v", got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ScanAndSync(ctx, store, game, manySongs(t, 3)); err == nil {
		t.Fatal("canceled scan succeeded")
	}
	if got := Progress(game); got.Running || got.Percent != 0 {
		t.Fatalf("after canceled scan: %+v", got)
	}
	if songs, _ := store.ListSongsByGame(context.Background(), game); len(songs) != 10 {
		t.Fatalf("canceled scan changed the library: %d songs", len(songs))
	}
}
