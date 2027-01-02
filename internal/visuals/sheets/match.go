package sheets

import (
	"slices"
	"strings"

	"serverus/internal/providers"
)

// Song is a library song a timecode may be of.
type Song struct {
	ID                     int64
	Title, Artist, Charter string
	Folder                 bool // not a packed .sng, which takes no video
}

// Library finds the songs of timecodes.
type Library struct{ byKey map[string][]Song }

func songKey(title, artist string) string {
	return providers.Fold(title) + "\x00" + providers.Fold(artist)
}

// NewLibrary indexes songs by normalized artist and title.
func NewLibrary(songs []Song) Library {
	l := Library{byKey: map[string][]Song{}}
	for _, s := range songs {
		key := songKey(s.Title, s.Artist)
		l.byKey[key] = append(l.byKey[key], s)
	}
	return l
}

// SameCharter reports whether two charter credits name the same person: equal,
// or one of them as whole words inside the other, as in "A & B".
func SameCharter(a, b string) bool {
	a, b = providers.Fold(a), providers.Fold(b)
	if a == "" || b == "" {
		return false
	}
	within := func(short, long string) bool { return strings.Contains(" "+long+" ", " "+short+" ") }
	return within(a, b) || within(b, a)
}

// Find returns the song of an artist and title. Of several copies, the one whose
// charter the sheet names comes first, then a folder song. charter reports such
// a match.
func (l Library) Find(artist, title, charterName string) (song Song, charter, ok bool) {
	if artist == "" || title == "" {
		return Song{}, false, false
	}
	found := l.byKey[songKey(title, artist)]
	if len(found) == 0 {
		return Song{}, false, false
	}
	rank := func(s Song) (n int) {
		if SameCharter(s.Charter, charterName) {
			n += 2
		}
		if s.Folder {
			n++
		}
		return n
	}
	song = slices.MaxFunc(found, func(a, b Song) int { return rank(a) - rank(b) })
	return song, SameCharter(song.Charter, charterName), true
}
