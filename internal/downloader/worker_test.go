package downloader

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/db"
	"serverus/internal/providers"
)

const game = "clone-hero"

type fakeProvider struct {
	download func(ctx context.Context, id, dir string, progress providers.ProgressFunc) (string, error)
}

func (fakeProvider) GameID() string     { return game }
func (fakeProvider) ProviderID() string { return "fake" }
func (fakeProvider) Search(context.Context, providers.SearchQuery) (providers.SearchPage, error) {
	return providers.SearchPage{}, nil
}
func (f fakeProvider) Download(ctx context.Context, id, dir string, p providers.ProgressFunc) (string, error) {
	return f.download(ctx, id, dir, p)
}

func writeSNG(_ context.Context, id, dir string, progress providers.ProgressFunc) (string, error) {
	progress(100, 100)
	path := filepath.Join(dir, id+".sng")
	return path, os.WriteFile(path, []byte("SNGPKG"+id), 0o600)
}

func setup(t *testing.T, p fakeProvider) (*Worker, *db.DB, string) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	registry := providers.NewRegistry()
	registry.Register(p)
	dir := t.TempDir()
	w := New(store, registry, map[string]string{game: dir})
	w.pollInterval = time.Hour // only Notify may wake it
	return w, store, dir
}

// start runs the worker and returns a function that stops it and checks Run.
func start(t *testing.T, w *Worker) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()
	stop = func() {
		t.Helper()
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("Run: %v", err)
			}
			done <- nil // allows a second call from Cleanup
		case <-time.After(5 * time.Second):
			t.Fatal("Run did not return after cancel")
		}
	}
	t.Cleanup(stop)
	return stop
}

func enqueue(t *testing.T, w *Worker, songID string) db.Download {
	t.Helper()
	d, err := w.Enqueue(context.Background(), db.Download{GameID: game, ProviderID: "fake", ProviderSongID: songID})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func get(t *testing.T, store *db.DB, id string) db.Download {
	t.Helper()
	d, ok, err := store.GetDownload(context.Background(), id)
	if err != nil || !ok {
		t.Fatalf("get %s: %v, %v", id, ok, err)
	}
	return d
}

func waitStatus(t *testing.T, store *db.DB, id, status string) db.Download {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		d := get(t, store, id)
		if d.Status == status {
			return d
		}
		if time.Now().After(deadline) {
			t.Fatalf("download is %q (%s), want %q", d.Status, d.ErrorMessage, status)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestHappyPathAndProgressThrottle(t *testing.T) {
	step, resume := make(chan struct{}), make(chan struct{})
	w, store, dir := setup(t, fakeProvider{func(ctx context.Context, id, dir string, progress providers.ProgressFunc) (string, error) {
		for _, percents := range [][]int{{4}, {50}, {53, 20}} {
			for _, p := range percents {
				progress(int64(p), 100)
			}
			step <- struct{}{}
			<-resume
		}
		return writeSNG(ctx, id, dir, progress)
	}})
	start(t, w)
	time.Sleep(50 * time.Millisecond) // let the worker go idle
	d := enqueue(t, w, "song1")

	for _, want := range []int{0, 50, 50} {
		select {
		case <-step:
		case <-time.After(5 * time.Second):
			t.Fatal("Enqueue did not wake the worker")
		}
		if got := get(t, store, d.ID).Progress; got != want {
			t.Errorf("progress = %d, want %d", got, want)
		}
		resume <- struct{}{}
	}

	if got := waitStatus(t, store, d.ID, db.StatusCompleted); got.Progress != 100 {
		t.Errorf("progress = %d", got.Progress)
	}
	if _, err := os.Stat(filepath.Join(dir, "song1.sng")); err != nil {
		t.Error(err)
	}
	songs, err := store.ListSongsByGame(context.Background(), game)
	if err != nil || len(songs) != 1 || songs[0].FilePath != "song1.sng" {
		t.Errorf("songs = %+v, %v", songs, err)
	}
}

func TestDuplicateRejected(t *testing.T) {
	w, _, _ := setup(t, fakeProvider{writeSNG})
	enqueue(t, w, "song1")
	_, err := w.Enqueue(context.Background(), db.Download{GameID: game, ProviderID: "fake", ProviderSongID: "song1"})
	if !errors.Is(err, ErrAlreadyQueued) {
		t.Errorf("err = %v", err)
	}
	enqueue(t, w, "song2")
}

func TestFailureDoesNotStopWorker(t *testing.T) {
	w, store, _ := setup(t, fakeProvider{func(ctx context.Context, id, dir string, p providers.ProgressFunc) (string, error) {
		if id == "bad" {
			return "", errors.New("boom")
		}
		return writeSNG(ctx, id, dir, p)
	}})
	bad := enqueue(t, w, "bad")
	unknown, err := w.Enqueue(context.Background(), db.Download{GameID: game, ProviderID: "nope", ProviderSongID: "x"})
	if err != nil {
		t.Fatal(err)
	}
	good := enqueue(t, w, "good")
	start(t, w)

	waitStatus(t, store, good.ID, db.StatusCompleted)
	if got := get(t, store, bad.ID); got.Status != db.StatusFailed || got.ErrorMessage != "boom" {
		t.Errorf("bad = %+v", got)
	}
	if got := get(t, store, unknown.ID); got.Status != db.StatusFailed || got.ErrorMessage == "" {
		t.Errorf("unknown provider = %+v", got)
	}
	enqueue(t, w, "bad") // a failed download may be retried
}

func TestPanicFailsJobAndWorkerContinues(t *testing.T) {
	w, store, _ := setup(t, fakeProvider{func(ctx context.Context, id, dir string, p providers.ProgressFunc) (string, error) {
		if id == "bad" {
			panic("kaboom")
		}
		return writeSNG(ctx, id, dir, p)
	}})
	var logs bytes.Buffer
	w.Logger = slog.New(slog.NewTextHandler(&logs, nil))
	bad := enqueue(t, w, "bad")
	good := enqueue(t, w, "good")
	stop := start(t, w)

	waitStatus(t, store, good.ID, db.StatusCompleted)
	if got := get(t, store, bad.ID); got.Status != db.StatusFailed || got.ErrorMessage != "panic: kaboom" {
		t.Errorf("bad = %+v", got)
	}
	stop() // the buffer is safe to read once the worker has exited
	for _, want := range []string{"level=ERROR", "download_id=" + bad.ID, "panic=kaboom", "stack="} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("logs miss %q: %s", want, logs.String())
		}
	}
}

func TestStaleDownloadRecovered(t *testing.T) {
	w, store, _ := setup(t, fakeProvider{writeSNG})
	err := store.CreateDownload(context.Background(), db.Download{ID: "stale", GameID: game,
		ProviderID: "fake", ProviderSongID: "song1", Status: db.StatusDownloading})
	if err != nil {
		t.Fatal(err)
	}
	start(t, w)
	waitStatus(t, store, "stale", db.StatusCompleted)
}

func TestShutdownMidDownload(t *testing.T) {
	started := make(chan struct{})
	w, store, _ := setup(t, fakeProvider{func(ctx context.Context, _, _ string, _ providers.ProgressFunc) (string, error) {
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	}})
	d := enqueue(t, w, "song1")
	stop := start(t, w)
	<-started
	stop()
	if got := get(t, store, d.ID); got.Status != db.StatusDownloading || got.ErrorMessage != "" {
		t.Errorf("after shutdown: %+v", got)
	}
}
