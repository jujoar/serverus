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
	if ok, err := w.Cancel(ctx, "d"); !ok || err != nil || job.Err() == nil {
		t.Errorf("cancel: %v %v, job context %v", ok, err, job.Err())
	}
	if ok, err := w.Cancel(ctx, "d"); ok || err != nil {
		t.Errorf("second cancel: %v %v", ok, err)
	}
	if ok, err := w.Cancel(ctx, "no-such-job"); ok || err != nil {
		t.Errorf("unknown job: %v %v", ok, err)
	}
	// A job cancelled between its claim and its start never runs.
	if _, again, ok := w.begin(ctx, "d"); ok {
		again()
		t.Error("a cancelled job was started")
	} else {
		again()
	}
}
