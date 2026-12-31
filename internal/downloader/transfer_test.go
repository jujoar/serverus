package downloader

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"serverus/internal/db"
	"serverus/internal/providers"
	"serverus/internal/scanner"
)

const chartID = "0123456789abcdef0123456789abcdef"

// eventually polls ok, so that no test depends on how fast the machine is.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !ok(); {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// throttled serves a .sng that sends one chunk for each value on next, then
// blocks. aborted is closed when the client gives up.
type throttled struct {
	next    chan struct{}
	aborted chan struct{}
}

const chunk, chunks = 64 << 10, 10

func setupThrottled(t *testing.T) (*Worker, *db.DB, string, *throttled) {
	t.Helper()
	s := &throttled{next: make(chan struct{}), aborted: make(chan struct{})}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(chunk*chunks))
		for {
			select {
			case <-s.next:
				_, _ = w.Write(make([]byte, chunk))
				w.(http.Flusher).Flush()
			case <-r.Context().Done():
				close(s.aborted)
				return
			}
		}
	}))
	t.Cleanup(srv.Close)
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	p := providers.NewEnchorProvider()
	p.FilesBaseURL, p.CheckSpace = srv.URL, nil
	registry := providers.NewRegistry()
	registry.Register(p)
	dir := t.TempDir()
	return New(store, registry, map[string]string{game: dir}), store, dir, s
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	list, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func wantCancelled(t *testing.T, store *db.DB, dir, id string) {
	t.Helper()
	if d := get(t, store, id); d.Status != db.StatusFailed || d.ErrorMessage != db.CancelledMessage {
		t.Errorf("row = %s %q", d.Status, d.ErrorMessage)
	}
	if left := files(t, dir); len(left) != 0 {
		t.Errorf("files left behind: %v", left)
	}
	if songs, err := store.ListSongsByGame(context.Background(), game); err != nil || len(songs) != 0 {
		t.Errorf("indexed songs = %+v, %v", songs, err)
	}
}

func TestSpeedAndCancelMidTransfer(t *testing.T) {
	w, store, dir, server := setupThrottled(t)
	d, err := w.Enqueue(context.Background(), db.Download{GameID: game, ProviderID: "enchor", ProviderSongID: chartID})
	if err != nil {
		t.Fatal(err)
	}
	start(t, w)
	live := func() Live { l, _ := w.Live(d.ID); return l }

	server.next <- struct{}{}
	eventually(t, "the first chunk", func() bool { return live().BytesDownloaded == chunk })
	time.Sleep(sampleEvery + 50*time.Millisecond) // a speed needs an interval
	server.next <- struct{}{}
	eventually(t, "a speed", func() bool { return live().SpeedBPS > 0 })
	if l := live(); l.TotalBytes != chunk*chunks || l.Finishing {
		t.Errorf("live = %+v", l)
	}
	if parts := files(t, dir); len(parts) != 1 || !strings.HasSuffix(parts[0], ".part") {
		t.Fatalf("files during transfer = %v", parts)
	}

	if ok, err := w.Cancel(context.Background(), d.ID); !ok || err != nil {
		t.Fatalf("cancel: %v %v", ok, err)
	}
	// Reported at once, even while the job is still tearing down.
	if l, ok := w.Live(d.ID); ok || l.SpeedBPS != 0 {
		t.Errorf("live after cancel = %+v %v", l, ok)
	}
	select {
	case <-server.aborted:
	case <-time.After(5 * time.Second):
		t.Fatal("the request was not aborted")
	}
	eventually(t, "the partial file to go", func() bool { return len(files(t, dir)) == 0 })
	wantCancelled(t, store, dir, d.ID)
}

