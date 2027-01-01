package yarg

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"serverus/internal/scores"
	"serverus/internal/yarg/yargtest"
)

var (
	chartA = strings.Repeat("AB", 20)
	chartB = strings.Repeat("0F", 20)
)

// tempIn makes the reader's copies go to a folder the test can look into.
func tempIn(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMP", dir)
	t.Setenv("TMPDIR", dir)
	return dir
}

func names(t *testing.T, dir string) (out []string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func newDB(t *testing.T, layout int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ScoresName)
	yargtest.Create(path, layout)
	return path
}

func one(id int, at time.Time, chart string, s ...yargtest.Score) yargtest.Record {
	return yargtest.Record{ID: id, At: at, SHA1: chart, Name: "Name", Artist: "Artist", Charter: "Charter", Scores: s}
}

func TestReadsBothLayouts(t *testing.T) {
	for name, layout := range map[string]int{"stable": yargtest.Stable, "nightly": yargtest.Nightly} {
		t.Run(name, func(t *testing.T) {
			path := newDB(t, layout)
			at := time.Date(2026, 3, 1, 21, 30, 15, 0, time.Local)
			record := one(1, at, chartA,
				yargtest.Score{Player: "a", Instrument: 0, Difficulty: 5, Points: 9000, Stars: 6, Hit: 200, FC: true, Percent: 1},
				yargtest.Score{Player: "b", Instrument: 42, Difficulty: 0, Points: 100, Stars: 7, Hit: 1, Missed: 2},
				yargtest.Score{Player: "c", Instrument: 21, Difficulty: 3, Points: 500, Stars: 8, Percent: 0.996},
				yargtest.Score{Player: "d", Instrument: 99, Difficulty: 1, Points: 50, Stars: 3, Percent: 0.5},
				yargtest.Score{Player: "e", Instrument: 1, Difficulty: 4, Points: 7, Replay: true, Percent: 1},
			)
			record.Speed = 1.25
			record.BandScore, record.BandStars = 9650, 7
			yargtest.Add(path, record)
			var reader ScoreReader
			history, status := reader.Read(path)
			if status != scores.StatusOK || len(history.Plays) != 4 {
				t.Fatalf("%s: %+v", status, history)
			}
			if again, _ := reader.Read(path); again != history {
				t.Error("an unchanged file was read again")
			}
			got := map[string]scores.Score{}
			match := history.Plays[0].Run.Match // one game, so one for all
			if match == "" {
				t.Error("no match key")
			}
			for _, p := range history.Plays {
				if p.SHA1 != chartA || p.Title != "Name" || p.Artist != "Artist" || p.Charter != "Charter" ||
					!p.PlayedAt.Equal(at) || !p.NewBest {
					t.Errorf("play %+v", p)
				}
				got[p.PlayerID] = p.Run
			}
			for player, want := range map[string]scores.Score{
				"a": {Instrument: "guitar", InstrumentID: 0, Difficulty: "expert_plus", Score: 9000, Stars: 5, StarTier: "gold", Percent: 100, FullCombo: true, NotesHit: 200},
				"b": {Instrument: "vocals", InstrumentID: 42, Difficulty: "beginner", Score: 100, Stars: 5, StarTier: "silver", Percent: 33, NotesHit: 1, NotesMissed: 2},
				"c": {Instrument: "drumsPro", InstrumentID: 21, Difficulty: "hard", Score: 500, Stars: 5, StarTier: "brutal", Percent: 99},
				"d": {Instrument: "other", InstrumentID: 99, Difficulty: "easy", Score: 50, Stars: 3, Percent: 50},
			} {
				want.SourceGame, want.Speed, want.Player = scores.YARG, 125, "Player "+player
				want.BandScore, want.BandStars, want.BandStarTier, want.Match = 9650, 5, "silver", match
				if got[player] != want {
					t.Errorf("player %s: %+v, want %+v", player, got[player], want)
				}
			}
			runs, games := history.Best(chartA)
			if games != 1 || len(runs) != 4 || runs[0].Score != 9000 || history.Has(chartB) || !history.Has(chartA) {
				t.Errorf("best %d %+v", games, runs)
			}
		})
	}
}

