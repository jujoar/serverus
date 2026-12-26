package main

import (
	"context"
	"log/slog"
	"os"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/watcher"
)

// currentsong.txt is a Clone Hero feature.
const localPlayGame = "clone-hero"

// startLocalPlay records the songs played on this machine until ctx is canceled
// or the returned function is called. That function returns once the watcher has
// exited. It does nothing if cfg names no current song file.
func startLocalPlay(ctx context.Context, store *db.DB, cfg *config.LocalPlayConfig) (stop func()) {
	if cfg == nil || cfg.CurrentSongFile == "" {
		return func() {}
	}
	device := cfg.DeviceName
	if device == "" {
		var err error
		if device, err = os.Hostname(); err != nil || device == "" {
			device = "server"
		}
	}
	watchCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		watcher.CurrentSong(watchCtx, cfg.CurrentSongFile, 0, func(ctx context.Context, s watcher.Song) {
			recordLocalPlay(ctx, store, device, s)
		})
	}()
	slog.Info("watching current song", "file", cfg.CurrentSongFile, "device_name", device)
	return func() {
		cancel()
		<-done
	}
}

func recordLocalPlay(ctx context.Context, store *db.DB, device string, s watcher.Song) {
	play := db.Play{GameID: localPlayGame, Title: s.Title, Artist: s.Artist, Charter: s.Charter, DeviceName: device}
	song, found, err := store.FindSongByMetadata(ctx, localPlayGame, s.Title, s.Artist, s.Charter)
	if err != nil {
		slog.Error("match played song", "err", err)
	} else if found {
		play.SongID = song.ID
	}
	if err := store.RecordPlay(ctx, play); err != nil {
		slog.Error("record play", "err", err)
		return
	}
	slog.Debug("play recorded", "title", s.Title, "song_id", play.SongID)
}
