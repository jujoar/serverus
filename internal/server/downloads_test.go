package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/providers"
)

const gameURL = "/api/games/clone-hero/"

// fakeProvider is an offline SongProvider that writes a tiny .sng.
type fakeProvider struct{}

func (fakeProvider) GameID() string     { return "clone-hero" }
func (fakeProvider) ProviderID() string { return "fake" }

func (fakeProvider) Search(_ context.Context, query string, page int) ([]providers.SearchResult, error) {
	return []providers.SearchResult{{ProviderID: "fake", ProviderSongID: "s1", Title: query, DurationMS: page}}, nil
}

func (fakeProvider) Download(_ context.Context, id, destDir string, onProgress providers.ProgressFunc) (string, error) {
	path := filepath.Join(destDir, id+".sng")
	onProgress(int64(len(sngData)), int64(len(sngData)))
	return path, os.WriteFile(path, []byte(sngData), 0o644)
}

func setupQueue(t *testing.T) (http.Handler, *downloader.Worker) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	dirs := map[string]string{"clone-hero": t.TempDir()}
	registry := providers.NewRegistry()
	registry.Register(fakeProvider{})
	worker := downloader.New(store, registry, dirs)
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{SongsDirs: dirs}}
	return asAdmin(t, store, New(cfg, store, WithDownloads(registry, worker))), worker
}

func post(h http.Handler, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", gameURL+"downloads", strings.NewReader(body)))
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder, status int) (v T) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil || rec.Code != status {
		t.Fatalf("got %d %s (%v), want %d", rec.Code, rec.Body, err, status)
	}
	return v
}

func TestSearch(t *testing.T) {
	h, _ := setupQueue(t)
	type response struct {
		GameID     string                   `json:"game_id"`
		ProviderID string                   `json:"provider_id"`
		Results    []providers.SearchResult `json:"results"`
	}
	for params, page := range map[string]int{"q=abc": 1, "q=abc&page=x": 1, "q=abc&page=3&provider=fake": 3} {
		got := decode[response](t, request(h, "GET", gameURL+"search?"+params), 200)
		if got.GameID != "clone-hero" || got.ProviderID != "fake" || len(got.Results) != 1 ||
			got.Results[0].Title != "abc" || got.Results[0].DurationMS != page {
			t.Errorf("%s: %+v", params, got)
		}
	}
	wantError(t, h, "GET", gameURL+"search", 400)
	wantError(t, h, "GET", gameURL+"search?q=%20%20", 400)
	wantError(t, h, "GET", gameURL+"search?q=a&provider=nope", 404)
	wantError(t, h, "GET", "/api/games/beat-saber/search?q=a", 404)
	wantError(t, h, "POST", gameURL+"search?q=a", 405)
}

func TestDownloadQueue(t *testing.T) {
	h, worker := setupQueue(t)
	const body = `{"provider_song_id":"s1","title":"T","artist":"A","charter":"C"}`

	queued := decode[downloadView](t, post(h, body), 202)
	if queued.ID == "" || queued.Status != db.StatusPending || queued.ProviderID != "fake" || queued.Title != "T" {
		t.Errorf("queued: %+v", queued)
	}
	decode[map[string]string](t, post(h, body), 409)
	for _, bad := range []string{"", "{", `{"title":"T"}`, `{"provider_song_id":" "}`} {
		decode[map[string]string](t, post(h, bad), 400)
	}
	decode[map[string]string](t, post(h, `{"provider_id":"nope","provider_song_id":"s1"}`), 404)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})

	one := gameURL + "downloads/" + queued.ID
	got := decode[downloadView](t, request(h, "GET", one), 200)
	for deadline := time.Now().Add(5 * time.Second); got.Status != db.StatusCompleted; {
		if time.Now().After(deadline) {
			t.Fatalf("download not completed: %+v", got)
		}
		time.Sleep(10 * time.Millisecond)
		got = decode[downloadView](t, request(h, "GET", one), 200)
	}
	if rec := request(h, "GET", gameURL+"manifest"); !strings.Contains(rec.Body.String(), `"file_path":"s1.sng"`) {
		t.Errorf("manifest: %s", rec.Body)
	}

	list := decode[struct {
		GameID    string         `json:"game_id"`
		Downloads []downloadView `json:"downloads"`
	}](t, request(h, "GET", gameURL+"downloads"), 200)
	if list.GameID != "clone-hero" || len(list.Downloads) != 1 || list.Downloads[0].ID != queued.ID {
		t.Errorf("list: %+v", list)
	}

	wantError(t, h, "GET", gameURL+"downloads/nope", 404)
	wantError(t, h, "GET", "/api/games/beat-saber/downloads/"+queued.ID, 404)
	wantError(t, h, "DELETE", gameURL+"downloads", 405)
}

func TestDownloadsUnavailable(t *testing.T) {
	h, _, _, _ := setup(t) // no registry or worker

	wantError(t, h, "GET", gameURL+"search?q=a", 503)
	wantError(t, h, "POST", gameURL+"downloads", 503)

	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := &config.Config{Mode: config.ModeClient, Server: &config.ServerConfig{
		SongsDirs: map[string]string{"clone-hero": t.TempDir()},
	}}
	wantError(t, asAdmin(t, store, New(cfg, store)), "GET", gameURL+"downloads", 503)
}
