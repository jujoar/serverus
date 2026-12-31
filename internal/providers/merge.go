package providers

import (
	"cmp"
	"time"
)

// Merge joins the results of two providers and leaves out those of the second
// that equal one of the first; see MatchKey. Both keep their own order: with a
// sort they are woven by it, else they take turns.
func Merge(first, second []SearchResult, sort string, descending bool) []SearchResult {
	keys := map[string]bool{}
	for i := range first {
		first[i].MatchKey = MatchKey(first[i])
		keys[first[i].MatchKey] = true
	}
	var rest []SearchResult
	for _, r := range second {
		if r.MatchKey = MatchKey(r); r.MatchKey == "" || !keys[r.MatchKey] {
			rest = append(rest, r)
		}
	}

	out := make([]SearchResult, 0, len(first)+len(rest))
	i, j := 0, 0
	for i < len(first) && j < len(rest) {
		takeSecond := j < i // taking turns
		if order := sortOrder[sort]; order != nil {
			if descending {
				takeSecond = order(rest[j], first[i]) > 0
			} else {
				takeSecond = order(rest[j], first[i]) < 0
			}
		}
		if takeSecond {
			out, j = append(out, rest[j]), j+1
		} else {
			out, i = append(out, first[i]), i+1
		}
	}
	return append(append(out, first[i:]...), rest[j:]...)
}

var sortOrder = map[string]func(a, b SearchResult) int{
	"title":  func(a, b SearchResult) int { return cmp.Compare(Fold(a.Title), Fold(b.Title)) },
	"artist": func(a, b SearchResult) int { return cmp.Compare(Fold(a.Artist), Fold(b.Artist)) },
	"length": func(a, b SearchResult) int { return cmp.Compare(a.DurationMS, b.DurationMS) },
	"modified": func(a, b SearchResult) int {
		x, _ := time.Parse(time.RFC3339, a.ModifiedAt) // zero if unknown
		y, _ := time.Parse(time.RFC3339, b.ModifiedAt)
		return x.Compare(y)
	},
}