func TestBestAndNewBest(t *testing.T) {
	path := newDB(t, yargtest.Stable)
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.Local)
	for i, points := range []int{100, 300, 200, 300, 400} {
		yargtest.Add(path, one(i+1, at.Add(time.Duration(i)*time.Minute), chartA, yargtest.Score{Player: "a", Difficulty: 4, Points: points}))
	}
	history, _ := new(ScoreReader).Read(path)
	var best []bool
	var ids []string
	for _, p := range history.Plays {
		best = append(best, p.NewBest)
		ids = append(ids, p.SyncID())
	}
	// Newest first.
	if !slices.Equal(best, []bool{true, false, false, true, true}) {
		t.Errorf("new bests %v", best)
	}
	if runs, games := history.Best(chartA); games != 5 || len(runs) != 1 || runs[0].Score != 400 {
		t.Errorf("%d games, %+v", games, runs)
	}
	again, _ := new(ScoreReader).Read(path)
	for i, p := range again.Plays {
		if p.SyncID() != ids[i] || !strings.HasPrefix(ids[i], SyncPrefix) {
			t.Errorf("ID changed between reads: %q %q", ids[i], p.SyncID())
		}
	}
	if slices.Sort(ids); len(slices.Compact(ids)) != 5 {
		t.Error("IDs repeat")
	}
}

func TestTicksAreLocalTime(t *testing.T) {
	zone := time.FixedZone("test", -5*3600)
	// 2026-01-02 03:04:05.5 on the wall, as .NET counts it.
	const ticks = 639_029_198_455_000_000
	got := ticksToTime(ticks, zone)
	want := time.Date(2026, 1, 2, 3, 4, 5, 500_000_000, zone)
	if !got.Equal(want) || got.Location() != time.UTC {
		t.Errorf("got %v, want %v", got, want)
	}
	if yargtest.Ticks(want) != ticks {
		t.Errorf("the test builder counts %d", yargtest.Ticks(want))
	}
}

// YARG writes a game's record and then its players.
func TestRecordWithoutPlayersWaits(t *testing.T) {
	path := newDB(t, yargtest.Nightly)
	at := time.Now().Add(-time.Hour)
	record := one(1, at, chartA)
	yargtest.AddRecord(path, record)
	var reader ScoreReader
	if history, status := reader.Read(path); status != scores.StatusOK || len(history.Plays) != 0 {
		t.Fatalf("half a game: %s %+v", status, history)
	}
	yargtest.AddScores(path, 1, yargtest.Score{Player: "a", Points: 10})
	// The same second on a coarse clock must still count as a change.
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	if history, _ := reader.Read(path); len(history.Plays) != 1 {
		t.Fatalf("once its players are written: %+v", history)
	}
}

func TestJournalStopsTheRead(t *testing.T) {
	temp := tempIn(t)
	path := newDB(t, yargtest.Stable)
	yargtest.Add(path, one(1, time.Now(), chartA, yargtest.Score{Points: 10}))
	journal := path + "-journal"
	if err := os.WriteFile(journal, []byte("hot"), 0o600); err != nil {
		t.Fatal(err)
	}
	var reader ScoreReader
	if history, status := reader.Read(path); status != StatusBusy || history != nil {
		t.Fatalf("with a journal: %s %+v", status, history)
	}
	if left := names(t, temp); len(left) != 0 {
		t.Errorf("copied all the same: %v", left)
	}
	if err := os.Remove(journal); err != nil {
		t.Fatal(err)
	}
	before, status := reader.Read(path)
	if status != scores.StatusOK || len(before.Plays) != 1 {
		t.Fatalf("after: %s %+v", status, before)
	}

	// A write in progress leaves what was read before.
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, q := range []string{`BEGIN IMMEDIATE`, `DELETE FROM PlayerScores`} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	if got, status := reader.Read(path); status != scores.StatusOK || got != before {
		t.Errorf("during a write: %s %+v", status, got)
	}
}

