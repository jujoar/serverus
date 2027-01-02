package downloader

import (
	"context"
	"log/slog"

	"serverus/internal/db"
)

// Run is what a Handler tells the worker about its job.
type Run struct {
	Progress func(done, total int64) // total is 0 if unknown
	// Commit ends the time in which the job can be cancelled, before it changes
	// anything for good. It is false if the job already was: then change nothing.
	Commit func() bool
}

// Handler runs the jobs of a provider that are not chart downloads. The text of
// its error is stored with the job.
type Handler func(ctx context.Context, job db.Download, run Run) error

// Handle registers the handler of a provider ID.
func (w *Worker) Handle(providerID string, h Handler) {
	w.handlersMu.Lock()
	defer w.handlersMu.Unlock()
	if w.handlers == nil {
		w.handlers = map[string]Handler{}
	}
	w.handlers[providerID] = h
}

func (w *Worker) handler(providerID string) Handler {
	w.handlersMu.RLock()
	defer w.handlersMu.RUnlock()
	return w.handlers[providerID]
}

func (w *Worker) runHandler(ctx context.Context, logger *slog.Logger, job db.Download, handle Handler) error {
	err := handle(ctx, job, Run{Progress: w.report(ctx, logger, job.ID), Commit: w.commit})
	if err != nil || !w.commit() {
		return err
	}
	if err := w.store.CompleteDownload(context.WithoutCancel(ctx), job.ID); err != nil {
		logger.Error("record download completion", "err", err)
		return nil
	}
	logger.Info("download completed")
	return nil
}

// report records the progress of the running job, its stored percentage in steps.
func (w *Worker) report(ctx context.Context, logger *slog.Logger, id string) func(done, total int64) {
	last := 0
	return func(done, total int64) {
		w.transferred(done, total)
		if total <= 0 || ctx.Err() != nil {
			return
		}
		percent := int(min(done*100/total, 100))
		if percent <= last || (percent-last < 5 && percent < 100) {
			return
		}
		last = percent
		if err := w.store.UpdateDownloadProgress(ctx, id, percent); err != nil {
			logger.Error("update download progress", "err", err)
		}
	}
}
