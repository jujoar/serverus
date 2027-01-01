package server

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"serverus/internal/providers"
)

const (
	maxCandidates   = 10
	maxTrackText    = 500
	maxTrackArtists = 30
)

// matchSpacing keeps a playlist from hammering the providers: one track is
// searched at a time, server-wide, and no sooner than this after the last one.
// Tests shorten it.
var matchSpacing = 750 * time.Millisecond

// takeTurn waits to be the only match search, and returns how to hand over.
func (s *server) takeTurn(ctx context.Context) (func(), error) {
	select {
	case s.matchTurn <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	done := func() {
		s.lastMatch = time.Now() // guarded by holding the turn
		<-s.matchTurn
	}
	select {
	case <-time.After(time.Until(s.lastMatch.Add(matchSpacing))):
		return done, nil
	case <-ctx.Done():
		<-s.matchTurn
		return nil, ctx.Err()
	}
}

// spotifyMatch handles POST /api/games/{gameId}/spotify/match: the charts that
// the enabled providers have of one track.
func (s *server) spotifyMatch(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	var req struct {
		Title   string   `json:"title"`
		Artists []string `json:"artists"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || utf8.RuneCountInString(req.Title) > maxTrackText ||
		len(req.Artists) == 0 || len(req.Artists) > maxTrackArtists ||
		utf8.RuneCountInString(strings.Join(req.Artists, "")) > maxTrackText {
		writeError(w, http.StatusBadRequest, "title and artists are required")
		return
	}
	primary, others := s.optionalSources(gameID)
	if primary == nil {
		writeError(w, http.StatusServiceUnavailable, "providers unavailable")
		return
	}
	done, err := s.takeTurn(r.Context())
	if err != nil {
		return // the client has gone
	}
	defer done()

	found, warnings, err := s.matchTrack(r.Context(), primary, others, req.Title, req.Artists)
	if err != nil {
		s.searchFailed(w, gameID, primary.ProviderID(), err)
		return
	}
	s.seen.add(found)
	candidates, err := s.markOwned(r.Context(), gameID, found)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"candidates": candidates, "warnings": warnings})
}

// matchTrack searches every source for a track and keeps the charts of that
// song: those that can be downloaded first.
func (s *server) matchTrack(ctx context.Context, primary providers.SongProvider, others []providers.SongProvider,
	title string, artists []string) ([]providers.SearchResult, []warning, error) {
	clean := providers.CleanTitle(title)
	// Each source gets the query it answers best: enchor.us matches words across
	// fields, while RhythmVerse needs them in one.
	answers := make([]<-chan sourceAnswer, len(others))
	for i, p := range others {
		keyword := clean
		if utf8.RuneCountInString(keyword) < 3 {
			keyword = artists[0]
		}
		answers[i] = s.ask(ctx, p, providers.SearchQuery{Keyword: keyword, Page: 1})
	}
	page, err := primary.Search(ctx, providers.SearchQuery{Keyword: clean + " " + artists[0], Page: 1})
	if err != nil {
		return nil, nil, err
	}
	same := func(results []providers.SearchResult) []providers.SearchResult {
		return slices.DeleteFunc(results, func(r providers.SearchResult) bool { return !sameSong(r, title, artists) })
	}
	found, warnings := same(page.Results), []warning{}
	for i, p := range others {
		a := <-answers[i]
		if a.err != nil {
			if !errors.Is(a.err, providers.ErrNeedsKeyword) {
				s.logger.Warn("provider search failed", "provider_id", p.ProviderID(), "err", a.err)
				warnings = append(warnings, warning{p.ProviderID(), warningCode(p.ProviderID(), a.err)})
			}
			continue
		}
		found = providers.Merge(found, same(a.page.Results), "", false)
	}
	slices.SortStableFunc(found, func(a, b providers.SearchResult) int {
		return cmp.Compare(manualRank(a), manualRank(b))
	})
	return found[:min(len(found), maxCandidates)], warnings, nil
}

func manualRank(r providers.SearchResult) int {
	if r.DirectDownload {
		return 0
	}
	return 1
}
