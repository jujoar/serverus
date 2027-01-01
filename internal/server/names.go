package server

import (
	"cmp"
	"slices"

	"serverus/internal/db"
	"serverus/internal/richtext"
)

// plain removes Clone Hero's markup from names that are about to be shown. The
// catalog and song.ini keep them as the charter wrote them.
func plain(names ...*string) {
	for _, name := range names {
		*name = richtext.Strip(*name)
	}
}

// plainSongs does that for songs as listed, and puts them back in the order of
// the names shown.
func plainSongs(songs []db.Song) {
	for i := range songs {
		song := &songs[i]
		plain(&song.Title, &song.Artist, &song.Album, &song.Charter)
	}
	slices.SortStableFunc(songs, func(a, b db.Song) int {
		return cmp.Or(cmp.Compare(a.Title, b.Title), cmp.Compare(a.Artist, b.Artist))
	})
}
