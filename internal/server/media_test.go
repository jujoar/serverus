package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/providers"
	"serverus/internal/scanner"
	"serverus/internal/sng/sngtest"
)

func mediaSetup(t *testing.T) (http.Handler, string, map[string]string) {
	t.Helper()
	root := t.TempDir()
	audio := bytes.Repeat([]byte("audio"), 200<<10)
	write(t, filepath.Join(root, "Packed.sng"), string(sngtest.Build(
		[]string{"name", "Packed", "preview_start_time", "1500"},
		sngtest.File{Name: "song.opus", Data: audio}, sngtest.File{Name: "album.png", Data: []byte("png")})))
	write(t, filepath.Join(root, "Loose", "song.ini"), "name=Loose")
	write(t, filepath.Join(root, "Loose", "guitar.ogg"), string(audio))
	write(t, filepath.Join(root, "Loose", "crowd.ogg"), "crowd")
	write(t, filepath.Join(root, "Silent", "song.ini"), "name=Silent")
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if _, err := scanner.ScanAndSync(context.Background(), store, "clone-hero", root); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": root}}}
	return asAdmin(t, store, New(cfg, store)), root, songIDs(t, store)
}

func songPath(id, rest string) string { return gameURL + "songs/" + id + rest }

func ranged(h http.Handler, url, value string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", url, nil)
	req.Header.Set("Range", value)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSongAudio(t *testing.T) {
	h, _, ids := mediaSetup(t)
	for path, start := range map[string]int{"Packed.sng": 1500, "Loose": 0} {
		info := decode[audioInfo](t, request(h, "GET", songPath(ids[path], "/audio")), 200)
		if len(info.Tracks) != 1 || info.Clip || info.StartMS != start {
			t.Errorf("%s: %+v", path, info)
		}
		rec := ranged(h, songPath(ids[path], "/audio/0"), "bytes=5-14")
		if rec.Code != 206 || rec.Body.String() != "audioaudio" {
			t.Errorf("%s range: %d %q", path, rec.Code, rec.Body)
		}
	}
	wantError(t, h, "GET", songPath(ids["Silent"], "/audio"), 404)
	wantError(t, h, "GET", songPath(ids["Loose"], "/audio/1"), 404) // the crowd is not a track
	wantError(t, h, "GET", songPath(ids["Loose"], "/audio/-1"), 404)
	wantError(t, h, "GET", songPath(ids["Loose"], "/audio/crowd.ogg"), 404)
	wantError(t, h, "GET", songPath("999", "/audio"), 404)
	wantError(t, h, "GET", "/api/games/beat-saber/songs/1/audio", 404)
	wantError(t, h, "POST", songPath(ids["Loose"], "/audio"), 405)
}

func TestSongArt(t *testing.T) {
	h, _, ids := mediaSetup(t)
	rec := request(h, "GET", songPath(ids["Packed.sng"], "/art"))
	tag := rec.Header().Get("ETag")
	if rec.Code != 200 || rec.Body.String() != "png" || rec.Header().Get("Content-Type") != "image/png" ||
		tag == "" || rec.Header().Get("Cache-Control") == "" {
		t.Fatalf("art: %d %v", rec.Code, rec.Header())
	}
	req := httptest.NewRequest("GET", songPath(ids["Packed.sng"], "/art"), nil)
	req.Header.Set("If-None-Match", tag)
	again := httptest.NewRecorder()
	h.ServeHTTP(again, req)
	if again.Code != 304 {
		t.Errorf("revalidation: %d", again.Code)
	}
	wantError(t, h, "GET", songPath(ids["Loose"], "/art"), 404)
}

// A catalog entry that points out of the library must not be served.
func TestSongMediaStaysInTheLibrary(t *testing.T) {
	h, store, _, _ := setup(t)
	if err := store.UpsertSong(context.Background(), db.Song{GameID: "clone-hero", Title: "x", Artist: "y",
		FileType: "folder", FilePath: "../outside", FileHash: "h"}); err != nil {
		t.Fatal(err)
	}
	id := songIDs(t, store)["../outside"]
	wantError(t, h, "GET", songPath(id, "/art"), 400)
	wantError(t, h, "GET", songPath(id, "/audio/0"), 400)
}

// stalled is a client that has stopped taking the stream, as a paused player does.
type stalled struct {
	*httptest.ResponseRecorder
	once           sync.Once
	writing, taken chan struct{}
}

func (s *stalled) Write(p []byte) (int, error) {
	s.once.Do(func() { close(s.writing) })
	<-s.taken
	return s.ResponseRecorder.Write(p)
}

func TestDeleteWhileStreaming(t *testing.T) {
	h, root, ids := mediaSetup(t)
	for path, id := range map[string]string{"Packed.sng": ids["Packed.sng"], "Loose": ids["Loose"]} {
		w := &stalled{ResponseRecorder: httptest.NewRecorder(), writing: make(chan struct{}), taken: make(chan struct{})}
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer func() { recover() }() // a stream cut short may abort
			h.ServeHTTP(w, httptest.NewRequest("GET", songPath(id, "/audio/0"), nil))
		}()
		<-w.writing
		rec := request(h, "DELETE", songPath(id, ""))
		if rec.Code != 200 {
			t.Errorf("%s: delete got %d %s", path, rec.Code, rec.Body)
		}
		if _, err := os.Stat(filepath.Join(root, path)); !os.IsNotExist(err) {
			t.Errorf("%s: still on disk: %v", path, err)
		}
		close(w.taken)
		<-done
	}
}

