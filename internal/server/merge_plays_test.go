package server

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/scanner"
	"serverus/internal/scores"
)

func TestMergePlays(t *testing.T) {
	noon := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	song := db.Song{ID: 7, Title: "Song", Artist: "Band", Charter: "C"}
	row := func(device, title string, minute int) playView {
		return playView{DeviceName: device, Title: title, Artist: "BAND", PlayedAt: noon.Add(time.Duration(minute) * time.Minute)}
	}
	scored := func(minute int) trackedPlay {
		return trackedPlay{song: song, at: noon.Add(time.Duration(minute) * time.Minute), score: &scores.Score{Score: minute}}
	}
	// The minutes of the rows that got a score, and of those added for one.
	merge := func(history []playView, tracked ...trackedPlay) (merged, rows []int) {
		for _, r := range mergePlays(history, tracked, "pc") {
			minute := int(r.PlayedAt.Sub(noon) / time.Minute)
			rows = append(rows, minute)
			if r.Score != nil {
				if r.SongID == nil || *r.SongID != 7 || r.Song == nil {
					t.Errorf("a scored row without its song: %+v", r)
				}
				merged = append(merged, minute)
			}
		}
		return merged, rows
	}
	check := func(name string, gotMerged, gotRows, merged, rows []int) {
		t.Helper()
		a, _ := json.Marshal([][]int{gotMerged, gotRows})
		b, _ := json.Marshal([][]int{merged, rows})
		if string(a) != string(b) {
			t.Errorf("%s: scored and rows %s, want %s", name, a, b)
		}
	}

	m, r := merge([]playView{row("pc", "song", 0)}, scored(4))
	check("a song's length apart", m, r, []int{0}, []int{0})
	m, r = merge([]playView{row("pc", "song", 0)}, scored(30))
	check("too far apart", m, r, []int{30}, []int{30, 0})
	m, r = merge([]playView{row("deck", "song", 0)}, scored(4))
	check("another device", m, r, []int{4}, []int{4, 0})
	m, r = merge([]playView{row("pc", "Other", 0)}, scored(4))
	check("another song", m, r, []int{4}, []int{4, 0})
	m, r = merge([]playView{row("pc", "song", 10), row("pc", "song", 0)}, scored(14), scored(4))
	check("twice in a row", m, r, []int{10, 0}, []int{10, 0})
	m, r = merge([]playView{row("pc", "song", 5), row("pc", "song", 0)}, scored(4))
	check("restarted at once", m, r, []int{0}, []int{5, 0})
	m, r = merge([]playView{row("pc", "song", 5)}, scored(4))
	check("clocks a little apart", m, r, []int{5}, []int{5})
	m, r = merge(nil, scored(4))
	check("without currentsong.txt", m, r, []int{4}, []int{4})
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
