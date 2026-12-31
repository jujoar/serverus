package server

import (
	"context"
	"serverus/internal/providers"
)

// How a search result relates to the library.
const (
	ownedExact = "exact" // this very chart was downloaded here
	ownedSong  = "song"  // the library has the song, perhaps another chart of it
)

type searchResult struct {
	providers.SearchResult
	Owned string `json:"owned"` // ownedExact, ownedSong or ""
	// LocalSongID is a library song to play instead of a preview; 0 if not owned.
	LocalSongID int64 `json:"local_song_id,omitempty"`
}

func songKey(title, artist string) string { return providers.Fold(title) + "\x00" + providers.Fold(artist) }

// markOwned compares results with the library, and with what was downloaded
// from their providers.
func (s *server) markOwned(ctx context.Context, gameID string, results []providers.SearchResult) ([]searchResult, error) {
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
	inLibrary := make(map[string]int64, len(songs))
	for _, song := range songs {
		inLibrary[songKey(song.Title, song.Artist)] = song.ID
	}
	// By provider, its downloaded song IDs and the library song each became.
	downloaded := map[string]map[string]int64{}
	for i := range out {
		providerID := out[i].ProviderID
		ids := downloaded[providerID]
		if ids == nil {
			downloads, err := s.store.CompletedDownloads(ctx, gameID, providerID)
			if err != nil {
				return nil, err
			}
			ids = map[string]int64{}
			for _, d := range downloads {
				// A download whose song has since been deleted no longer counts.
				if id := inLibrary[songKey(d.Title, d.Artist)]; id != 0 {
					ids[d.ProviderSongID] = id
				}
			}
			downloaded[providerID] = ids
		}
		if id := ids[out[i].ProviderSongID]; id != 0 {
			out[i].Owned, out[i].LocalSongID = ownedExact, id
		} else if id := inLibrary[songKey(out[i].Title, out[i].Artist)]; id != 0 {
			out[i].Owned, out[i].LocalSongID = ownedSong, id
		}
	}
	return out, nil
}
