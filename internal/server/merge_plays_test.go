package server

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/scanner"
	"serverus/internal/scores"
)

// Reports of starts, then the score-file plays of "pc" published over them.
func TestPublishedPlaysPairWithReports(t *testing.T) {
	ctx := context.Background()
	noon := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	at := func(minute int) time.Time { return noon.Add(time.Duration(minute) * time.Minute) }
	type report struct {
		device, title string
		minute        int
	}
	for _, c := range []struct {
		name         string
		reports      []report
		scored       []int // minutes, oldest first
		merged, rows []int // minutes of the rows with a score, and of all rows
	}{
		{"a song's length apart", []report{{"pc", "song", 0}}, []int{4}, []int{0}, []int{0}},
		{"too far apart", []report{{"pc", "song", 0}}, []int{30}, []int{30}, []int{30, 0}},
		{"another device", []report{{"deck", "song", 0}}, []int{4}, []int{4}, []int{4, 0}},
		{"another song", []report{{"pc", "Other", 0}}, []int{4}, []int{4}, []int{4, 0}},
		{"twice in a row", []report{{"pc", "song", 0}, {"pc", "song", 10}}, []int{4, 14}, []int{10, 0}, []int{10, 0}},
		{"restarted at once", []report{{"pc", "song", 0}, {"pc", "song", 5}}, []int{4}, []int{0}, []int{5, 0}},
		{"clocks a little apart", []report{{"pc", "song", 5}}, []int{4}, []int{5}, []int{5}},
		{"without currentsong.txt", nil, []int{4}, []int{4}, []int{4}},
	} {
		store, err := db.Memory()
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		if err := store.UpsertSong(ctx, db.Song{GameID: "clone-hero", Title: "Song", Artist: "Band", Charter: "C", FileType: "sng", FilePath: "s.sng"}); err != nil {
			t.Fatal(err)
		}
		songs, err := store.ListSongsByGame(ctx, "clone-hero")
		if err != nil {
			t.Fatal(err)
		}
		song := songs[0]
		for _, r := range c.reports {
			if err := store.RecordPlay(ctx, db.Play{GameID: "clone-hero", DeviceName: r.device, Title: r.title, Artist: "BAND", PlayedAt: at(r.minute)}); err != nil {
				t.Fatal(err)
			}
		}
		var seen []db.RecentPlay
		for _, minute := range c.scored {
			seen = append(seen, db.RecentPlay{MD5: "x", PlayedAt: at(minute).UnixMilli()})
		}
		if err := store.SaveScoreSnapshot(ctx, "file", true, nil, seen); err != nil {
			t.Fatal(err)
		}
		waiting, err := store.UnpublishedPlays(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range waiting {
			saved := time.UnixMilli(p.PlayedAt).UTC()
			err := store.PublishPlay(ctx, p.ID, db.Play{GameID: "clone-hero", SongID: song.ID, Title: song.Title,
				DeviceName: "pc", PlayedAt: saved, Score: `{"score":1}`}, longestSong, clockSlack,
				func(reports []db.Play) int { return pairPlay(reports, saved, song) })
			if err != nil {
				t.Fatal(err)
			}
		}
		if left, err := store.UnpublishedPlays(ctx); err != nil || len(left) != 0 {
			t.Errorf("%s: still unpublished: %v %v", c.name, left, err)
		}
		plays, err := store.ListPlaysByGame(ctx, "clone-hero", "", 0)
		if err != nil {
			t.Fatal(err)
		}
		var merged, rows []int
		for _, p := range plays {
			minute := int(p.PlayedAt.Sub(noon) / time.Minute)
			rows = append(rows, minute)
			if p.Score != "" {
				merged = append(merged, minute)
				if p.SongID != song.ID {
					t.Errorf("%s: a scored row without its song: %+v", c.name, p)
				}
			}
		}
		if !slices.Equal(merged, c.merged) || !slices.Equal(rows, c.rows) {
			t.Errorf("%s: scored %v rows %v, want %v %v", c.name, merged, rows, c.merged, c.rows)
		}
	}
}

func TestHistoryOfBothSources(t *testing.T) {
	s := scoreSetup(t)
	// A name with markup, which currentsong.txt's report does not match by itself.
	write(t, filepath.Join(s.root, "Loose", "song.ini"), taggedIni)
	if _, err := scanner.ScanAndSync(context.Background(), s.store, "clone-hero", s.root); err != nil {
		t.Fatal(err)
	}
	device := (*config.LocalPlayConfig)(nil).Device()
	s.save(t, 0, playedChart{looseChart, 1, 1000})
	type reply struct {
		Plays  []playView    `json:"plays"`
		Status scores.Status `json:"score_status"`
	}
	history := func(query string) reply {
		return decode[reply](t, send(s.h, "GET", gameURL+"plays"+query, s.user, ""), 200)
	}
	if got := history(""); len(got.Plays) != 0 || got.Status != scores.StatusOK {
		t.Fatalf("the baseline: %+v", got)
	}

	// currentsong.txt reports the start; another device plays the same song.
	for _, name := range []string{device, "deck"} {
		if err := s.store.RecordPlay(context.Background(), db.Play{GameID: "clone-hero", DeviceName: name, Title: "Loose", Artist: "Band"}); err != nil {
			t.Fatal(err)
		}
	}
	// The song ends, and one not reported is played too.
	s.save(t, 1, playedChart{looseChart, 2, 2000}, playedChart{packedNotes, 1, 700})
	if err := os.Chtimes(s.path, time.Now(), time.Now()); err != nil {
		t.Fatal(err)
	}
	got := history("")
	if len(got.Plays) != 3 {
		t.Fatalf("want one row per play: %+v", got.Plays)
	}
	rows := map[string]playView{}
	for _, p := range got.Plays {
		rows[p.Title+"@"+p.DeviceName] = p
	}
	if p := rows["Loose@"+device]; p.Score == nil || p.Score.Score != 2000 || !p.NewBest || p.Song == nil || p.SongID == nil {
		t.Errorf("merged: %+v", p)
	}
	if p := rows["Packed@"+device]; p.Score == nil || p.Score.Score != 700 || p.Song == nil {
		t.Errorf("from the score file only: %+v", p)
	}
	// Found by the name shown, though song.ini's has markup.
	if p := rows["Loose@deck"]; p.Score != nil || p.Song == nil || p.SongID == nil {
		t.Errorf("another device's play: %+v", p)
	}
	if got := history("?device=deck"); len(got.Plays) != 1 || got.Plays[0].DeviceName != "deck" {
		t.Errorf("another device only: %+v", got.Plays)
	}
	if got := history("?device=" + device); len(got.Plays) != 2 {
		t.Errorf("this machine only: %+v", got.Plays)
	}
	if got := history("?limit=1"); len(got.Plays) != 1 {
		t.Errorf("limit: %+v", got.Plays)
	}
}
