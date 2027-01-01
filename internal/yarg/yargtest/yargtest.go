// Package yargtest builds scores.db files for tests, laid out as the stable and
// nightly builds are assumed to: the same columns by name, in another order and
// with others among them in the nightly one.
package yargtest

import (
	"database/sql"
	"encoding/hex"
	"time"

	_ "modernc.org/sqlite"
)

// Layouts of the tables.
const (
	Stable = iota
	Nightly
)

// Score is one PlayerScores row.
type Score struct {
	Player                                string // Players.Id
	Instrument, Difficulty, Points, Stars int
	Hit, Missed                           int
	FC, Replay                            bool
	Percent                               float64 // 0 is stored as NULL
}

// Record is one GameRecords row with its players.
type Record struct {
	ID                    int
	At                    time.Time // the wall clock is what is stored
	SHA1                  string    // 40 hex digits
	Name, Artist, Charter string
	Speed                 float64 // 0 is 1.0
	BandScore, BandStars  int
	Scores                []Score
}

var schemas = [2][]string{
	Stable: {
		`CREATE TABLE GameRecords (Id integer PRIMARY KEY AUTOINCREMENT, Date bigint, SongChecksum blob,
			SongName varchar, SongArtist varchar, SongCharter varchar, ReplayFileName varchar,
			BandScore integer, BandStars integer, SongSpeed float)`,
		`CREATE TABLE PlayerScores (Id integer PRIMARY KEY AUTOINCREMENT, GameRecordId integer, PlayerId varchar(36),
			Instrument integer, Difficulty integer, Score integer, Stars integer, NotesHit integer,
			NotesMissed integer, IsFc integer, IsReplay integer, Percent float)`,
		`CREATE TABLE Players (Id varchar(36) PRIMARY KEY, Name varchar)`,
	},
	Nightly: {
		`CREATE TABLE GameRecords (SongSpeed float, GameVersion varchar, Id integer PRIMARY KEY AUTOINCREMENT,
			BandStars integer, BandScore integer, SongCharter varchar, SongArtist varchar, SongName varchar,
			SongChecksum blob, Date bigint, PlaylistName varchar)`,
		`CREATE TABLE PlayerScores (IsReplay integer, Percent float, IsFc integer, NotesMissed integer, NotesHit integer,
			Stars integer, Score integer, Difficulty integer, Instrument integer, PlayerId varchar(36),
			GameRecordId integer, Id integer PRIMARY KEY AUTOINCREMENT, EnginePresetId varchar, Modifiers integer)`,
		`CREATE TABLE Players (Name varchar, Created bigint, Id varchar(36) PRIMARY KEY)`,
	},
}

// Ticks is t's wall clock as a .NET DateTime, as YARG stores local time.
func Ticks(t time.Time) int64 {
	wall := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
	return 621_355_968_000_000_000 + wall.Unix()*10_000_000 + int64(wall.Nanosecond()/100)
}

// Create makes an empty database of a layout at path, which must not exist.
func Create(path string, layout int) {
	var statements []statement
	for _, query := range schemas[layout] {
		statements = append(statements, statement{query: query})
	}
	run(path, statements)
}

// Add writes records to the database at path, as a game's end does.
func Add(path string, records ...Record) {
	db := open(path)
	defer db.Close()
	for _, r := range records {
		AddRecord(path, r)
		AddScores(path, r.ID, r.Scores...)
	}
}

// AddRecord writes only the GameRecords row, which YARG does first.
func AddRecord(path string, r Record) {
	sum, err := hex.DecodeString(r.SHA1)
	if err != nil {
		panic("yargtest: bad SHA-1 " + r.SHA1)
	}
	if r.Speed == 0 {
		r.Speed = 1
	}
	run(path, []statement{{`INSERT INTO GameRecords (Id, Date, SongChecksum, SongName, SongArtist, SongCharter,
		BandScore, BandStars, SongSpeed) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		[]any{r.ID, Ticks(r.At), sum, r.Name, r.Artist, r.Charter, r.BandScore, r.BandStars, r.Speed}}})
}

// AddScores writes the PlayerScores rows of a record, and their players.
func AddScores(path string, record int, list ...Score) {
	var statements []statement
	for _, s := range list {
		percent := any(s.Percent)
		if s.Percent == 0 {
			percent = nil
		}
		statements = append(statements,
			statement{`INSERT OR IGNORE INTO Players (Id, Name) VALUES (?, ?)`, []any{s.Player, "Player " + s.Player}},
			statement{`INSERT INTO PlayerScores (GameRecordId, PlayerId, Instrument, Difficulty, Score, Stars,
				NotesHit, NotesMissed, IsFc, IsReplay, Percent) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				[]any{record, s.Player, s.Instrument, s.Difficulty, s.Points, s.Stars, s.Hit, s.Missed, s.FC, s.Replay, percent}})
	}
	run(path, statements)
}

type statement struct {
	query string
	args  []any
}

func open(path string) *sql.DB {
	db, err := sql.Open("sqlite", path)
	must(err)
	return db
}

// run commits the statements at once and closes the database.
func run(path string, statements []statement) {
	db := open(path)
	defer db.Close()
	tx, err := db.Begin()
	must(err)
	for _, s := range statements {
		_, err := tx.Exec(s.query, s.args...)
		must(err)
	}
	must(tx.Commit())
}

func must(err error) {
	if err != nil {
		panic("yargtest: " + err.Error())
	}
}
