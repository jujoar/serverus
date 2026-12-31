package server

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/providers"
)

// spyProvider records the query it was given and answers as told.
type spyProvider struct {
	fakeProvider
	got   *providers.SearchQuery
	calls *int
	page  providers.SearchPage
	err   error
}

func (p spyProvider) Search(_ context.Context, q providers.SearchQuery) (providers.SearchPage, error) {
	*p.got, *p.calls = q, *p.calls+1
	return p.page, p.err
}

func setupSearch(t *testing.T, p spyProvider) (http.Handler, *providers.SearchQuery, *int) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	p.got, p.calls = new(providers.SearchQuery), new(int)
	registry := providers.NewRegistry()
	registry.Register(p)
	cfg := &config.Config{Mode: config.ModeServer, Server: &config.ServerConfig{SongsDirs: map[string]string{"clone-hero": t.TempDir()}}}
	return asAdmin(t, store, New(cfg, store, WithDownloads(registry, nil))), p.got, p.calls
}

type searchResponse struct {
	GameID     string                   `json:"game_id"`
	ProviderID string                   `json:"provider_id"`
	Results    []providers.SearchResult `json:"results"`
	Page       int                      `json:"page"`
	HasMore    bool                     `json:"has_more"`
	Keyword    string                   `json:"keyword"`
}

func TestSearch(t *testing.T) {
	h, _ := setupQueue(t)
	for params, page := range map[string]int{"q=abc": 1, "q=abc&page=x": 1, "q=abc&page=3&provider=fake": 3} {
		got := decode[searchResponse](t, request(h, "GET", gameURL+"search?"+params), 200)
		if got.GameID != "clone-hero" || got.ProviderID != "fake" || len(got.Results) != 1 || got.Page != page ||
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

func TestSearchFilterParameters(t *testing.T) {
	h, got, _ := setupSearch(t, spyProvider{page: providers.SearchPage{HasMore: true, Keyword: "title"}})
	params := "q=+fire+&page=2&title=+One+&title_exact=true&artist=A&album=B&genre=C&charter=D&charter_exact=false" +
		"&instrument=drums&difficulty=hard&drums=pro&features=lyrics,video_background" +
		"&min_length=1.5&max_length=4&min_intensity=0&max_intensity=6&min_year=1990&max_year=1999&sort=length&order=desc"
	res := decode[searchResponse](t, request(h, "GET", gameURL+"search?"+params), 200)
	if res.Page != 2 || !res.HasMore || res.Keyword != "title" || res.Results == nil {
		t.Errorf("response: %+v", res)
	}
	want := providers.SearchQuery{
		Keyword: "fire", Page: 2,
		Title: providers.TextFilter{Value: "One", Exact: true}, Artist: providers.TextFilter{Value: "A"},
		Album: providers.TextFilter{Value: "B"}, Genre: providers.TextFilter{Value: "C"}, Charter: providers.TextFilter{Value: "D"},
		Instrument: "drums", Difficulty: "hard", Drums: "pro", Features: []string{"lyrics", "video_background"},
		MinLength: new(1.5), MaxLength: new(4.0), MinIntensity: new(0), MaxIntensity: new(6),
		MinYear: new(1990), MaxYear: new(1999), Sort: "length", Descending: true,
	}
	if !reflect.DeepEqual(*got, want) {
		t.Errorf("query = %+v", *got)
	}

	// Filters alone are a search; empty ones are not filters.
	decode[searchResponse](t, request(h, "GET", gameURL+"search?features=lyrics&artist=&min_year="), 200)
	if got.Keyword != "" || got.Artist.Value != "" || got.MinYear != nil || len(got.Features) != 1 {
		t.Errorf("filters only: %+v", *got)
	}
}

func TestSearchRejectsBadParameters(t *testing.T) {
	h, _, calls := setupSearch(t, spyProvider{})
	for _, params := range []string{
		"artist=+", "title_exact=true", "order=desc", // nothing to search for
		"q=a&instrument=vocals", "q=a&instrument=banjo", "q=a&difficulty=insane", "q=a&sort=random", "q=a&order=up",
		"q=a&drums=pro", "q=a&instrument=drums&drums=six", "q=a&features=lyrics,unknown", "q=a&title_exact=maybe",
		"q=a&min_length=x", "q=a&min_length=NaN", "q=a&max_length=Inf", "q=a&min_intensity=1.5", "q=a&min_year=-1",
		"q=a&min_length=5&max_length=2", "q=a&min_intensity=4&max_intensity=1", "q=a&min_year=2000&max_year=1999",
		"artist=" + strings.Repeat("a", 201), "q=" + strings.Repeat("a", 1001),
	} {
		wantError(t, h, "GET", gameURL+"search?"+params, 400)
	}
	if *calls != 0 {
		t.Errorf("the provider was called %d times", *calls)
	}
}

func TestSearchProviderErrors(t *testing.T) {
	for want, err := range map[int]error{
		429: fmt.Errorf("x: %w", providers.ErrSearchBusy),
		504: fmt.Errorf("x: %w", providers.ErrSearchTimeout),
		502: fmt.Errorf("boom"),
	} {
		h, _, _ := setupSearch(t, spyProvider{err: err})
		wantError(t, h, "GET", gameURL+"search?q=a", want)
	}
}
