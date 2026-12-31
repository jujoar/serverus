package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/providers"
)

type batchReply struct {
	Results []batchResult `json:"results"`
	Queued  int           `json:"queued"`
	Skipped int           `json:"skipped"`
	Failed  int           `json:"failed"`
}

// setupBatch returns the server signed in as an admin, and bare.
func setupBatch(t *testing.T) (admin, bare http.Handler, store *db.DB) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	dirs := map[string]string{"clone-hero": t.TempDir()}
	registry := providers.NewRegistry()
	registry.Register(fakeProvider{})
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{SongsDirs: dirs}}
	worker := downloader.New(store, registry, dirs) // not run: everything stays queued
	bare = New(cfg, store, WithDownloads(registry, worker))
	return asAdmin(t, store, bare), bare, store
}

func batch(h http.Handler, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", gameURL+"batch-downloads", strings.NewReader(body)))
	return rec
}

func TestBatchDownloads(t *testing.T) {
	h, _, store := setupBatch(t)
	ctx := t.Context()
	// "owned" was downloaded before and its song is still in the library.
	if err := store.IndexSongs(ctx, []db.Song{{GameID: "clone-hero", Title: "Mine", Artist: "Band", FilePath: "m.sng", FileType: "sng"}}); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateDownload(ctx, db.Download{ID: "done", GameID: "clone-hero", ProviderID: "fake", ProviderSongID: "owned", Title: "Mine", Artist: "Band", Status: db.StatusCompleted}); err != nil {
		t.Fatal(err)
	}

	first := decode[batchReply](t, batch(h, `{"items":[
		{"provider_song_id":"a","title":"A","artist":"X","charter":"C"},
		{"provider_id":"fake","provider_song_id":"b","title":"B"},
		{"provider_id":"fake","provider_song_id":"a"},
		{"provider_song_id":"owned","title":"Mine","artist":"Band"},
		{"provider_song_id":" "},
		{"provider_id":"nope","provider_song_id":"c"}]}`), 202)
	want := []string{"queued ", "queued ", "skipped duplicate", "skipped in_library", "failed invalid", "failed unknown_provider"}
	for i, res := range first.Results {
		if got := res.Status + " " + res.Reason; got != want[i] {
			t.Errorf("item %d: %q, want %q", i, got, want[i])
		}
	}
	if first.Queued != 2 || first.Skipped != 2 || first.Failed != 2 {
		t.Errorf("counts: %+v", first)
	}
	if d := first.Results[0].Download; d == nil || d.Title != "A" || d.Charter != "C" || d.ProviderID != "fake" || d.Status != db.StatusPending {
		t.Errorf("download: %+v", d)
	}

	again := decode[batchReply](t, batch(h, `{"items":[{"provider_song_id":"a"},{"provider_song_id":"new"}]}`), 202)
	if again.Results[0].Reason != reasonQueued || again.Results[1].Status != batchQueued {
		t.Errorf("again: %+v", again)
	}
	list, err := store.ListDownloadsByGame(ctx, "clone-hero", 0)
	if err != nil || len(list) != 4 {
		t.Errorf("queue: %d %v", len(list), err)
	}
}

func TestBatchDownloadLimits(t *testing.T) {
	h, bare, store := setupBatch(t)
	items := func(n int) string {
		var list []string
		for i := range n {
			list = append(list, fmt.Sprintf(`{"provider_song_id":"%032d","title":%q}`, i, strings.Repeat("t", 300)))
		}
		return `{"items":[` + strings.Join(list, ",") + `]}`
	}
	for _, body := range []string{`{}`, `{"items":[]}`, items(maxBatch + 1), `nope`} {
		wantStatus(t, batch(h, body), 400)
	}
	// A full batch is larger than other request bodies may be.
	if got := decode[batchReply](t, batch(h, items(maxBatch)), 202); got.Queued != maxBatch {
		t.Errorf("queued %d", got.Queued)
	}
	_, token := newSession(t, store, "guest", db.RoleUser, time.Hour)
	wantStatus(t, send(bare, "POST", gameURL+"batch-downloads", token, items(1)), 403)
	wantStatus(t, send(bare, "POST", gameURL+"batch-downloads", "", items(1)), 401)
}
