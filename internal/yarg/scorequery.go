package yarg

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var (
	errSchema   = errors.New("scores.db is laid out in an unknown way")
	errDatabase = errors.New("scores.db is damaged or is no database")
)

const maxRows = 200_000

// The columns read, by name. A later or earlier YARG may add and reorder
// others; a missing optional one counts as its fallback.
var optional = map[string]string{
	"g.SongName": "''", "g.SongArtist": "''", "g.SongCharter": "''", "g.SongSpeed": "1",
	"g.BandScore": "0", "g.BandStars": "0",
	"s.PlayerId": "''", "s.Stars": "0", "s.NotesHit": "0", "s.NotesMissed": "0",
	"s.IsFc": "0", "s.IsReplay": "0", "s.Percent": "NULL",
}

var required = []string{"g.Id", "g.Date", "g.SongChecksum", "s.GameRecordId", "s.Instrument", "s.Difficulty", "s.Score"}

// query reads the copy at path. Nothing else has it open, so SQLite is told that
// it cannot change: no lock is taken and no file is made beside it.
func query(path string, zone *time.Location) (*History, error) {
	slashed := filepath.ToSlash(path)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	uri := url.URL{Scheme: "file", Path: slashed, RawQuery: "mode=ro&immutable=1"}
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errDatabase, err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	var check string
	if err := db.QueryRow(`PRAGMA quick_check(1)`).Scan(&check); err != nil || check != "ok" {
		return nil, fmt.Errorf("%w: %s %v", errDatabase, check, err)
	}
	has := map[string]bool{}
	for alias, table := range map[string]string{"g": "GameRecords", "s": "PlayerScores", "p": "Players"} {
		if err := columns(db, alias, table, has); err != nil {
			return nil, err
		}
	}
	for _, name := range required {
		if !has[name] {
			return nil, fmt.Errorf("%w: no column %s", errSchema, name)
		}
	}
	col := func(name string) string {
		if has[name] {
			return name
		}
		return optional[name]
	}
	name, join := "''", ""
	if has["p.Id"] && has["p.Name"] && has["s.PlayerId"] {
		name, join = "p.Name", "LEFT JOIN Players p ON p.Id = s.PlayerId"
	}
	player := col("s.PlayerId")
	// A record whose players are not written yet has no row here, and is read
	// once they are.
	rows, err := db.Query(`SELECT CAST(g.Id AS INTEGER), CAST(g.Date AS INTEGER), g.SongChecksum,
		COALESCE(`+col("g.SongName")+`, ''), COALESCE(`+col("g.SongArtist")+`, ''),
		COALESCE(`+col("g.SongCharter")+`, ''), COALESCE(`+col("g.SongSpeed")+`, 1),
		COALESCE(`+col("g.BandScore")+`, 0), COALESCE(`+col("g.BandStars")+`, 0),
		CASE typeof(`+player+`) WHEN 'blob' THEN hex(`+player+`) ELSE COALESCE(CAST(`+player+` AS TEXT), '') END,
		COALESCE(`+name+`, ''), s.Instrument, s.Difficulty, s.Score, COALESCE(`+col("s.Stars")+`, 0),
		COALESCE(`+col("s.NotesHit")+`, 0), COALESCE(`+col("s.NotesMissed")+`, 0),
		COALESCE(`+col("s.IsFc")+`, 0), `+col("s.Percent")+`
		FROM GameRecords g JOIN PlayerScores s ON s.GameRecordId = g.Id `+join+`
		WHERE COALESCE(`+col("s.IsReplay")+`, 0) = 0
		ORDER BY g.Date, g.Id LIMIT ?`, maxRows)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errSchema, err)
	}
	defer rows.Close()
	var plays []Play
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.record, &r.ticks, &r.checksum, &r.title, &r.artist, &r.charter, &r.speed,
			&r.bandScore, &r.bandStars, &r.playerID, &r.player, &r.instrument, &r.difficulty, &r.score,
			&r.stars, &r.hit, &r.missed, &r.fc, &r.percent); err != nil {
			continue // one odd row does not hide the others
		}
		if play, ok := r.play(zone); ok {
			plays = append(plays, play)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", errDatabase, err)
	}
	return newHistory(plays), nil
}

// columns adds "alias.Name" to has for each column of table.
func columns(db *sql.DB, alias, table string, has map[string]bool) error {
	rows, err := db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return fmt.Errorf("%w: %w", errDatabase, err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return fmt.Errorf("%w: %w", errDatabase, err)
		}
		has[alias+"."+name] = true
	}
	return rows.Err()
}

// row is one player's result in one game, as stored.
type row struct {
	record, ticks, bandScore, bandStars      int64
	instrument, difficulty, score, stars     int64
	hit, missed                              int64
	checksum                                 []byte
	title, artist, charter, playerID, player string
	speed                                    float64
	percent                                  sql.NullFloat64
	fc                                       bool
}

func (r row) play(zone *time.Location) (Play, bool) {
	if len(r.checksum) != 20 || r.ticks <= unixTicks || r.score < 0 || r.score > math.MaxInt32 {
		return Play{}, false
	}
	run := r.run()
	run.Match = matchKey(r.record, r.ticks, r.checksum)
	return Play{
		RecordID: r.record, Ticks: r.ticks, PlayedAt: ticksToTime(r.ticks, zone),
		SHA1:  strings.ToUpper(hex.EncodeToString(r.checksum)),
		Title: r.title, Artist: r.artist, Charter: r.charter,
		PlayerID: r.playerID, BandScore: int(r.bandScore), BandStars: int(r.bandStars),
		Run: run,
	}, true
}

// The .NET tick of the Unix epoch; a tick is 100 ns, counted from year 1.
const unixTicks = 621_355_968_000_000_000

// ticksToTime reads a DateTime that YARG wrote in local time: the ticks count
// what the clock on the wall showed in zone.
func ticksToTime(ticks int64, zone *time.Location) time.Time {
	since := ticks - unixTicks
	wall := time.Unix(since/10_000_000, since%10_000_000*100).UTC()
	return time.Date(wall.Year(), wall.Month(), wall.Day(), wall.Hour(), wall.Minute(), wall.Second(),
		wall.Nanosecond(), zone).UTC()
}