type previewProvider struct{ fakeProvider }

func (previewProvider) Preview(_ context.Context, id string) (providers.Preview, error) {
	if id != "s1" {
		return providers.Preview{}, providers.ErrNoSong
	}
	return providers.Preview{Clip: true, Tracks: []providers.AudioTrack{{Type: "audio/ogg",
		Open: func(context.Context) io.ReadSeekCloser {
			return struct {
				io.ReadSeeker
				io.Closer
			}{bytes.NewReader([]byte("0123456789")), io.NopCloser(nil)}
		}}}}, nil
}

func TestPreview(t *testing.T) {
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	registry := providers.NewRegistry()
	registry.Register(previewProvider{})
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": t.TempDir()}}}
	plain := New(cfg, store, WithDownloads(registry, nil))
	wantError(t, plain, "GET", gameURL+"previews/s1", 401)
	h := asAdmin(t, store, plain)

	info := decode[audioInfo](t, request(h, "GET", gameURL+"previews/s1?provider=fake"), 200)
	if !info.Clip || len(info.Tracks) != 1 {
		t.Errorf("info %+v", info)
	}
	if rec := ranged(h, gameURL+"previews/s1/0", "bytes=2-4"); rec.Code != 206 || rec.Body.String() != "234" {
		t.Errorf("range: %d %q", rec.Code, rec.Body)
	}
	wantError(t, h, "GET", gameURL+"previews/s1/9", 404)
	wantError(t, h, "GET", gameURL+"previews/other", 404)
	wantError(t, h, "GET", gameURL+"previews/s1?provider=nope", 404)

	other, _ := setupQueue(t) // its provider cannot preview
	wantError(t, other, "GET", gameURL+"previews/s1", 404)
}

func TestSearchMarksOwned(t *testing.T) {
	result := func(id, title, artist string) providers.SearchResult {
		return providers.SearchResult{ProviderID: "fake", ProviderSongID: id, Title: title, Artist: artist}
	}
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	ctx := context.Background()
	for i, song := range [][2]string{{"Don’t Stop Me Now", "Queen"}, {"Painkiller (2x Bass)", "Judas Priest"}, {"Hero", "Band"}} {
		if err := store.UpsertSong(ctx, db.Song{GameID: "clone-hero", Title: song[0], Artist: song[1], FileType: "sng",
			FilePath: strconv.Itoa(i) + ".sng", FileHash: "h"}); err != nil {
			t.Fatal(err)
		}
	}
	for id, song := range map[string][3]string{
		"downloaded": {"Hero", "Band", db.StatusCompleted},
		"deleted":    {"Gone", "Band", db.StatusCompleted},
		"failed":     {"Hero", "Nobody", db.StatusFailed},
	} {
		if err := store.CreateDownload(ctx, db.Download{ID: id, GameID: "clone-hero", ProviderID: "fake",
			ProviderSongID: id, Title: song[0], Artist: song[1], Status: song[2]}); err != nil {
			t.Fatal(err)
		}
	}
	p := spyProvider{got: new(providers.SearchQuery), calls: new(int), page: providers.SearchPage{Results: []providers.SearchResult{
		result("downloaded", "Hero", "Band"),
		result("a", "don't  stop me now", "QUEEN"),
		result("b", "Painkiller [2x Bass]", "Judas Priest"),
		result("c", "Painkiller", "Judas Priest"),
		result("deleted", "Gone", "Band"),
		result("d", "<color=#fff>Hero</color>", "Band"),
		result("e", "Hero", "Other Band"),
	}}}
	registry := providers.NewRegistry()
	registry.Register(p)
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": t.TempDir()}}}
	h := asAdmin(t, store, New(cfg, store, WithDownloads(registry, nil)))

	var res struct {
		Results []searchResult `json:"results"`
	}
	rec := request(h, "GET", gameURL+"search?q=a")
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || rec.Code != 200 {
		t.Fatalf("%d %v", rec.Code, err)
	}
	for i, want := range []string{ownedExact, ownedSong, ownedSong, "", "", ownedSong, ""} {
		if got := res.Results[i].Owned; got != want {
			t.Errorf("%s: owned %q, want %q", res.Results[i].ProviderSongID, got, want)
		}
	}
}