func TestCancelQueued(t *testing.T) {
	var ran []string
	w, store, dir := setup(t, fakeProvider{func(ctx context.Context, id, dir string, p providers.ProgressFunc) (string, error) {
		ran = append(ran, id)
		return writeSNG(ctx, id, dir, p)
	}})
	skipped := enqueue(t, w, "skipped")
	if ok, err := w.Cancel(context.Background(), skipped.ID); !ok || err != nil {
		t.Fatalf("cancel: %v %v", ok, err)
	}
	after := enqueue(t, w, "after")
	stop := start(t, w)
	waitStatus(t, store, after.ID, db.StatusCompleted)
	if ok, err := w.Cancel(context.Background(), after.ID); ok || err != nil {
		t.Errorf("cancel a completed job: %v %v", ok, err)
	}
	stop()
	if len(ran) != 1 || ran[0] != "after" {
		t.Errorf("ran = %v", ran)
	}
	if got := get(t, store, after.ID); got.Status != db.StatusCompleted {
		t.Errorf("after = %+v", got)
	}
	if left := files(t, dir); len(left) != 1 {
		t.Errorf("files = %v", left)
	}
}

// A cancel that lands when the file is saved but not yet committed removes it.
func TestCancelAsTransferEnds(t *testing.T) {
	var w *Worker
	var id string
	w, store, dir := setup(t, fakeProvider{func(ctx context.Context, song, dir string, p providers.ProgressFunc) (string, error) {
		path, err := writeSNG(ctx, song, dir, p)
		if ok, err := w.Cancel(context.Background(), id); !ok || err != nil {
			t.Errorf("cancel: %v %v", ok, err)
		}
		return path, err
	}})
	id = enqueue(t, w, "late").ID
	start(t, w)
	eventually(t, "the saved file to go", func() bool { return len(files(t, dir)) == 0 && get(t, store, id).Status == db.StatusFailed })
	wantCancelled(t, store, dir, id)
}

func TestCancelWhileFinishingIsRefused(t *testing.T) {
	w, store, dir := setup(t, fakeProvider{writeSNG})
	unlock := scanner.Lock() // holds the job at indexing
	d := enqueue(t, w, "song1")
	start(t, w)
	eventually(t, "finishing", func() bool { l, _ := w.Live(d.ID); return l.Finishing })
	ok, err := w.Cancel(context.Background(), d.ID)
	unlock()
	if ok || !errors.Is(err, ErrFinishing) {
		t.Errorf("cancel: %v %v", ok, err)
	}
	waitStatus(t, store, d.ID, db.StatusCompleted)
	if _, err := os.Stat(filepath.Join(dir, "song1.sng")); err != nil {
		t.Error(err)
	}
	eventually(t, "the job to end", func() bool { _, ok := w.Live(d.ID); return !ok })
}

func TestRemoveDownloadedStaysInside(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	for _, path := range []string{"", root, outside, filepath.Dir(root), filepath.Join(root, "..", "x")} {
		if err := removeDownloaded(root, path); err == nil {
			t.Errorf("removed %q", path)
		}
	}
	if _, err := os.Stat(outside); err != nil {
		t.Error(err)
	}
}

func TestSpeedMeter(t *testing.T) {
	t0 := time.Now()
	at := func(ms int) time.Time { return t0.Add(time.Duration(ms) * time.Millisecond) }
	var m speedMeter
	m.add(at(0), 1000) // the baseline
	m.add(at(100), 2000)
	if got := m.bps(at(100)); got != 0 {
		t.Errorf("before one interval: %d", got)
	}
	m.add(at(500), 501_000)
	if got := m.bps(at(500)); got != 1_000_000 {
		t.Errorf("first sample: %d", got)
	}
	m.add(at(1000), 501_000) // nothing arrived: the average falls, but not to 0 at once
	if got := m.bps(at(1000)); got <= 0 || got >= 1_000_000 {
		t.Errorf("smoothed: %d", got)
	}
	if got := m.bps(at(1000).Add(stallAfter + time.Millisecond)); got != 0 {
		t.Errorf("stalled: %d", got)
	}
}
