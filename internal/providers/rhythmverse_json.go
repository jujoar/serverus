package providers

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
)

// RhythmVerse is loose with types: a number may come as text, and an empty
// object as [] or false. A field that cannot be read is left unset, so that one
// odd record does not spoil a whole page.

type looseString string

func (s *looseString) UnmarshalJSON(b []byte) error {
	var text string
	if json.Unmarshal(b, &text) != nil {
		var number json.Number
		if json.Unmarshal(b, &number) == nil {
			text = number.String()
		}
	}
	*s = looseString(text)
	return nil
}

type looseInt struct {
	n     int
	known bool
}

func (i *looseInt) UnmarshalJSON(b []byte) error {
	f, err := strconv.ParseFloat(string(bytes.Trim(b, `"`)), 64)
	if err == nil && math.Abs(f) < 1e12 {
		i.n, i.known = int(f), true
	}
	return nil
}

// looseObject decodes into T if the value is an object, and else leaves it zero.
type looseObject[T any] struct{ value T }

func (o *looseObject[T]) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '{' {
		return json.Unmarshal(b, &o.value)
	}
	return nil
}

// rvSongs is false rather than [] when nothing matches.
type rvSongs []rvSong

func (s *rvSongs) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || b[0] != '[' {
		return nil
	}
	return json.Unmarshal(b, (*[]rvSong)(s))
}

type rvReply struct {
	Status string                                `json:"status"`
	Error  looseObject[struct{ Message string }] `json:"error"`
	Data   struct {
		Records looseObject[struct {
			TotalFiltered looseInt `json:"total_filtered"`
		}] `json:"records"`
		Songs rvSongs `json:"songs"`
	} `json:"data"`
}

// rvSong pairs a song with one file charted for it.
type rvSong struct {
	Data looseObject[rvData] `json:"data"`
	File looseObject[rvFile] `json:"file"`
}

type rvData struct {
	Title    looseString `json:"title"`
	Artist   looseString `json:"artist"`
	Album    looseString `json:"album"`
	Genre    looseString `json:"genre_id"`
	Year     looseInt    `json:"year"`
	Length   looseInt    `json:"song_length"` // seconds
	AlbumArt looseString `json:"album_art"`
}

type rvFile struct {
	ID          looseString `json:"file_id"`
	Name        looseString `json:"file_name"`
	Format      looseString `json:"gameformat"`
	DownloadURL looseString `json:"download_url"`
	ExternalURL looseString `json:"external_url"`
	PageURL     looseString `json:"download_page_url_full"`
	Title       looseString `json:"file_title"`
	Artist      looseString `json:"file_artist"`
	Album       looseString `json:"file_album"`
	Genre       looseString `json:"file_genre"`
	Year        looseInt    `json:"file_year"`
	Length      looseInt    `json:"file_song_length"` // seconds
	AlbumArt    looseString `json:"album_art"`
	Charter     looseString `json:"charter"`
	Uploaded    looseString `json:"upload_date"` // "2006-01-02 15:04:05"
	Updated     looseString `json:"update_date"`
	Author      looseObject[struct {
		Name looseString `json:"name"`
	}] `json:"author"`
	// By instrument, the levels charted: {"e":1,"x":1}, or [] if not told.
	Difficulties looseObject[map[string]looseObject[map[string]looseInt]] `json:"difficulties"`

	// Ratings from 1 to 7: one above Clone Hero's; 0 or less is no part.
	Guitar     looseInt `json:"diff_guitar"`
	GuitarCoop looseInt `json:"diff_guitar_coop"`
	Rhythm     looseInt `json:"diff_rhythm"`
	Bass       looseInt `json:"diff_bass"`
	Drums      looseInt `json:"diff_drums"`
	Keys       looseInt `json:"diff_keys"`
	Vocals     looseInt `json:"diff_vocals"`
	GuitarGHL  looseInt `json:"diff_guitarghl"`
	BassGHL    looseInt `json:"diff_bassghl"`
}
