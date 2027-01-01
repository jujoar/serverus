package server

import (
	"slices"
	"time"

	"serverus/internal/db"
	"serverus/internal/providers"
)

// currentsong.txt is written when a song starts and the score file when it ends,
// so a play is reported twice, a song's length apart.
const (
	longestSong = 15 * time.Minute
	clockSlack  = time.Minute
)

// mergePlays joins what the score file shows with the history: a play this
// machine, named device, also reported becomes one row, which keeps its time.
// Both are newest first, as is the result.
func mergePlays(history []playView, tracked []trackedPlay, device string) []playView {
	taken := map[int]bool{}
	var added []playView
	for _, play := range tracked {
		at, wait := -1, time.Duration(0)
		for i, row := range history {
			// How long after the row's start the score was saved.
			d := play.at.Sub(row.PlayedAt)
			if taken[i] || row.DeviceName != device || d < -clockSlack || d > longestSong || !samePlayed(row, play.song) {
				continue
			}
			// The last start before the save; one just after it only if none is.
			if at < 0 || (d >= 0 && (wait < 0 || d < wait)) || (d < 0 && wait < 0 && d > wait) {
				at, wait = i, d
			}
		}
		if at >= 0 {
			taken[at] = true
			row := &history[at]
			row.SongID, row.Song = songRef(play.song)
			row.Score, row.NewBest = play.score, play.newBest
			continue
		}
		row := playView{DeviceName: device, Title: play.song.Title, Artist: play.song.Artist,
			Charter: play.song.Charter, PlayedAt: play.at, Score: play.score, NewBest: play.newBest}
		row.SongID, row.Song = songRef(play.song)
		added = append(added, row)
	}
	out := append(history, added...)
	slices.SortStableFunc(out, func(a, b playView) int { return b.PlayedAt.Compare(a.PlayedAt) })
	return out
}

// samePlayed reports whether a reported play can be of song. The names decide
// where the report matched no song, or another copy.
func samePlayed(row playView, song db.Song) bool {
	if row.SongID != nil && *row.SongID == song.ID {
		return true
	}
	return songKey(row.Title, row.Artist) == songKey(song.Title, song.Artist) &&
		(row.Charter == "" || song.Charter == "" || providers.Fold(row.Charter) == providers.Fold(song.Charter))
}

func songRef(song db.Song) (*int64, *manifestSong) {
	listed := listedSong(song)
	return &listed.ID, &listed
}

// addSongs gives every row of a library song that song. A report that matched
// none as it arrived is tried again by the names as shown, which differ from
// those in the library where song.ini has markup.
func addSongs(rows []playView, songs []db.Song) {
	byID, byName := map[int64]db.Song{}, map[string][]db.Song{}
	for _, song := range songs {
		byID[song.ID] = song
		key := songKey(song.Title, song.Artist)
		byName[key] = append(byName[key], song)
	}
	for i := range rows {
		row := &rows[i]
		if row.Song != nil {
			continue
		}
		if row.SongID != nil {
			if song, found := byID[*row.SongID]; found {
				_, row.Song = songRef(song)
			}
			continue
		}
		for _, song := range byName[songKey(row.Title, row.Artist)] {
			if samePlayed(*row, song) {
				row.SongID, row.Song = songRef(song)
				break
			}
		}
	}
}
