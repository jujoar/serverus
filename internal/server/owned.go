package server

import (
	"context"
	"strings"
	"unicode"

	"serverus/internal/providers"
	"serverus/internal/sngmeta"
)

// How a search result relates to the library.
const (
	ownedExact = "exact" // this very chart was downloaded here
	ownedSong  = "song"  // the library has the song, perhaps another chart of it
)

type searchResult struct {
	providers.SearchResult
	Owned string `json:"owned"` // ownedExact, ownedSong or ""
}

var apostrophes = strings.NewReplacer("'", "", "’", "", "`", "")

// fold reduces a name to its lowercased words. Marks in brackets stay words, so
// that a "2x Bass" chart is not taken for the plain one.
func fold(name string) string {
	name = strings.ToLower(strings.TrimSpace(sngmeta.StripTags(name)))
	words := strings.FieldsFunc(apostrophes.Replace(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	})
	if len(words) == 0 { // a title such as "?" is all there is
		return name
	}
	return strings.Join(words, " ")
}

func songKey(title, artist string) string { return fold(title) + "\x00" + fold(artist) }

// markOwned compares results with the library, and with what was downloaded
// from this provider.
func (s *server) markOwned(ctx context.Context, gameID, providerID string, results []providers.SearchResult) ([]searchResult, error) {
	out := make([]searchResult, len(results))
	for i, r := range results {
		out[i].SearchResult = r
	}
	if len(out) == 0 {
		return out, nil
	}
	songs, err := s.store.ListSongsByGame(ctx, gameID)
	if err != nil {
		return nil, err
	}
	inLibrary := make(map[string]bool, len(songs))
	for _, song := range songs {
		inLibrary[songKey(song.Title, song.Artist)] = true
	}
	downloads, err := s.store.CompletedDownloads(ctx, gameID, providerID)
	if err != nil {
		return nil, err
	}
	// A download whose song has since been deleted no longer counts.
	downloaded := map[string]bool{}
	for _, d := range downloads {
		if inLibrary[songKey(d.Title, d.Artist)] {
			downloaded[d.ProviderSongID] = true
		}
	}
	for i := range out {
		switch {
		case downloaded[out[i].ProviderSongID]:
			out[i].Owned = ownedExact
		case inLibrary[songKey(out[i].Title, out[i].Artist)]:
			out[i].Owned = ownedSong
		}
	}
	return out, nil
}
