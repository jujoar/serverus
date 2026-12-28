package downloader

import "context"

// Cancel stops a queued or running download; a finished one is left as it is.
func (w *Worker) Cancel(ctx context.Context, id string) error {
	w.currentMu.Lock()
	defer w.currentMu.Unlock()
	cancelled, err := w.store.CancelDownload(ctx, id)
	if cancelled && w.currentID == id {
		w.stop()
	}
	return err
}

// begin registers the claimed job as cancellable. It reports false if the job was
// cancelled before that. Call done when the job ends.
func (w *Worker) begin(ctx context.Context, id string) (context.Context, func(), bool) {
	w.currentMu.Lock()
	defer w.currentMu.Unlock()
	ctx, cancel := context.WithCancel(ctx)
	w.currentID, w.stop = id, cancel
	done := func() {
		w.currentMu.Lock()
		defer w.currentMu.Unlock()
		w.currentID, w.stop = "", nil
		cancel()
	}
	job, found, err := w.store.GetDownload(ctx, id)
	// An unreadable row runs anyway: the download reports its own errors.
	return ctx, done, err != nil || (found && job.Status != "failed")
}
