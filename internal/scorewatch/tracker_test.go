package scorewatch

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/db"
	"serverus/internal/scores"
	"serverus/internal/scores/scorestest"
)

var (
	chartA = strings.Repeat("a1", 16)
	chartB = strings.Repeat("b2", 16)
	chartC = strings.Repeat("c3", 16)
)

func run(instrument uint16, stars uint8, points uint32) scorestest.Entry {
	return scorestest.Entry{Instrument: instrument, Difficulty: 3, Percent: 90, Speed: 100, Stars: stars, Points: points}
}

func song(md5 string, plays uint16, entries ...scorestest.Entry) scorestest.Song {
	return scorestest.Song{MD5: md5, Plays: plays, Entries: entries}
}

// write saves the file as the game would, with its own time.
func write(t *testing.T, path string, at time.Time, songs ...scorestest.Song) {
	t.Helper()
	if err := os.WriteFile(path, scorestest.Build(songs...), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) (*db.DB, *Tracker, string) {
	t.Helper()
	store, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store, New(store), filepath.Join(t.TempDir(), scores.FileName)
}

func check(t *testing.T, store *db.DB, tracker *Tracker, path string) []db.RecentPlay {
	t.Helper()
	if _, err := tracker.Check(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	played, err := store.RecentPlays(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return played
}

func best(t *testing.T, p db.RecentPlay) (out scores.Score) {
	t.Helper()
	if err := json.Unmarshal([]byte(p.Score), &out); err != nil {
		t.Fatalf("score %q: %v", p.Score, err)
	}
	return out
}

func TestBaselineThenDiff(t *testing.T) {
	store, tracker, path := setup(t)
	start := time.Now().Add(-time.Hour).Truncate(time.Second)
	old := []scorestest.Song{song(chartA, 5, run(0, 4, 1000)), song(chartB, 2, run(0, 3, 500))}
	write(t, path, start, old...)
	if played := check(t, store, tracker, path); len(played) != 0 {
		t.Fatalf("the baseline listed %v", played)
	}

	// Saved again with nothing new.
	write(t, path, start.Add(time.Minute), old...)
	if played := check(t, store, tracker, path); len(played) != 0 {
		t.Fatalf("an unchanged file listed %v", played)
	}

	// A play that beat nothing.
	write(t, path, start.Add(2*time.Minute), song(chartA, 6, run(0, 4, 1000)), old[1])
	played := check(t, store, tracker, path)
	if len(played) != 1 || played[0].MD5 != chartA || played[0].Plays != 6 || played[0].Score != "" {
		t.Fatalf("a replay: %+v", played)
	}
	if got := time.UnixMilli(played[0].PlayedAt); !got.Equal(start.Add(2 * time.Minute)) {
		t.Fatalf("played at %v, want the file's time", got)
	}

	// A new chart, and a better run of another instrument on a known one.
	write(t, path, start.Add(3*time.Minute), song(chartA, 6, run(0, 4, 1000)),
		song(chartB, 2, run(0, 3, 500), run(1, 5, 800)), song(chartC, 1, run(0, 2, 100)))
	played = check(t, store, tracker, path)
	byChart := map[string]db.RecentPlay{}
	for _, p := range played {
		byChart[p.MD5] = p
	}
	if len(played) != 3 || best(t, byChart[chartB]).Instrument != "bass" || best(t, byChart[chartC]).Score != 100 {
		t.Fatalf("new runs: %+v", played)
	}
	if played[2].MD5 != chartA {
		t.Fatalf("not newest first: %+v", played)
	}

	// Each play is kept, not only the last of a chart.
	write(t, path, start.Add(4*time.Minute), song(chartA, 7, run(0, 4, 1000)),
		song(chartB, 2, run(0, 3, 500), run(1, 5, 800)), song(chartC, 1, run(0, 2, 100)))
	if played = check(t, store, tracker, path); len(played) != 4 || played[0].MD5 != chartA || played[3].MD5 != chartA {
		t.Fatalf("the history: %+v", played)
	}
}

func TestEmptyBaselineAndRestart(t *testing.T) {
	store, tracker, path := setup(t)
	start := time.Now().Add(-time.Hour).Truncate(time.Second)
	if _, err := tracker.Check(context.Background(), path); err != nil { // no file yet
		t.Fatal(err)
	}
	write(t, path, start) // a new install has no songs
	check(t, store, tracker, path)

	// Played while Serverus was not running.
	write(t, path, start.Add(time.Minute), song(chartA, 1, run(0, 5, 900)))
	played := check(t, store, New(store), path)
	if len(played) != 1 || time.UnixMilli(played[0].PlayedAt).UTC() != start.Add(time.Minute).UTC() {
		t.Fatalf("the first play after an empty baseline: %+v", played)
	}
}

func TestAnotherFileIsABaseline(t *testing.T) {
	store, tracker, path := setup(t)
	write(t, path, time.Now().Add(-time.Hour), song(chartA, 1, run(0, 5, 900)))
	check(t, store, tracker, path)

	other := filepath.Join(t.TempDir(), scores.FileName)
	write(t, other, time.Now(), song(chartB, 9, run(0, 5, 900)), song(chartC, 9, run(0, 5, 900)))
	if played := check(t, store, tracker, other); len(played) != 0 {
		t.Fatalf("another player's file flooded the list: %+v", played)
	}
	// A damaged file changes nothing.
	if err := os.WriteFile(other, []byte("not scores"), 0o600); err != nil {
		t.Fatal(err)
	}
	if played := check(t, store, tracker, other); len(played) != 0 {
		t.Fatalf("damaged: %+v", played)
	}
	write(t, other, time.Now(), song(chartB, 10, run(0, 5, 900)), song(chartC, 9, run(0, 5, 900)))
	if played := check(t, store, tracker, other); len(played) != 1 || played[0].MD5 != chartB {
		t.Fatalf("after the damage: %+v", played)
	}
}
