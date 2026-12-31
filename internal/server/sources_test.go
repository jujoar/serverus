package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/providers"
	"serverus/internal/spotify"
)

// stubEnchor is the primary provider, answering from a list.
type stubEnchor struct {
	fakeProvider
	results []providers.SearchResult
	err     *error
	queries *[]string
}

func (stubEnchor) ProviderID() string { return "enchor" }

func (p stubEnchor) Search(_ context.Context, q providers.SearchQuery) (providers.SearchPage, error) {
	*p.queries = append(*p.queries, q.Keyword)
	return providers.SearchPage{Results: slices.Clone(p.results)}, *p.err
}

func enchorChart(id, title string, intensity int) providers.SearchResult {
	return providers.SearchResult{
		ProviderID: "enchor", ProviderSongID: id, Title: title, Artist: "Metallica", Charter: "Charter", DirectDownload: true,
		Instruments: []providers.Instrument{{Name: "guitar", Intensity: &intensity, Tracks: []providers.Track{{Difficulty: "expert"}}}},
	}
}

// rvFile is a record of a one-guitar Expert chart; rating 5 equals enchor's 4.
func rvFile(id, title, link string, rating int) string {
	return fmt.Sprintf(`{"data":{},"file":{"file_id":%q,"gameformat":"ch","file_name":"a.zip","download_url":%q,
		"file_title":%q,"file_artist":"Metallica","author":{"name":"Charter"},"diff_guitar":%d,"difficulties":{"guitar":{"x":1}}}}`,
		id, link, title, rating)
}

type sourceSetup struct {
	h           http.Handler // signed in as an admin
	bare        http.Handler
	store       *db.DB
	cfg         *config.Config
	configPath  string
	enchorErr   error
	enchorAsked []string
	rv          *providers.RhythmVerseProvider
	rvAsked     atomic.Int32
	rvServe     http.HandlerFunc
	playlist    string // the embed page Spotify answers with
}

