package providers

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// TextFilter matches one metadata field.
type TextFilter struct {
	Value string
	Exact bool // the whole field, ignoring case; otherwise anywhere in it
}

// SearchQuery is a keyword and optional filters. Zero values filter nothing.
type SearchQuery struct {
	Keyword string
	Page    int // from 1

	Title, Artist, Album, Genre, Charter TextFilter

	Instrument string   // an Instrument name
	Difficulty string   // "expert", "hard", "medium" or "easy"
	Drums      string   // "four_lane", "pro" or "five_lane"; only with drums
	Features   []string // all required; the Features JSON names, and "vocals"

	MinLength, MaxLength       *float64 // minutes
	MinIntensity, MaxIntensity *int     // of Instrument, or else of any
	MinYear, MaxYear           *int

	Sort       string // "" ranks by best match
	Descending bool
}

// SearchPage is one page of results.
type SearchPage struct {
	Results []SearchResult
	HasMore bool
	// Keyword says what the keyword was matched against when the filters limit
	// it: "title", or "ignored" as Title was set too. Empty means all fields.
	Keyword string
}

// Errors that a user can act on, unlike other provider failures.
var (
	ErrSearchBusy    = errors.New("the provider is busy")
	ErrSearchTimeout = errors.New("the search took too long")
	// A provider that cannot run a query as asked, rather than a failure.
	ErrNeedsKeyword       = errors.New("this provider needs a search word of 3 characters or more")
	ErrUnsupportedFilters = errors.New("this provider cannot filter by drum type or chart features")
)

// Why a song cannot be downloaded, told by a Checker.
var (
	ErrManualDownload = errors.New("this chart has to be downloaded by hand")
	ErrStaleSong      = errors.New("the search result has expired, search again")
)

// Checker is a provider that can tell from an ID alone whether it can download
// it: ErrStaleSong for one it did not issue, ErrManualDownload for one that only
// a person can fetch.
type Checker interface {
	Check(providerSongID string) error
}

const (
	maxKeywordLength = 1000
	maxFilterLength  = 200
)

func (q *SearchQuery) textFilters() []*TextFilter {
	return []*TextFilter{&q.Title, &q.Artist, &q.Album, &q.Genre, &q.Charter}
}

// Trimmed returns q without surrounding spaces in the keyword and text filters.
func (q SearchQuery) Trimmed() SearchQuery {
	q.Keyword = strings.TrimSpace(q.Keyword)
	for _, f := range q.textFilters() {
		f.Value = strings.TrimSpace(f.Value)
	}
	return q
}

// needsFilters reports whether q uses what a plain keyword search cannot.
func (q SearchQuery) needsFilters() bool {
	for _, f := range q.textFilters() {
		if f.Value != "" {
			return true
		}
	}
	return len(q.Features) > 0 || q.MinLength != nil || q.MaxLength != nil ||
		q.MinIntensity != nil || q.MaxIntensity != nil || q.MinYear != nil || q.MaxYear != nil
}

// Empty reports whether there is nothing to search for, filter or order by.
func (q SearchQuery) Empty() bool {
	q = q.Trimmed()
	return q.Keyword == "" && q.Instrument == "" && q.Difficulty == "" && q.Drums == "" &&
		q.Sort == "" && !q.needsFilters()
}

// Validate rejects values that no provider would understand.
func (q SearchQuery) Validate() error {
	if utf8.RuneCountInString(q.Keyword) > maxKeywordLength {
		return errors.New("q is too long")
	}
	for _, f := range q.textFilters() {
		if utf8.RuneCountInString(f.Value) > maxFilterLength {
			return errors.New("a text filter is too long")
		}
	}
	switch {
	// Vocals is charted without difficulties; filter it as a feature.
	case q.Instrument != "" && (q.Instrument == "vocals" || !slices.Contains(instrumentOrder, q.Instrument)):
		return errors.New("unknown instrument")
	case q.Difficulty != "" && !slices.Contains(difficultyOrder, q.Difficulty):
		return errors.New("unknown difficulty")
	case q.Drums != "" && (enchorDrums[q.Drums] == "" || q.Instrument != "drums"):
		return errors.New("drums must be four_lane, pro or five_lane, with instrument=drums")
	case q.Sort != "" && enchorSorts[q.Sort] == "":
		return errors.New("unknown sort")
	}
	for _, f := range q.Features {
		if enchorFeatures[f] == "" {
			return fmt.Errorf("unknown feature %q", f)
		}
	}
	if err := checkRange("length", q.MinLength, q.MaxLength); err != nil {
		return err
	}
	if err := checkRange("intensity", q.MinIntensity, q.MaxIntensity); err != nil {
		return err
	}
	return checkRange("year", q.MinYear, q.MaxYear)
}

func checkRange[T int | float64](name string, low, high *T) error {
	if (low != nil && *low < 0) || (high != nil && *high < 0) {
		return fmt.Errorf("%s cannot be negative", name)
	}
	if low != nil && high != nil && *low > *high {
		return fmt.Errorf("min_%s is above max_%s", name, name)
	}
	return nil
}