// The live file is never opened as a database, and nothing holds it afterwards.
func TestReadLeavesNoLockAndNoFile(t *testing.T) {
	temp := tempIn(t)
	path := newDB(t, yargtest.Stable)
	yargtest.Add(path, one(1, time.Now(), chartA, yargtest.Score{Points: 10}))

	// A writer as impatient as YARG's, connected throughout.
	writer, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	writer.SetMaxOpenConns(1)
	if _, err := writer.Exec(`SELECT 1 FROM GameRecords`); err != nil {
		t.Fatal(err)
	}
	if _, status := new(ScoreReader).Read(path); status != scores.StatusOK {
		t.Fatal(status)
	}
	if left := names(t, temp); len(left) != 0 {
		t.Errorf("temporary files left: %v", left)
	}
	if got := names(t, filepath.Dir(path)); !slices.Equal(got, []string{ScoresName}) {
		t.Errorf("files beside the live one: %v", got)
	}
	if _, err := writer.Exec(`BEGIN EXCLUSIVE; UPDATE GameRecords SET BandScore = 1; COMMIT`); err != nil {
		t.Errorf("the reader holds a lock: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".moved"); err != nil {
		t.Errorf("the reader holds the file: %v", err)
	}
}

func TestUnknownAndDamagedFiles(t *testing.T) {
	temp := tempIn(t)
	var reader ScoreReader
	dir := t.TempDir()
	path := filepath.Join(dir, ScoresName)
	if _, status := reader.Read(path); status != scores.StatusMissing {
		t.Errorf("no file: %s", status)
	}
	if err := os.WriteFile(path, []byte(strings.Repeat("not a database ", 100)), 0o600); err != nil {
		t.Fatal(err)
	}
	if history, status := reader.Read(path); status != scores.StatusInvalid || history != nil {
		t.Errorf("no database: %s %+v", status, history)
	}
	other := filepath.Join(t.TempDir(), ScoresName)
	schema := func(path string, queries ...string) {
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		for _, q := range queries {
			if _, err := db.Exec(q); err != nil {
				t.Fatal(err)
			}
		}
	}
	schema(other, `CREATE TABLE Other (x)`)
	if _, status := reader.Read(other); status != scores.StatusUnsupported {
		t.Errorf("another database: %s", status)
	}
	// Only the columns needed to name a run: the rest count as nothing.
	bare := filepath.Join(t.TempDir(), ScoresName)
	schema(bare,
		`CREATE TABLE GameRecords (Id integer, Date bigint, SongChecksum blob)`,
		`CREATE TABLE PlayerScores (GameRecordId integer, Instrument integer, Difficulty integer, Score integer)`,
		`INSERT INTO GameRecords VALUES (1, 639029198455000000, X'`+chartB+`')`,
		`INSERT INTO PlayerScores VALUES (1, 0, 4, 77)`)
	history, status := reader.Read(bare)
	if status != scores.StatusOK || len(history.Plays) != 1 || history.Plays[0].Run.Score != 77 ||
		history.Plays[0].SHA1 != chartB || history.Plays[0].Run.Speed != 100 {
		t.Errorf("bare layout: %s %+v", status, history)
	}
	if left := names(t, temp); len(left) != 0 {
		t.Errorf("temporary files left: %v", left)
	}
}

func TestScoresPath(t *testing.T) {
	base := t.TempDir()
	if got := ScoresPath(base, "", ""); got != "" {
		t.Errorf("no channel: %q", got)
	}
	file := func(channel string) string { return filepath.Join(base, channel, "scores", ScoresName) }
	for _, channel := range Channels {
		if err := os.MkdirAll(filepath.Join(base, channel, "scores"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got := ScoresPath(base, "", ""); got != file("release") {
		t.Errorf("no file yet: %q", got)
	}
	yargtest.Create(file("nightly"), yargtest.Nightly)
	for channel, want := range map[string]string{"": file("nightly"), "release": file("release"), "nightly": file("nightly")} {
		if got := ScoresPath(base, "", channel); got != want {
			t.Errorf("channel %q: %q", channel, got)
		}
	}
	if got := ScoresPath(base, "override", "release"); got != "override" {
		t.Errorf("override: %q", got)
	}
}
