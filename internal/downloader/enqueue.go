package downloader

import (
	"context"
	"crypto/rand"
	"math"

	"serverus/internal/db"
)

// Enqueue adds a pending download for d's game, provider and song. The ID,
// status, progress and error of d are replaced.
func (w *Worker) Enqueue(ctx context.Context, d db.Download) (db.Download, error) {
	added, errs := w.EnqueueAll(ctx, []db.Download{d})
	return added[0], errs[0]
}

type jobKey struct{ game, provider, song string }

func keyOf(d db.Download) jobKey { return jobKey{d.GameID, d.ProviderID, d.ProviderSongID} }

// EnqueueAll enqueues each job as Enqueue does, reading the queue only once.
// Both results match jobs by index. A job repeated in the list is queued once.
func (w *Worker) EnqueueAll(ctx context.Context, jobs []db.Download) ([]db.Download, []error) {
	w.enqueueMu.Lock()
	defer w.enqueueMu.Unlock()

	added, errs := make([]db.Download, len(jobs)), make([]error, len(jobs))
	active := map[jobKey]bool{}
	read := map[string]error{} // by game: what reading its queue returned
	for i, d := range jobs {
		err, done := read[d.GameID]
		if !done {
			// shortcut: scans the game's whole history, add an indexed query when it grows large.
			var existing []db.Download
			existing, err = w.store.ListDownloadsByGame(ctx, d.GameID, math.MaxInt32)
			read[d.GameID] = err
			for _, e := range existing {
				if e.Status == db.StatusPending || e.Status == db.StatusDownloading {
					active[keyOf(e)] = true
				}
			}
		}
		switch {
		case err != nil:
			errs[i] = err
		case active[keyOf(d)]:
			errs[i] = ErrAlreadyQueued
		default:
			added[i], errs[i] = w.create(ctx, d)
			active[keyOf(d)] = errs[i] == nil
		}
	}
	return added, errs
}

func (w *Worker) create(ctx context.Context, d db.Download) (db.Download, error) {
	d.ID, d.Status, d.Progress, d.ErrorMessage, d.Note, d.FilePath = rand.Text(), db.StatusPending, 0, "", "", ""
	if err := w.store.CreateDownload(ctx, d); err != nil {
		return db.Download{}, err
	}
	w.Notify()
	created, _, err := w.store.GetDownload(ctx, d.ID) // for the database timestamps
	return created, err
}
