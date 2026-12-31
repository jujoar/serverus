package providers

import (
	"slices"
	"strconv"
	"strings"
)

// matches applies the filters of q to a result, as RhythmVerse has none. sent is
// what it searched for. A trait that is not told does not match.
func matches(q SearchQuery, sent string, r SearchResult) bool {
	contains := func(field, part string) bool { return strings.Contains(strings.ToLower(field), strings.ToLower(part)) }
	// A keyword too short to send is looked for here.
	if q.Keyword != "" && q.Keyword != sent &&
		!contains(r.Title, q.Keyword) && !contains(r.Artist, q.Keyword) && !contains(r.Album, q.Keyword) {
		return false
	}
	fields := []string{r.Title, r.Artist, r.Album, r.Genre, r.Charter}
	for i, f := range q.textFilters() {
		if f.Value != "" && (f.Exact && !strings.EqualFold(fields[i], f.Value) || !f.Exact && !contains(fields[i], f.Value)) {
			return false
		}
	}
	has := func(in Instrument, difficulty string) bool {
		return difficulty == "" || slices.ContainsFunc(in.Tracks, func(t Track) bool { return t.Difficulty == difficulty })
	}
	rated := func(in Instrument) bool {
		if q.MinIntensity == nil && q.MaxIntensity == nil {
			return true
		}
		return in.Intensity != nil && within(float64(*in.Intensity), q.MinIntensity, q.MaxIntensity)
	}
	asked := func(in Instrument) bool {
		return (q.Instrument == "" || in.Name == q.Instrument) && has(in, q.Difficulty) && rated(in)
	}
	if (q.Instrument != "" || q.Difficulty != "" || q.MinIntensity != nil || q.MaxIntensity != nil) &&
		!slices.ContainsFunc(r.Instruments, asked) {
		return false
	}
	if slices.Contains(q.Features, "vocals") &&
		!slices.ContainsFunc(r.Instruments, func(in Instrument) bool { return in.Name == "vocals" }) {
		return false
	}
	if (q.MinLength != nil || q.MaxLength != nil) &&
		(r.DurationMS == 0 || !within(float64(r.DurationMS)/60000, q.MinLength, q.MaxLength)) {
		return false
	}
	if q.MinYear != nil || q.MaxYear != nil {
		year, err := strconv.Atoi(r.Year)
		return err == nil && within(float64(year), q.MinYear, q.MaxYear)
	}
	return true
}

func within[T int | float64](value float64, low, high *T) bool {
	return (low == nil || value >= float64(*low)) && (high == nil || value <= float64(*high))
}
