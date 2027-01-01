// Package scores reads Clone Hero's scoredata.bin and matches it to songs. It
// never writes to the game's files.
package scores

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
)

// Version is the only scoredata.bin layout known: the date 20211009, stored
// little-endian, which Clone Hero 1.0 and 1.1 write.
const Version = 20211009

const (
	headerSize = 8  // version, song count
	songSize   = 20 // MD5, score count, play count, one unused byte
	entrySize  = 16

	maxDifficulty = 3
	maxPercent    = 100
	maxStars      = 7
)

var (
	// ErrNotScoreData marks a file that is not a scoredata.bin at all.
	ErrNotScoreData = errors.New("not a scoredata.bin")
	// ErrVersion marks a scoredata.bin laid out by a release not known here.
	ErrVersion = errors.New("unsupported scoredata.bin version")
	// ErrTruncated marks a file that ends before the records it declares.
	ErrTruncated = errors.New("truncated scoredata.bin")
)

// Instruments by the game's code. The names are those of the web UI's
// instrument keys. A code not listed is reported as "other".
var instruments = map[int]string{
	0: "guitar", 1: "bass", 2: "rhythm", 3: "guitarcoop", 4: "guitarghl", 5: "bassghl",
	6: "drums", 7: "keys", 9: "drumsPro",
}

var difficulties = [maxDifficulty + 1]string{"easy", "medium", "hard", "expert"}

// The games a run can be from. A run or play that does not say is Clone Hero's.
const (
	CloneHero = "clone_hero"
	YARG      = "yarg"
)

// Score is the best run of one instrument and difficulty of a song.
type Score struct {
	Instrument   string `json:"instrument"`
	InstrumentID int    `json:"instrument_id"`
	Difficulty   string `json:"difficulty"`
	Percent      int    `json:"percent"`
	FullCombo    bool   `json:"full_combo"`
	Speed        int    `json:"speed"` // percent of the charted speed
	Stars        int    `json:"stars"`
	Score        int    `json:"score"`
	// Since v1.6, of YARG's runs alone: the notes of the run and the result of
	// the whole band. A run travels between peers as stored text, so older nodes
	// ignore these and pass them on.
	NotesHit     int    `json:"notes_hit,omitempty"`
	NotesMissed  int    `json:"notes_missed,omitempty"`
	BandScore    int    `json:"band_score,omitempty"`
	BandStars    int    `json:"band_stars,omitempty"` // 0 to 5, as Stars
	BandStarTier string `json:"band_star_tier,omitempty"`
	// Match is the same for every player of one game.
	Match string `json:"match,omitempty"`
	// The rest is left empty in what is read from scoredata.bin, whose records
	// are compared as stored text.
	SourceGame string `json:"source_game,omitempty"` // CloneHero or YARG
	// StarTier is YARG's gold, silver or brutal, over its five Stars.
	StarTier string `json:"star_tier,omitempty"`
	Player   string `json:"player,omitempty"` // YARG's profile name
}

// Song is what the file holds about one chart.
type Song struct {
	Plays  int     // Clone Hero counts them per song, not per instrument
	Scores []Score // in file order
}

// File maps the lower-case hex MD5 of a chart's notes file to its record.
type File map[string]Song

// Parse reads a whole scoredata.bin. Bytes after the last declared song are
// ignored: the game overwrites the file without truncating it. An entry with a
// value out of range is skipped.
func Parse(data []byte) (File, error) {
	if len(data) < headerSize {
		return nil, ErrNotScoreData
	}
	le := binary.LittleEndian
	if version := le.Uint32(data); version != Version {
		if version >= 20000101 && version < 21000101 {
			return nil, fmt.Errorf("%w: %d", ErrVersion, version)
		}
		return nil, ErrNotScoreData
	}
	count := le.Uint32(data[4:])
	rest := data[headerSize:]
	// Also keeps a damaged count from sizing the map.
	if uint64(count)*songSize > uint64(len(rest)) {
		return nil, ErrTruncated
	}
	file := make(File, count)
	for range count {
		if len(rest) < songSize {
			return nil, ErrTruncated
		}
		id := hex.EncodeToString(rest[:16])
		entries, plays := int(rest[16]), int(le.Uint16(rest[17:]))
		rest = rest[songSize:]
		if len(rest) < entries*entrySize {
			return nil, ErrTruncated
		}
		song := file[id]
		song.Plays += plays
		for range entries {
			if score, ok := parseEntry(rest[:entrySize]); ok {
				song.Scores = append(song.Scores, score)
			}
			rest = rest[entrySize:]
		}
		file[id] = song
	}
	return file, nil
}

// parseEntry reads instrument (2), difficulty, percent, full combo, speed (2),
// stars, modifiers (4) and score (4).
func parseEntry(b []byte) (Score, bool) {
	le := binary.LittleEndian
	code, difficulty := int(le.Uint16(b)), int(b[2])
	percent, fc := int(b[3]), b[4]
	speed, stars := int(le.Uint16(b[5:])), int(b[7])
	score := int32(le.Uint32(b[12:]))
	if difficulty > maxDifficulty || percent > maxPercent || fc > 1 || stars > maxStars || score < 0 {
		return Score{}, false
	}
	name, ok := instruments[code]
	if !ok {
		name = "other"
	}
	return Score{
		Instrument: name, InstrumentID: code, Difficulty: difficulties[difficulty],
		Percent: percent, FullCombo: fc == 1, Speed: speed, Stars: stars, Score: int(score),
	}, true
}
