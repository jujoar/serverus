package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"

	"serverus/internal/providers"
)

// allProviders is the provider parameter that searches every enabled one.
const allProviders = "all"

// warning says why a source's results are missing, without failing the search.
type warning struct {
	ProviderID string `json:"provider_id"`
	Code       string `json:"code"` // worded by the UI
}

// warningCode names what went wrong with an optional source.
func warningCode(providerID string, err error) string {
	problem := "unavailable"
	switch {
	case errors.Is(err, providers.ErrNeedsKeyword):
		problem = "keyword"
	case errors.Is(err, providers.ErrUnsupportedFilters):
		problem = "filters"
	case errors.Is(err, providers.ErrSearchTimeout):
		problem = "timeout"
	case errors.Is(err, providers.ErrSearchBusy):
		problem = "busy"
	}
	return providerID + "_" + problem
}

// asked reports whether err is about the query rather than the source.
func asked(err error) bool {
	return errors.Is(err, providers.ErrNeedsKeyword) || errors.Is(err, providers.ErrUnsupportedFilters)
}

// optionalSources are the enabled providers besides the first, which is primary.
func (s *server) optionalSources(gameID string) (primary providers.SongProvider, others []providers.SongProvider) {
	if s.registry == nil {
		return nil, nil
	}
	for i, p := range s.registry.List(gameID) {
		if i == 0 {
			primary = p
		} else if s.enabled(p) {
			others = append(others, p)
		}
	}
	return primary, others
}

type sourceAnswer struct {
	page providers.SearchPage
	err  error
}

// ask searches p apart from the request's goroutine, whose panic handler does
// not reach here.
func (s *server) ask(ctx context.Context, p providers.SongProvider, q providers.SearchQuery) <-chan sourceAnswer {
	out := make(chan sourceAnswer, 1)
	go func() {
		defer func() {
			if v := recover(); v != nil {
				s.logger.Error("provider search panicked", "provider_id", p.ProviderID(), "panic", v, "stack", string(debug.Stack()))
				out <- sourceAnswer{err: fmt.Errorf("panic: %v", v)}
			}
		}()
		page, err := p.Search(ctx, q)
		out <- sourceAnswer{page, err}
	}()
	return out
}

// searchSources searches primary and, at the same time, others. Only a failure
// of primary is an error: those of the rest become warnings.
func (s *server) searchSources(ctx context.Context, primary providers.SongProvider, others []providers.SongProvider,
	q providers.SearchQuery) (providers.SearchPage, []warning, error) {
	answers := make([]<-chan sourceAnswer, len(others))
	for i, p := range others {
		answers[i] = s.ask(ctx, p, q)
	}
	page, err := primary.Search(ctx, q)
	if err != nil {
		return page, nil, err
	}
	warnings := []warning{}
	for i, p := range others {
		a := <-answers[i]
		if a.err != nil {
			if !asked(a.err) {
				s.logger.Warn("provider search failed", "provider_id", p.ProviderID(), "err", a.err)
			}
			warnings = append(warnings, warning{p.ProviderID(), warningCode(p.ProviderID(), a.err)})
			continue
		}
		page.Results = providers.Merge(page.Results, a.page.Results, q.Sort, q.Descending)
		page.HasMore = page.HasMore || a.page.HasMore
	}
	return page, warnings, nil
}

// searchFailed writes the error response for the failure of the only source, or
// of the primary one.
func (s *server) searchFailed(w http.ResponseWriter, gameID, providerID string, err error) {
	s.logger.Error("provider search failed", "game_id", gameID, "provider_id", providerID, "err", err)
	status, message := http.StatusBadGateway, "provider search failed"
	switch {
	case errors.Is(err, providers.ErrSearchBusy):
		status, message = http.StatusTooManyRequests, "the provider is busy, try again in a moment"
	case errors.Is(err, providers.ErrSearchTimeout):
		status, message = http.StatusGatewayTimeout, "the search took too long, narrow the filters"
	}
	if providerID == providers.RhythmVerseID {
		writeErrorCode(w, status, warningCode(providerID, err), message)
		return
	}
	writeError(w, status, message)
}
