// Package downloader processes the SQLite-backed download queue.
package downloader

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"runtime/debug"
	"sync"
	"time"

	"serverus/internal/db"
	"serverus/internal/providers"
	"serverus/internal/scanner"
)

// ErrAlreadyQueued means the song already has a pending or running download.
var ErrAlreadyQueued = errors.New("download already queued")

// Worker downloads queued songs one at a time.
type Worker struct {
	Logger       *slog.Logger // set before Run; New uses slog.Default()
	Writable     func() bool  // set before Run; false stops chart edits; nil: always writable
	store        *db.DB
	registry     *providers.Registry
	songsDirs    map[string]string // by game ID; read-only once Run starts
	pollInterval time.Duration
	notify       chan struct{}
	enqueueMu    sync.Mutex // makes the duplicate check and insert one step

	currentMu sync.Mutex // guards current
	current   *activeJob // nil while idle
}

// New returns a worker; start it with Run.
func New(store *db.DB, registry *providers.Registry, songsDirs map[string]string) *Worker {
	return &Worker{
		Logger:       slog.Default(),
		store:        store,
		registry:     registry,
		songsDirs:    songsDirs,
		pollInterval: 2 * time.Second,
		notify:       make(chan struct{}, 1),
	}
}

// Notify wakes the worker without blocking.
func (w *Worker) Notify() {
	select {
	case w.notify <- struct{}{}:
	default:
	}
}

// Enqueue adds a pending download for d's game, provider and song. The ID,
// status, progress and error of d are replaced.
func (w *Worker) Enqueue(ctx context.Context, d db.Download) (db.Download, error) {
	w.enqueueMu.Lock()
	defer w.enqueueMu.Unlock()

	// shortcut: scans the game's whole history, add an indexed query when it grows large.
	existing, err := w.store.ListDownloadsByGame(ctx, d.GameID, math.MaxInt32)
	if err != nil {
		return db.Download{}, err
	}
	for _, e := range existing {
		active := e.Status == db.StatusPending || e.Status == db.StatusDownloading
		if active && e.ProviderID == d.ProviderID && e.ProviderSongID == d.ProviderSongID {
			return db.Download{}, ErrAlreadyQueued
		}
	}

	d.ID, d.Status, d.Progress, d.ErrorMessage, d.Note = rand.Text(), db.StatusPending, 0, "", ""
	if err := w.store.CreateDownload(ctx, d); err != nil {
		return db.Download{}, err
	}
	w.Notify()
	created, _, err := w.store.GetDownload(ctx, d.ID) // for the database timestamps
	return created, err
}

// Run processes the queue until ctx is cancelled, then returns nil.
func (w *Worker) Run(ctx context.Context) error {
	stale, err := w.store.ResetStaleDownloads(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
	if stale > 0 {
		w.Logger.Info("requeued stale downloads", "count", stale)
	}
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for ctx.Err() == nil {
		job, ok, err := w.store.ClaimNextPendingDownload(ctx)
		if err != nil && ctx.Err() == nil {
			w.Logger.Error("claim download", "err", err)
		}
		if ok {
			w.processOne(ctx, job)
			continue
		}
		select {
		case <-ctx.Done():
		case <-w.notify:
		case <-ticker.C:
		}
	}
	return nil
}

func (w *Worker) processOne(ctx context.Context, job db.Download) {
	logger := w.Logger.With("download_id", job.ID, "game_id", job.GameID, "provider_id", job.ProviderID)
	ctx, done, ok := w.begin(ctx, job.ID)
	defer done()
	if !ok {
		return // cancelled since it was claimed
	}
	logger.Info("download started")
	// A provider panic must not kill the process. The job fails even during
	// shutdown, so that it is not requeued to panic again at the next startup.
	defer func() {
		if p := recover(); p != nil {
			logger.Error("download panicked", "panic", p, "stack", string(debug.Stack()))
			w.fail(context.WithoutCancel(ctx), logger, job.ID, fmt.Sprintf("panic: %v", p))
		}
	}()
	err := w.download(ctx, logger, job)
	if ctx.Err() != nil && !w.finishing() {
		logger.Info("download stopped") // cancelled or shutting down
	}
	if err == nil || ctx.Err() != nil {
		// On shutdown the row stays downloading and is requeued at startup;
		// a cancelled one is already marked.
		return
	}
	logger.Error("download failed", "err", err)
	w.fail(ctx, logger, job.ID, err.Error())
}

func (w *Worker) fail(ctx context.Context, logger *slog.Logger, id, message string) {
	if err := w.store.FailDownload(ctx, id, message); err != nil {
		logger.Error("record download failure", "err", err)
	}
}

func (w *Worker) download(ctx context.Context, logger *slog.Logger, job db.Download) error {
	provider, ok := w.registry.Get(job.GameID, job.ProviderID)
	if !ok {
		return fmt.Errorf("no provider %q for game %q", job.ProviderID, job.GameID)
	}
	destDir := w.songsDirs[job.GameID]
	if destDir == "" {
		return fmt.Errorf("no songs directory configured for game %q", job.GameID)
	}

	last := 0
	saved, err := provider.Download(ctx, job.ProviderSongID, destDir, func(done, total int64) {
		w.transferred(done, total)
		if total <= 0 || ctx.Err() != nil {
			return
		}
		percent := int(min(done*100/total, 100))
		if percent <= last || (percent-last < 5 && percent < 100) {
			return
		}
		last = percent
		if err := w.store.UpdateDownloadProgress(ctx, job.ID, percent); err != nil {
			logger.Error("update download progress", "err", err)
		}
	})
	if err != nil {
		return err
	}
	if !w.commit() {
		// Cancelled as the transfer ended: nothing of it may stay or be indexed.
		if err := removeDownloaded(destDir, saved); err != nil {
			logger.Error("remove cancelled download", "err", err)
		}
		return nil
	}

	// The file is in place: record it even if shutdown starts now, so that
	// the next startup does not download a second copy.
	ctx = context.WithoutCancel(ctx)
	if job.Title == "" {
		w.fillMetadata(ctx, logger, job, saved)
	}
	// Before indexing, so that peers only ever see the finished chart.
	if job.Downchart {
		if err := w.store.SetDownloadNote(ctx, job.ID, w.addDifficulties(logger, destDir, saved)); err != nil {
			logger.Error("record downchart note", "err", err)
		}
	}
	if _, err := scanner.ScanAndSync(ctx, w.store, job.GameID, destDir); err != nil {
		return fmt.Errorf("index downloaded song: %w", err)
	}
	if err := w.store.CompleteDownload(ctx, job.ID); err != nil {
		logger.Error("record download completion", "err", err)
		return nil
	}
	logger.Info("download completed")
	return nil
}
