package server

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"serverus/internal/providers"
)

// search handles GET /api/games/{gameId}/search: a keyword (q), filters, or both.
func (s *server) search(w http.ResponseWriter, r *http.Request) {
	gameID, ok := s.queueGame(w, r)
	if !ok {
		return
	}
	params := r.URL.Query()
	query, err := parseSearch(params)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if query.Empty() {
		writeError(w, http.StatusBadRequest, "q or a filter is required")
		return
	}
	p, ok := s.provider(w, gameID, params.Get("provider"))
	if !ok {
		return
	}
	page, err := p.Search(r.Context(), query)
	if err != nil {
		s.logger.Error("provider search failed", "game_id", gameID, "provider_id", p.ProviderID(), "err", err)
		switch {
		case errors.Is(err, providers.ErrSearchBusy):
			writeError(w, http.StatusTooManyRequests, "the provider is busy, try again in a moment")
		case errors.Is(err, providers.ErrSearchTimeout):
			writeError(w, http.StatusGatewayTimeout, "the search took too long, narrow the filters")
		default:
			writeError(w, http.StatusBadGateway, "provider search failed")
		}
		return
	}
	results, err := s.markOwned(r.Context(), gameID, p.ProviderID(), page.Results)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"game_id": gameID, "provider_id": p.ProviderID(), "results": results,
		"page": query.Page, "has_more": page.HasMore, "keyword": page.Keyword,
	})
}

// parseSearch reads and validates the search parameters. Empty ones filter
// nothing, and a bad page is the first one.
func parseSearch(v url.Values) (providers.SearchQuery, error) {
	var errs []error
	flag := func(name string) bool {
		on, err := optional(v, name, strconv.ParseBool)
		errs = append(errs, err)
		return on != nil && *on
	}
	text := func(name string) providers.TextFilter {
		return providers.TextFilter{Value: v.Get(name), Exact: flag(name + "_exact")}
	}
	number := func(name string) *float64 {
		n, err := optional(v, name, finite)
		errs = append(errs, err)
		return n
	}
	whole := func(name string) *int {
		n, err := optional(v, name, strconv.Atoi)
		errs = append(errs, err)
		return n
	}

	page, err := strconv.Atoi(v.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	q := providers.SearchQuery{
		Keyword: v.Get("q"), Page: page,
		Title: text("title"), Artist: text("artist"), Album: text("album"), Genre: text("genre"), Charter: text("charter"),
		Instrument: v.Get("instrument"), Difficulty: v.Get("difficulty"), Drums: v.Get("drums"),
		MinLength: number("min_length"), MaxLength: number("max_length"),
		MinIntensity: whole("min_intensity"), MaxIntensity: whole("max_intensity"),
		MinYear: whole("min_year"), MaxYear: whole("max_year"),
		Sort: v.Get("sort"),
	}
	if f := v.Get("features"); f != "" {
		q.Features = strings.Split(f, ",")
	}
	switch v.Get("order") {
	case "", "asc":
	case "desc":
		q.Descending = true
	default:
		errs = append(errs, errors.New("order must be asc or desc"))
	}
	if err := errors.Join(errs...); err != nil {
		return q, err
	}
	q = q.Trimmed()
	return q, q.Validate()
}

// optional parses the parameter name, or returns nil if it is empty.
func optional[T any](v url.Values, name string, parse func(string) (T, error)) (*T, error) {
	raw := strings.TrimSpace(v.Get(name))
	if raw == "" {
		return nil, nil
	}
	value, err := parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid %s", name)
	}
	return &value, nil
}

func finite(s string) (float64, error) {
	n, err := strconv.ParseFloat(s, 64)
	if err == nil && (math.IsNaN(n) || math.IsInf(n, 0)) {
		err = errors.New("not a finite number")
	}
	return n, err
}
