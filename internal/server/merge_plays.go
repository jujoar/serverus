package server

import (
	"time"

	"serverus/internal/db"
	"serverus/internal/providers"
	"serverus/internal/richtext"
)

// currentsong.txt is written when a song starts and the score file when it ends,
// so a play is reported twice, a song's length apart.
const (
	longestSong = 15 * time.Minute
	clockSlack  = time.Minute
)

// pairPlay picks the report of a start that belongs to the score saved at at:
// the last start before the save; one just after it only if none is. reports are
// one device's; -1 means that none is of song.
func pairPlay(reports []db.Play, at time.Time, song db.Song) int {
	found, wait := -1, time.Duration(0)
	for i, report := range reports {
		// How long after the report's start the score was saved.
		d := at.Sub(report.PlayedAt)
		if d < -clockSlack || d > longestSong || !samePlayed(report.SongID, report.Title, report.Artist, report.Charter, song) {
			continue
		}
		if found < 0 || (d >= 0 && (wait < 0 || d < wait)) || (d < 0 && wait < 0 && d > wait) {
			found, wait = i, d
		}
	}
	return found
}

// samePlayed reports whether a play listed under these names can be of song. The
// names decide where it matched no song, or another copy.
func samePlayed(songID int64, title, artist, charter string, song db.Song) bool {
	if songID != 0 && songID == song.ID {
		return true
	}
	return songKey(richtext.Strip(title), richtext.Strip(artist)) == songKey(song.Title, song.Artist) &&
		(charter == "" || song.Charter == "" || providers.Fold(richtext.Strip(charter)) == providers.Fold(song.Charter))
}

func songRef(song db.Song) (*int64, *manifestSong) {
	listed := listedSong(song)
	return &listed.ID, &listed
}

// addSongs gives every row of a library song that song, and its names, so that
// an edit shows. A report that matched none as it arrived is tried again by the
// names as shown, which differ from those in the library where song.ini has
// markup.
func addSongs(rows []playView, songs []db.Song) {
	byID, byName := map[int64]db.Song{}, map[string][]db.Song{}
	for _, song := range songs {
		byID[song.ID] = song
		key := songKey(song.Title, song.Artist)
		byName[key] = append(byName[key], song)
	}
	for i := range rows {
		row := &rows[i]
		var song db.Song
		var found bool
		if row.SongID != nil {
			song, found = byID[*row.SongID]
		} else {
			for _, candidate := range byName[songKey(row.Title, row.Artist)] {
				if samePlayed(0, row.Title, row.Artist, row.Charter, candidate) {
					song, found = candidate, true
					break
				}
			}
		}
		if !found {
			row.SongID = nil
			continue
		}
		row.SongID, row.Song = songRef(song)
		row.Title, row.Artist, row.Charter = song.Title, song.Artist, song.Charter
	}
}
