package server

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/providers"
	"serverus/internal/scanner"
)

// chartProvider's search tells of a chart, and downloading it writes a .sng.
type chartProvider struct{ fakeProvider }

func (chartProvider) Search(context.Context, providers.SearchQuery) (providers.SearchPage, error) {
	rating := 3
	return providers.SearchPage{Results: []providers.SearchResult{{
		ProviderID: "fake", ProviderSongID: "s1", Title: "<b>Queued</b>", Artist: "Band", Charter: "Charter",
		Album: "<color=#FF0000>Disc</color>", Year: "2001", DurationMS: 61000, AlbumArtURL: "https://art.example/a.jpg",
		Instruments: []providers.Instrument{{Name: "guitar", Intensity: &rating,
			Tracks: []providers.Track{{Difficulty: "expert", Notes: 900}}}},
	}}}, nil
}

type queueList struct {
	Downloads []downloadView `json:"downloads"`
}

func chartSong(t *testing.T, root, folder, charter string) {
	t.Helper()
	write(t, filepath.Join(root, folder, "song.ini"), "[song]\nname = <color=red>Anthem</color>\nartist = <b>Band</b>\n"+
		"charter = "+charter+"\nalbum = <i>Disc</i>\nyear = 1999\nsong_length = 201000\ndiff_guitar = 4\n")
	write(t, filepath.Join(root, folder, "notes.chart"), fullChart())
}

func TestDownloadsShowTheLibrarySong(t *testing.T) {
	root := t.TempDir()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{
		SongsDirs: map[string]string{"clone-hero": root}}}
	h := asAdmin(t, store, New(cfg, store))
	chartSong(t, root, "Landed", "<color=blue>Neo</color>")
	ctx := context.Background()
	scan := func() {
		t.Helper()
		if _, err := scanner.ScanAndSync(ctx, store, "clone-hero", root); err != nil {
			t.Fatal(err)
		}
	}
	scan()

	add := func(id, status, title, charter, path string) {
		t.Helper()
		err := store.CreateDownload(ctx, db.Download{ID: id, GameID: "clone-hero", ProviderID: "p", ProviderSongID: id,
			Title: title, Artist: "Band", Charter: charter, Status: status,
			Meta: `{"album":"From search","duration_ms":5000,"instruments":null}`})
		if err == nil && path != "" {
			err = store.SetDownloadPath(ctx, id, path)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	add("by-path", db.StatusCompleted, "Renamed since", "Someone", "Landed")
	add("by-name", db.StatusCompleted, "Anthem", "Neo", "") // as downloaded before v1.6
	add("no-charter", db.StatusCompleted, "<b>Anthem</b>", "", "Moved away")
	add("other-chart", db.StatusCompleted, "Anthem", "Trinity", "")
	add("waiting", db.StatusPending, "Anthem", "Neo", "")

	list := func() map[string]downloadView {
		t.Helper()
		got := map[string]downloadView{}
		for _, d := range decode[queueList](t, request(h, "GET", gameURL+"downloads"), http.StatusOK).Downloads {
			got[d.ID] = d
		}
		return got
	}
	got := list()
	for _, id := range []string{"by-path", "by-name", "no-charter"} {
		song := got[id].Song
		if song == nil {
			t.Fatalf("%s: no song: %+v", id, got[id])
		}
		if song.Title != "Anthem" || song.Artist != "Band" || song.Charter != "Neo" || song.Album != "Disc" ||
			song.Year != "1999" || song.DurationMS != 201000 || summary(*song) != "guitar(4):"+allLevels {
			t.Errorf("%s: %+v (%s)", id, *song, summary(*song))
		}
	}
	// Only a download whose landing place is known can be said to be gone.
	if got["other-chart"].Gone || got["by-path"].Gone {
		t.Error("said to be gone")
	}
	// Another chart of the song is not this one, and a queued job has no song yet.
	for _, id := range []string{"other-chart", "waiting"} {
		if d := got[id]; d.Song != nil || d.Chart == nil || d.Chart.Album != "From search" {
			t.Errorf("%s: %+v, chart %+v", id, d.Song, d.Chart)
		}
	}
	if got["no-charter"].Title != "Anthem" {
		t.Errorf("markup left in %q", got["no-charter"].Title)
	}

	// Deleted from the library since: what the search told remains.
	if err := os.RemoveAll(filepath.Join(root, "Landed")); err != nil {
		t.Fatal(err)
	}
	scan()
	for id, d := range list() {
		if d.Gone != (id == "by-path" || id == "no-charter") {
			t.Errorf("%s: gone %v", id, d.Gone)
		}
		if d.Song != nil || d.Chart == nil || d.Chart.DurationMS != 5000 {
			t.Errorf("%s after deletion: %+v, chart %+v", id, d.Song, d.Chart)
		}
	}
}

// What a search told stays with the queued job, and with a retry of it.
func TestDownloadKeepsItsSearchChart(t *testing.T) {
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	dirs := map[string]string{"clone-hero": t.TempDir()}
	registry := providers.NewRegistry()
	registry.Register(chartProvider{})
	worker := downloader.New(store, registry, dirs)
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{SongsDirs: dirs}}
	h := asAdmin(t, store, New(cfg, store, WithDownloads(registry, worker)))

	if rec := request(h, "GET", gameURL+"search?q=a"); rec.Code != http.StatusOK {
		t.Fatalf("search: %d %s", rec.Code, rec.Body)
	}
	const body = `{"provider_song_id":"s1","title":"<b>Queued</b>","artist":"Band","charter":"Charter"}`
	queued := decode[downloadView](t, post(h, body), 202)

	listed := func(id string) downloadView {
		t.Helper()
		for _, d := range decode[queueList](t, request(h, "GET", gameURL+"downloads"), 200).Downloads {
			if d.ID == id {
				return d
			}
		}
		t.Fatalf("%s not listed", id)
		return downloadView{}
	}
	check := func(d downloadView) {
		t.Helper()
		c := d.Chart
		if d.Title != "Queued" || c == nil || c.Album != "Disc" || c.Year != "2001" || c.DurationMS != 61000 ||
			c.AlbumArtURL != "https://art.example/a.jpg" ||
			summary(manifestSong{Instruments: c.Instruments}) != "guitar(3):expert" {
			t.Errorf("listed %+v, chart %+v", d, c)
		}
	}
	check(listed(queued.ID))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()
	deadline := time.Now().Add(5 * time.Second)
	for listed(queued.ID).Status != db.StatusCompleted {
		if time.Now().After(deadline) {
			t.Fatalf("download not completed: %+v", listed(queued.ID))
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if d, _, err := store.GetDownload(context.Background(), queued.ID); err != nil || d.FilePath != "s1.sng" {
		t.Errorf("recorded path %q, %v", d.FilePath, err)
	}
	if listed(queued.ID).Song == nil {
		t.Error("the downloaded song is not matched")
	}

	// As after a restart of Serverus, when no search is remembered.
	again := New(cfg, store, WithDownloads(registry, worker))
	_, token := newSession(t, store, "other-admin", db.RoleAdmin, time.Hour)
	retried := decode[downloadView](t, send(again, "POST", gameURL+"downloads", token, body), 202)
	check(listed(retried.ID))
}
