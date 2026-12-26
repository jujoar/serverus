package main

import (
	"context"
	"log/slog"
	"maps"
	"slices"

	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/scanner"
)

// startWorker runs w until ctx is canceled or the returned function is called.
// That function returns once the worker has exited.
func startWorker(ctx context.Context, w *downloader.Worker) (stop func()) {
	workerCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := w.Run(workerCtx); err != nil {
			slog.Error("download worker stopped", "err", err)
		}
	}()
	return func() {
		cancel()
		<-done
	}
}

// startScan runs the initial library scan until it ends or the returned function
// is called, which returns once the scan has exited.
func startScan(ctx context.Context, store *db.DB, dirs map[string]string) (stop func()) {
	scanCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		syncLibraries(scanCtx, store, dirs)
	}()
	return func() {
		cancel()
		<-done
	}
}

// syncLibraries scans every game directory. A failure is logged and leaves that
// game's previously stored songs untouched.
func syncLibraries(ctx context.Context, store *db.DB, dirs map[string]string) {
	for _, gameID := range slices.Sorted(maps.Keys(dirs)) {
		slog.Info("scanning library", "game_id", gameID, "dir", dirs[gameID])
		n, err := scanner.ScanAndSync(ctx, store, gameID, dirs[gameID])
		if ctx.Err() != nil {
			return // shutting down
		}
		if err != nil {
			slog.Error("scan failed", "game_id", gameID, "err", err)
			continue
		}
		slog.Info("library synced", "game_id", gameID, "songs", n)
	}
}
