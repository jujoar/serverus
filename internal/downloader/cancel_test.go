package downloader

import (
	"context"
	"testing"

	"serverus/internal/db"
)

func TestCancelStopsRunningJob(t *testing.T) {
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	w := New(store, nil, nil)
	if err := store.CreateDownload(ctx, db.Download{ID: "d", GameID: "g", Status: db.StatusDownloading}); err != nil {
		t.Fatal(err)
	}

	job, done, ok := w.begin(ctx, "d")
	defer done()
	if !ok || job.Err() != nil {
		t.Fatalf("begin: ok=%v err=%v", ok, job.Err())
	}
	if err := w.Cancel(ctx, "d"); err != nil || job.Err() == nil {
		t.Errorf("cancel: %v, job context %v", err, job.Err())
	}
	// A job cancelled between its claim and its start never runs.
	if _, again, ok := w.begin(ctx, "d"); ok {
		again()
		t.Error("a cancelled job was started")
	} else {
		again()
	}
}