func newSourceSetup(t *testing.T, records ...string) *sourceSetup {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	x := &sourceSetup{store: store}
	x.rvServe = func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"status":"success","data":{"records":{"total_filtered":%d},"songs":[%s]}}`, len(records), strings.Join(records, ","))
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/embed/") {
			_, _ = io.WriteString(w, x.playlist)
			return
		}
		x.rvAsked.Add(1)
		x.rvServe(w, r)
	}))
	t.Cleanup(ts.Close)
	x.rv = providers.NewRhythmVerseProvider()
	x.rv.BaseURL, x.rv.Spacing = ts.URL, 0

	dirs := map[string]string{"clone-hero": t.TempDir()}
	registry := providers.NewRegistry()
	registry.Register(stubEnchor{results: []providers.SearchResult{enchorChart("e1", "One", 4), enchorChart("e2", "One (2x Bass)", 4)},
		err: &x.enchorErr, queries: &x.enchorAsked})
	registry.Register(x.rv)
	x.cfg = &config.Config{Mode: config.ModeNode, Server: &config.ServerConfig{Port: 8080, SongsDirs: dirs}}
	path := filepath.Join(t.TempDir(), "config.json")
	x.configPath = path
	if err := config.Save(path, *x.cfg); err != nil {
		t.Fatal(err)
	}
	client := spotify.NewClient()
	client.BaseURL = ts.URL
	worker := downloader.New(store, registry, dirs) // not run: everything stays queued
	x.bare = New(x.cfg, store, WithDownloads(registry, worker), WithConfigPath(path), WithSpotify(client))
	x.h = asAdmin(t, store, x.bare)
	saved := matchSpacing
	matchSpacing = 0
	t.Cleanup(func() { matchSpacing = saved })
	return x
}

func (x *sourceSetup) enable(t *testing.T) {
	t.Helper()
	wantStatus(t, send(x.h, "PATCH", "/api/node/sources", "", `{"rhythmverse":true}`), 200)
}

type searchReply struct {
	ProviderID string         `json:"provider_id"`
	Results    []searchResult `json:"results"`
	Warnings   []warning      `json:"warnings"`
}

func (x *sourceSetup) search(t *testing.T, params string, status int) searchReply {
	t.Helper()
	return decode[searchReply](t, send(x.h, "GET", gameURL+"search?"+params, "", ""), status)
}

func ids(results []searchResult) (out []string) {
	for _, r := range results {
		out = append(out, r.ProviderID+" "+r.Title)
	}
	return out
}

const goodLink = "https://files.catbox.moe/a.zip"

func TestRhythmVerseIsOptIn(t *testing.T) {
	x := newSourceSetup(t, rvFile("f1", "Two", goodLink, 5))
	_, user := newSession(t, x.store, "guest", db.RoleUser, time.Hour)
	view := func(token string) bool {
		return decode[map[string]bool](t, send(x.bare, "GET", "/api/node/sources", token, ""), 200)["rhythmverse"]
	}
	if view(user) {
		t.Error("on by default")
	}
	wantStatus(t, send(x.bare, "GET", "/api/node/sources", "", ""), 401)
	wantStatus(t, send(x.bare, "PATCH", "/api/node/sources", user, `{"rhythmverse":true}`), 403)
	wantStatus(t, send(x.h, "PATCH", "/api/node/sources", "", `{}`), 400)

	// A song ID from an earlier time it was on is refused too.
	x.enable(t)
	id := x.search(t, "q=two&provider=rhythmverse", 200).Results[0].ProviderSongID
	wantStatus(t, send(x.h, "PATCH", "/api/node/sources", "", `{"rhythmverse":false}`), 200)
	x.rvAsked.Store(0)

	x.search(t, "q=one&provider=rhythmverse", 403)
	if got := x.search(t, "q=one&provider=all", 200); len(got.Results) != 2 || len(got.Warnings) != 0 || got.ProviderID != "enchor" {
		t.Errorf("all, when off: %+v", got)
	}
	song := `{"provider_id":"rhythmverse","provider_song_id":"` + id + `","title":"Two"}`
	wantStatus(t, send(x.h, "POST", gameURL+"downloads", "", song), 403)
	wantStatus(t, send(x.h, "POST", gameURL+"requests", "", song), 403)
	batch := decode[batchReply](t, send(x.h, "POST", gameURL+"batch-downloads", "", `{"items":[`+song+`]}`), 202)
	if batch.Results[0].Reason != reasonDisabled {
		t.Errorf("batch: %+v", batch.Results[0])
	}
	if x.rvAsked.Load() != 0 {
		t.Error("RhythmVerse was asked while off")
	}

	x.enable(t)
	if saved, err := config.Load(x.configPath); err != nil || !saved.RhythmVerse {
		t.Error("not saved", err)
	}
	if !view(user) {
		t.Error("a user is not told it is on")
	}
}

func TestSearchBothMergesAndIsolatesFailures(t *testing.T) {
	// f1 is the same chart as e1; f2 differs in its rating, so it is another one.
	x := newSourceSetup(t, rvFile("f1", "One", goodLink, 5), rvFile("f2", "One", goodLink, 7))
	x.enable(t)
	got := x.search(t, "q=one&provider=all", 200)
	if want := []string{"enchor One", "rhythmverse One", "enchor One (2x Bass)"}; !slices.Equal(ids(got.Results), want) {
		t.Fatalf("merged: %v, want %v", ids(got.Results), want)
	}
	if got.ProviderID != "all" || len(got.Warnings) != 0 || got.Results[0].MatchKey == "" || *got.Results[1].Instruments[0].Intensity != 6 {
		t.Errorf("reply: %+v", got)
	}

	isolated := func(name, code string) {
		t.Helper()
		got := x.search(t, "q=one&provider=all", 200)
		if len(got.Results) != 2 || len(got.Warnings) != 1 || got.Warnings[0] != (warning{"rhythmverse", code}) {
			t.Errorf("%s: %v %+v", name, ids(got.Results), got.Warnings)
		}
	}
	for status, code := range map[int]string{403: "rhythmverse_unavailable", 500: "rhythmverse_unavailable", 429: "rhythmverse_busy"} {
		x.rvServe = func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }
		isolated(fmt.Sprint(status), code)
	}
	x.rvServe = func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done()
	}
	x.rv.Timeout = 100 * time.Millisecond
	isolated("timeout", "rhythmverse_timeout")
	x.rv.Client = &http.Client{Transport: panics{}}
	isolated("panic", "rhythmverse_unavailable")
	x.rv.Client = &http.Client{}

	// On its own, a failure is an error and a query it cannot run is a notice.
	x.rvServe = func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }
	x.search(t, "q=one&provider=rhythmverse", 502)
	for params, code := range map[string]string{"q=ab": "rhythmverse_keyword", "q=one&features=tap_notes": "rhythmverse_filters"} {
		got := x.search(t, params+"&provider=rhythmverse", 200)
		if len(got.Results) != 0 || len(got.Warnings) != 1 || got.Warnings[0].Code != code {
			t.Errorf("%s: %+v", params, got)
		}
	}
	// The primary source failing is still an error.
	x.enchorErr = errors.New("down")
	x.search(t, "q=one&provider=all", 502)
}

type panics struct{}

func (panics) RoundTrip(*http.Request) (*http.Response, error) { panic("boom") }

func TestManualAndStaleSongs(t *testing.T) {
	x := newSourceSetup(t, rvFile("f1", "Direct", goodLink, 5), rvFile("f2", "Manual", "https://mega.nz/file/x", 5))
	x.enable(t)
	found := x.search(t, "q=metallica&provider=rhythmverse", 200).Results
	direct, manual := found[0], found[1]
	if !direct.DirectDownload || manual.DirectDownload || manual.DownloadHost != "MEGA" || manual.ExternalURL != "https://mega.nz/file/x" {
		t.Fatalf("results: %+v", found)
	}
	song := func(id string) string {
		return `{"provider_id":"rhythmverse","provider_song_id":"` + id + `","title":"T"}`
	}
	wantError := func(path, id, code string) {
		t.Helper()
		got := decode[map[string]string](t, send(x.h, "POST", gameURL+path, "", song(id)), 422)
		if got["code"] != code {
			t.Errorf("%s: %v, want %s", path, got, code)
		}
	}
	wantError("downloads", manual.ProviderSongID, codeManual)
	wantError("downloads", "made-up", codeStale)
	wantError("requests", "made-up", codeStale)

	// A chart to fetch by hand cannot be asked for either: nobody could approve it.
	wantError("requests", manual.ProviderSongID, codeManual)
	user, token := newSession(t, x.store, "guest", db.RoleUser, time.Hour)
	refused := decode[map[string]string](t, send(x.bare, "POST", gameURL+"requests", token, song(manual.ProviderSongID)), 422)
	if refused["code"] != codeManual {
		t.Errorf("user request: %v", refused)
	}
	if kept, err := x.store.ListSongRequestsByGame(t.Context(), "clone-hero", "", 10); err != nil || len(kept) != 0 {
		t.Fatalf("stored: %+v %v", kept, err)
	}
	wantStatus(t, send(x.bare, "POST", gameURL+"requests", token, song(direct.ProviderSongID)), 201)

	// One that reaches the queue another way still cannot be approved.
	if err := x.store.CreateSongRequest(t.Context(), db.SongRequest{ID: "old", GameID: "clone-hero",
		ProviderID: "rhythmverse", ProviderSongID: manual.ProviderSongID, Title: "T", RequestedBy: user.ID}); err != nil {
		t.Fatal(err)
	}
	got := decode[map[string]string](t, send(x.h, "POST", gameURL+"requests/old/approve", "", ""), 422)
	if got["code"] != codeManual {
		t.Errorf("approve: %v", got)
	}

	batch := decode[batchReply](t, send(x.h, "POST", gameURL+"batch-downloads", "",
		`{"items":[`+song(direct.ProviderSongID)+`,`+song(manual.ProviderSongID)+`,`+song("made-up")+`]}`), 202)
	var outcome []string
	for _, r := range batch.Results {
		outcome = append(outcome, r.Status+" "+r.Reason)
	}
	if want := []string{"queued ", "skipped manual", "failed stale"}; !slices.Equal(outcome, want) {
		t.Errorf("batch: %q, want %q", outcome, want)
	}
}

func TestOwnedResultsPointAtTheLibrary(t *testing.T) {
	x := newSourceSetup(t, rvFile("f1", "One", goodLink, 7))
	x.enable(t)
	if err := x.store.IndexSongs(t.Context(), []db.Song{{GameID: "clone-hero", Title: "One", Artist: "Metallica", FilePath: "o.sng", FileType: "sng"}}); err != nil {
		t.Fatal(err)
	}
	got := x.search(t, "q=one&provider=all", 200).Results
	want := songIDs(t, x.store)
	for _, r := range got {
		owned := r.Title == "One"
		if (r.Owned == ownedSong) != owned || (r.LocalSongID != 0) != owned {
			t.Errorf("%s %s: %q %d %v", r.ProviderID, r.Title, r.Owned, r.LocalSongID, want)
		}
	}
}

func TestSpotifyImport(t *testing.T) {
	x := newSourceSetup(t, rvFile("f1", "One", goodLink, 7), rvFile("f9", "Another song", goodLink, 7))
	x.playlist = `<script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"state":{"data":{"entity":{"type":"playlist","name":"Mix","trackList":[` +
		`{"title":"One - 2018 Remaster","subtitle":"Metallica","duration":447000},{"title":"Owned (feat. X)","subtitle":"Band"}]}}}}}}</script>`
	if err := x.store.IndexSongs(t.Context(), []db.Song{{GameID: "clone-hero", Title: "Owned", Artist: "Band", FilePath: "o.sng", FileType: "sng"}}); err != nil {
		t.Fatal(err)
	}
	x.enable(t)
	const playlistURL = gameURL + "spotify/playlist"
	const link = `{"url":"https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M"}`
	_, user := newSession(t, x.store, "guest", db.RoleUser, time.Hour)
	wantStatus(t, send(x.bare, "POST", playlistURL, user, link), 403)
	wantStatus(t, send(x.bare, "POST", gameURL+"spotify/match", user, `{"title":"One","artists":["M"]}`), 403)
	if got := decode[map[string]string](t, send(x.h, "POST", playlistURL, "", `{"url":"https://evil.example/playlist/1"}`), 400); got["code"] != "spotify_url" {
		t.Errorf("another host: %v", got)
	}

	list := decode[struct {
		Title  string         `json:"title"`
		Tracks []spotifyTrack `json:"tracks"`
	}](t, send(x.h, "POST", playlistURL, "", link), 200)
	if list.Title != "Mix" || len(list.Tracks) != 2 || list.Tracks[0].InLibrary || !list.Tracks[1].InLibrary {
		t.Fatalf("playlist: %+v", list)
	}

	match := decode[searchReplyOfMatch](t, send(x.h, "POST", gameURL+"spotify/match", "",
		`{"title":"One - 2018 Remaster","artists":["Metallica"]}`), 200)
	// Only that song: the other record and the 2x Bass chart are not it.
	var titles []string
	for _, c := range match.Candidates {
		titles = append(titles, c.ProviderID+" "+c.Title)
	}
	if want := []string{"enchor One", "rhythmverse One"}; !slices.Equal(titles, want) || len(match.Warnings) != 0 {
		t.Fatalf("candidates: %v %+v", titles, match.Warnings)
	}
	if !slices.Equal(x.enchorAsked, []string{"One Metallica"}) {
		t.Errorf("enchor was asked: %q", x.enchorAsked)
	}
	for _, c := range match.Candidates {
		body := fmt.Sprintf(`{"items":[{"provider_id":%q,"provider_song_id":%q,"title":%q}]}`, c.ProviderID, c.ProviderSongID, c.Title)
		batch := decode[batchReply](t, send(x.h, "POST", gameURL+"batch-downloads", "", body), 202)
		if batch.Queued != 1 {
			t.Errorf("%s: %+v", c.ProviderID, batch)
		}
	}

	// A busy provider is told apart, so that the browser waits and tries again.
	x.enchorErr = providers.ErrSearchBusy
	wantStatus(t, send(x.h, "POST", gameURL+"spotify/match", "", `{"title":"One","artists":["Metallica"]}`), 429)
	x.enchorErr = nil
	wantStatus(t, send(x.h, "POST", gameURL+"spotify/match", "", `{"title":" ","artists":["M"]}`), 400)
	wantStatus(t, send(x.h, "POST", gameURL+"spotify/match", "", `{"title":"One","artists":[]}`), 400)

	x.playlist = `<html>changed</html>`
	if got := decode[map[string]string](t, send(x.h, "POST", playlistURL, "", link), 502); got["code"] != "spotify_format" {
		t.Errorf("broken page: %v", got)
	}
	x.playlist = `<script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"status":404}}}</script>`
	if got := decode[map[string]string](t, send(x.h, "POST", playlistURL, "", link), 404); got["code"] != "spotify_unavailable" {
		t.Errorf("private: %v", got)
	}
}

type searchReplyOfMatch struct {
	Candidates []searchResult `json:"candidates"`
	Warnings   []warning      `json:"warnings"`
}

func TestMatchSearchesOneAtATime(t *testing.T) {
	x := newSourceSetup(t)
	matchSpacing = 60 * time.Millisecond
	start := time.Now()
	for range 3 {
		wantStatus(t, send(x.h, "POST", gameURL+"spotify/match", "", `{"title":"One","artists":["Metallica"]}`), 200)
	}
	if took := time.Since(start); took < 2*matchSpacing {
		t.Errorf("three tracks took %v", took)
	}
}
