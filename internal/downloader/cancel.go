package downloader

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"serverus/internal/db"
)

// ErrFinishing means the song is already in the library folder and being added
// to the catalog: too late to cancel.
var ErrFinishing = errors.New("download is already finishing")

// Cancel stops a queued or running download and reports whether it did. One
// that has already ended is left as it is.
func (w *Worker) Cancel(ctx context.Context, id string) (bool, error) {
	w.currentMu.Lock()
	defer w.currentMu.Unlock()
	running := w.current != nil && w.current.id == id
	if running && w.current.finishing {
		return false, ErrFinishing
	}
	cancelled, err := w.store.CancelDownload(ctx, id)
	if cancelled && running {
		w.current.cancelled = true
		w.current.stop()
	}
	return cancelled, err
}

// begin registers the claimed job as cancellable. It reports false if the job was
// cancelled before that. Call done when the job ends.
func (w *Worker) begin(ctx context.Context, id string) (context.Context, func(), bool) {
	w.currentMu.Lock()
	defer w.currentMu.Unlock()
	ctx, cancel := context.WithCancel(ctx)
	w.current = &activeJob{id: id, stop: cancel}
	done := func() {
		w.currentMu.Lock()
		defer w.currentMu.Unlock()
		w.current = nil
		cancel()
	}
	job, found, err := w.store.GetDownload(ctx, id)
	// An unreadable row runs anyway: the download reports its own errors.
	return ctx, done, err != nil || (found && job.Status != db.StatusFailed)
}

// commit ends the time in which the running job can be cancelled. It reports
// false if it already was. A shutdown is not a cancellation.
func (w *Worker) commit() bool {
	w.currentMu.Lock()
	defer w.currentMu.Unlock()
	if w.current.cancelled {
		return false
	}
	w.current.finishing = true
	return true
}

// finishing reports whether the running job is past cancelling.
func (w *Worker) finishing() bool {
	w.currentMu.Lock()
	defer w.currentMu.Unlock()
	return w.current != nil && w.current.finishing
}

// removeDownloaded deletes what a cancelled job saved, and nothing outside root.
func removeDownloaded(root, path string) error {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return fmt.Errorf("refusing to remove %q, which is not inside %q", path, root)
	}
	return os.RemoveAll(path)
}
