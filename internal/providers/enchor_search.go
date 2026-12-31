package providers

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Version 1 of the Chorus Encore API, which promises no breaking changes:
// https://docs.enchor.us/share/t5o47xcvg9/p/chorus-encore-api-mw9yIWymT0
const (
	enchorSearchPath   = "/v1/search"
	enchorAdvancedPath = "/v1/search/advanced" // field filters; takes no keyword
	enchorPerPage      = 25
)

// enchor.us names for the values of a SearchQuery.
var (
	enchorDrums    = map[string]string{"four_lane": "fourLane", "pro": "fourLanePro", "five_lane": "fiveLane"}
	enchorFeatures = map[string]string{
		"solo_sections": "hasSoloSections", "lyrics": "hasLyrics", "forced_notes": "hasForcedNotes",
		"tap_notes": "hasTapNotes", "open_notes": "hasOpenNotes", "video_background": "hasVideoBackground",
		"vocals": "hasVocals",
	}
	enchorSorts = map[string]string{
		"title": "name", "artist": "artist", "album": "album", "genre": "genre", "year": "year",
		"charter": "charter", "length": "length", "modified": "modifiedTime",
	}
)

// enchorRequest picks the endpoint and body for q, which must be trimmed. keyword
// is what SearchPage.Keyword reports.
func enchorRequest(q SearchQuery) (path string, body map[string]any, keyword string) {
	orNull := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	body = map[string]any{
		"page": max(q.Page, 1), "per_page": enchorPerPage,
		"source":     "api", // "website" and "bridge" are reserved for those
		"instrument": orNull(q.Instrument), "difficulty": orNull(q.Difficulty), "drumType": orNull(enchorDrums[q.Drums]),
	}
	if q.Instrument == "drums" {
		body["drumsReviewed"] = false // the default hides most drum charts
	}
	if q.Sort != "" {
		direction := "asc"
		if q.Descending {
			direction = "desc"
		}
		body["sort"] = map[string]string{"type": enchorSorts[q.Sort], "direction": direction}
	}
	if !q.needsFilters() {
		body["search"] = cmp.Or(q.Keyword, "*") // "*" is every chart
		return enchorSearchPath, body, ""
	}

	title := q.Title
	if q.Keyword != "" {
		if title.Value == "" {
			title, keyword = TextFilter{Value: q.Keyword}, "title"
		} else {
			keyword = "ignored"
		}
	}
	for field, f := range map[string]TextFilter{"name": title, "artist": q.Artist, "album": q.Album, "genre": q.Genre, "charter": q.Charter} {
		if f.Value != "" {
			body[field] = map[string]any{"value": f.Value, "exact": f.Exact, "exclude": false}
		}
	}
	for _, f := range q.Features {
		body[enchorFeatures[f]] = true
	}
	setIf(body, "minLength", q.MinLength)
	setIf(body, "maxLength", q.MaxLength)
	setIf(body, "minIntensity", q.MinIntensity)
	setIf(body, "maxIntensity", q.MaxIntensity)
	setIf(body, "minYear", q.MinYear)
	setIf(body, "maxYear", q.MaxYear)
	return enchorAdvancedPath, body, keyword
}

func setIf[T any](body map[string]any, key string, value *T) {
	if value != nil {
		body[key] = *value
	}
}

// Search returns one page of results; an empty query returns none.
func (e *EnchorProvider) Search(ctx context.Context, q SearchQuery) (SearchPage, error) {
	if q = q.Trimmed(); q.Empty() {
		return SearchPage{}, nil
	}
	path, body, keyword := enchorRequest(q)
	payload, err := json.Marshal(body)
	if err != nil {
		return SearchPage{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.SearchBaseURL+path, bytes.NewReader(payload))
	if err != nil {
		return SearchPage{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := e.Client.Do(req)
	if err != nil {
		return SearchPage{}, searchError(err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK, http.StatusCreated: // the live API answers 201
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return SearchPage{}, fmt.Errorf("enchor search: %w: %s", ErrSearchBusy, res.Status)
	case http.StatusGatewayTimeout:
		return SearchPage{}, fmt.Errorf("enchor search: %w: %s", ErrSearchTimeout, res.Status)
	default:
		// A 400 lists the fields it rejected, which the log should show.
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 1<<10))
		return SearchPage{}, fmt.Errorf("enchor search: %s: %s", res.Status, detail)
	}
	var out struct {
		Found int          `json:"found"` // groups of charts, which pages count
		Data  []enchorSong `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(&out); err != nil {
		return SearchPage{}, searchError(err)
	}
	page := SearchPage{
		Results: make([]SearchResult, 0, len(out.Data)),
		HasMore: len(out.Data) > 0 && max(q.Page, 1)*enchorPerPage < out.Found,
		Keyword: keyword,
	}
	for _, s := range out.Data {
		page.Results = append(page.Results, e.result(s))
	}
	return page, nil
}

// searchError marks our own deadline as the provider being too slow.
func searchError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("enchor search: %w: %w", ErrSearchTimeout, err)
	}
	return fmt.Errorf("enchor search: %w", err)
}
