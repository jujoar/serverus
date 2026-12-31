package doctor

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Why the songs of a group count as duplicates.
const (
	SameNotes = "same_notes" // identical charts, whatever their names
	SameName  = "same_name"  // the same artist and title
)

// Group is the copies of one song, the one to keep first.
type Group struct {
	Reasons []string `json:"reasons"`
	Copies  []Song   `json:"copies"`
}

// How a chart for two bass pedals is told apart, in a title or a file name.
var twoPedals = regexp.MustCompile(`(?i)\b2\s*[x×](\s*(bass|kick))?(\s*pedals?)?\b` +
	`|[(\[]\s*(double\s*(bass|kick)(\s*pedals?)?|expert\+)\s*[)\]]`)

// fold keeps what tells one name from another: letters and digits, without case.
func fold(s string) string {
	s = strings.ReplaceAll(s, "&", "and")
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// nameKey is equal for songs of the same artist and title, a chart for two bass
// pedals apart from the others. It is "" without both.
func nameKey(artist, title, fileName string) string {
	double := twoPedals.MatchString(title) || twoPedals.MatchString(fileName)
	plain := fold(twoPedals.ReplaceAllString(title, ""))
	if plain == "" {
		plain = fold(title)
	}
	if fold(artist) == "" || plain == "" {
		return ""
	}
	key := fold(artist) + "\x00" + plain
	if double {
		key += "\x002x"
	}
	return key
}

// duplicates groups the songs that share their notes or their name, directly or
// through another one.
func duplicates(songs []Song) []Group {
	parent := make([]int, len(songs))
	find := func(i int) int {
		for parent[i] != i {
			parent[i], i = parent[parent[i]], parent[i]
		}
		return i
	}
	first := map[string]int{} // the first song of each key
	for i, s := range songs {
		parent[i] = i
		for _, key := range []string{"n" + s.Notes, "k" + s.nameKey} {
			if len(key) == 1 {
				continue
			}
			if j, ok := first[key]; ok {
				parent[find(i)] = find(j)
			} else {
				first[key] = i
			}
		}
	}
	copies := map[int][]Song{}
	for i, s := range songs {
		copies[find(i)] = append(copies[find(i)], s)
	}
	groups := []Group{}
	for _, list := range copies {
		if len(list) < 2 {
			continue
		}
		slices.SortFunc(list, better)
		list[0].Recommended = true
		groups = append(groups, Group{Reasons: shared(list), Copies: list})
	}
	slices.SortFunc(groups, func(a, b Group) int {
		x, y := a.Copies[0], b.Copies[0]
		return cmp.Or(strings.Compare(strings.ToLower(x.Title), strings.ToLower(y.Title)), strings.Compare(x.Path, y.Path))
	})
	return groups
}

func shared(list []Song) (reasons []string) {
	repeats := func(key func(Song) string) bool {
		seen := map[string]bool{}
		return slices.ContainsFunc(list, func(s Song) bool {
			k := key(s)
			again := k != "" && seen[k]
			seen[k] = true
			return again
		})
	}
	if repeats(func(s Song) string { return s.Notes }) {
		reasons = append(reasons, SameNotes)
	}
	if repeats(func(s Song) string { return s.nameKey }) {
		reasons = append(reasons, SameName)
	}
	return reasons
}

// Names that say a folder is a second copy.
var copyMarks = regexp.MustCompile(`(?i)\b(copy|copia|copie|cópia|duplicate|backup|old)\b|コピー|\(\d\)(\.sng)?$`)

func flag(b bool) int {
	if b {
		return 1
	}
	return 0
}

// better orders the copies of a song: not broken, then more instruments and
// difficulties, then more extras, then the cleaner and shorter path.
func better(a, b Song) int {
	difficulties := func(s Song) (n int) {
		for _, t := range s.Tracks {
			n += len(t.Difficulties)
		}
		return n
	}
	extras := func(s Song) int {
		n := flag(s.Art) + flag(s.Video) + flag(s.Lyrics)
		if s.Stems > 1 {
			n += s.Stems
		}
		return n
	}
	return cmp.Or(
		cmp.Compare(flag(len(a.Reasons) > 0), flag(len(b.Reasons) > 0)),
		cmp.Compare(len(b.Tracks), len(a.Tracks)),
		cmp.Compare(difficulties(b), difficulties(a)),
		cmp.Compare(extras(b), extras(a)),
		cmp.Compare(flag(copyMarks.MatchString(a.Path)), flag(copyMarks.MatchString(b.Path))),
		cmp.Compare(strings.Count(a.Path, "/"), strings.Count(b.Path, "/")),
		cmp.Compare(len(a.Path), len(b.Path)),
		strings.Compare(a.Path, b.Path),
	)
}
