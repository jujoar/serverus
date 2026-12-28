package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"syscall"
	"testing"
	"testing/iotest"
	"time"

	"serverus/internal/db"
	"serverus/internal/diskspace"
	"serverus/internal/providers"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDiskFullFailsJobsAndKeepsWorkerAlive(t *testing.T) {
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	dir := t.TempDir()

	// The first job passes the pre-flight check and fills the drive while
	// writing; the second one is rejected before writing.
	checks := 0
	p := providers.NewEnchorProvider()
	p.CheckSpace = func(string, uint64) error {
		if checks++; checks > 1 {
			return fmt.Errorf("%w: 3 MiB free", diskspace.ErrInsufficientSpace)
		}
		return nil
	}
	p.Client = &http.Client{Transport: roundTrip(func(*http.Request) (*http.Response, error) {
		body := io.MultiReader(strings.NewReader("partial data"), iotest.ErrReader(syscall.ENOSPC))
		return &http.Response{StatusCode: 200, ContentLength: 1000, Body: io.NopCloser(body)}, nil
	})}
	registry := providers.NewRegistry()
	registry.Register(p)
	w := New(store, registry, map[string]string{"clone-hero": dir})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()
	defer func() { cancel(); <-done }()

	for i, want := range []string{"partial file removed", "3 MiB free"} {
		job, err := w.Enqueue(ctx, db.Download{GameID: "clone-hero", ProviderID: "enchor",
			ProviderSongID: strings.Repeat(fmt.Sprint(i), 32), Title: "t"})
		if err != nil {
			t.Fatal(err)
		}
		for deadline := time.Now().Add(5 * time.Second); job.Status != db.StatusFailed; {
			if time.Now().After(deadline) {
				t.Fatalf("job %d is still %s", i, job.Status)
			}
			time.Sleep(10 * time.Millisecond)
			if job, _, err = store.GetDownload(ctx, job.ID); err != nil {
				t.Fatal(err)
			}
		}
		if msg := job.ErrorMessage; !strings.Contains(msg, "insufficient disk space") || !strings.Contains(msg, want) {
			t.Errorf("job %d: %q", i, msg)
		}
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Errorf("job %d left files behind: %v %v", i, files, err)
		}
	}
}
