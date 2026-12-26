package watcher

import (
	"context"
	"os"
	"path/filepath"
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

func TestCurrentSong(t *testing.T) {
	path := filepath.Join(t.TempDir(), "currentsong.txt")
	ctx, cancel := context.WithCancel(context.Background())
	seen := make(chan Song, 10)
	done := make(chan struct{})
	go func() {
		defer close(done)
		CurrentSong(ctx, path, time.Millisecond, func(_ context.Context, s Song) { seen <- s })
	}()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("watcher did not stop")
		}
	}()

	// set replaces the file atomically, then lets several polls pass.
	set := func(content string) {
		t.Helper()
		if err := os.WriteFile(path+".tmp", []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		var err error
		for range 100 { // Windows refuses the rename while the file is being read
			if err = os.Rename(path+".tmp", path); err == nil {
				break
			}
			time.Sleep(time.Millisecond)
		}
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	want := func(title string) {
		t.Helper()
		select {
		case got := <-seen:
			if got.Title != title {
				t.Errorf("got %q, want %q", got.Title, title)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("no play of %q", title)
		}
	}

	time.Sleep(20 * time.Millisecond) // missing file
	set("One\nBand")
	want("One")
	set("One\nBand") // same playthrough
	set("")
	set("One\nBand")
	want("One")
	set("Two")
	want("Two")
	if len(seen) != 0 {
		t.Errorf("%d extra plays, first %+v", len(seen), <-seen)
	}
}
