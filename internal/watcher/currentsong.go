// Package watcher follows the files a game writes while it runs.
package watcher

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"strings"
	"time"
)

// DefaultInterval is how often the current song file is read.
const DefaultInterval = 2 * time.Second

// Song is the content of currentsong.txt.
type Song struct {
	Title, Artist, Charter string
}

// parse reads the title, artist and charter from the non-blank lines; the zero
// Song means that nothing is playing.
func parse(content string) Song {
	var lines [3]string
	n := 0
	for _, line := range strings.Split(strings.TrimPrefix(content, "\ufeff"), "\n") {
		if line = strings.TrimSpace(line); line != "" && n < len(lines) {
			lines[n] = line
			n++
		}
	}
	return Song{Title: lines[0], Artist: lines[1], Charter: lines[2]}
}

// CurrentSong polls path until ctx is cancelled, calling onSong each time a
// different song appears. An empty or missing file ends the current song, so the
// same song counts again afterwards. interval <= 0 means DefaultInterval.
func CurrentSong(ctx context.Context, path string, interval time.Duration, onSong func(context.Context, Song)) {
	if interval <= 0 {
		interval = DefaultInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var last Song
	lastErr := ""
	for ctx.Err() == nil {
		raw, err := os.ReadFile(path)
		switch {
		case err == nil || errors.Is(err, fs.ErrNotExist):
			lastErr = ""
			song := parse(string(raw))
			if song != last && song != (Song{}) {
				onSong(ctx, song)
			}
			last = song
		case err.Error() != lastErr: // log once; the current song is kept
			lastErr = err.Error()
			slog.Warn("read current song file", "err", err)
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
}
