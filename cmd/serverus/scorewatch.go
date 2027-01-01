package main

import (
	"cmp"
	"context"
	"time"

	"serverus/internal/config"
	"serverus/internal/scores"
	"serverus/internal/scorewatch"
)

const scoreInterval = 7 * time.Second

// startScoreWatch notes what is played in Clone Hero on this machine until ctx
// is canceled or the returned function is called. That function returns once the
// watcher has exited. It does nothing without a Clone Hero library.
func startScoreWatch(ctx context.Context, tracker *scorewatch.Tracker, cfg *config.Config) (stop func()) {
	if cfg.Server.SongsDirs[localPlayGame] == "" {
		return func() {}
	}
	watchCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		tracker.Watch(watchCtx, scoreInterval, func() string {
			return cmp.Or(cfg.Live().ScoreDataPath, scores.DefaultPath())
		})
	}()
	return func() {
		cancel()
		<-done
	}
}
