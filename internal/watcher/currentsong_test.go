package watcher

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	for in, want := range map[string]Song{
		"":                             {},
		" \r\n\r\n":                    {},
		"\ufeffTitle\r\n":              {Title: "Title"},
		"Title\nArtist\nCharter\nmore": {"Title", "Artist", "Charter"},
	} {
		if got := parse(in); got != want {
			t.Errorf("parse(%q) = %+v, want %+v", in, got, want)
		}
	}
}

// TestPoll drives the polls by hand, so no timing is involved.
func TestPoll(t *testing.T) {
	path := filepath.Join(t.TempDir(), "currentsong.txt")
	var seen []string
	watch := tracker{path: path, onSong: func(_ context.Context, s Song) { seen = append(seen, s.Title) }}
	poll := func(content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		watch.poll(context.Background())
	}

	watch.poll(context.Background()) // missing file
	poll("One\nBand")
	poll("One\nBand") // same playthrough
	poll("")
	poll("One\nBand")
	poll("Two")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	watch.poll(context.Background())
	poll("Two")

	if want := []string{"One", "One", "Two", "Two"}; !slices.Equal(seen, want) {
		t.Errorf("plays %q, want %q", seen, want)
	}
}

// TestCurrentSong covers the loop: it reports a song and stops when canceled.
func TestCurrentSong(t *testing.T) {
	path := filepath.Join(t.TempDir(), "currentsong.txt")
	if err := os.WriteFile(path, []byte("One"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var seen []Song
	// Returning at all proves that canceling stops the loop.
	CurrentSong(ctx, path, time.Millisecond, func(_ context.Context, s Song) {
		seen = append(seen, s)
		cancel()
	})
	if len(seen) != 1 || seen[0].Title != "One" {
		t.Errorf("plays %+v", seen)
	}
}
