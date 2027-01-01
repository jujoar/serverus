package server

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/db"
	"serverus/internal/providers"
	"serverus/internal/scanner"
	"serverus/internal/scores"
	"serverus/internal/scores/scorestest"
)

// playedChart is one chart of a score file, with its play count and best score.
type playedChart struct {
	chart  string
	plays  uint16
	points uint32
}

// save writes the score file as the game would, minute minutes into the test.
func (s scoreTest) save(t *testing.T, minute int, charts ...playedChart) {
	t.Helper()
	var songs []scorestest.Song
	for _, c := range charts {
		songs = append(songs, scorestest.Song{MD5: md5Hex(c.chart), Plays: c.plays, Entries: []scorestest.Entry{
			{Difficulty: 3, Percent: 90, Speed: 100, Stars: 4, Points: c.points},
		}})
	}
	write(t, s.path, string(scorestest.Build(songs...)))
	at := time.Now().Add(-time.Hour).Truncate(time.Minute).Add(time.Duration(minute) * time.Minute)
	if err := os.Chtimes(s.path, at, at); err != nil {
		t.Fatal(err)
	}
}

func (s scoreTest) recent(t *testing.T) recentView {
	t.Helper()
	return decode[recentView](t, send(s.h, "GET", gameURL+"scores/recent", s.user, ""), 200)
}

const taggedIni = "name=<color=orange>Loose</color>\nartist=<b><color=#ff0000>Band</color></b>\ncharter=<color=orang"

func TestRecentScores(t *testing.T) {
	s := scoreSetup(t)
	write(t, filepath.Join(s.root, "Loose", "song.ini"), taggedIni)
	if _, err := scanner.ScanAndSync(context.Background(), s.store, "clone-hero", s.root); err != nil {
		t.Fatal(err)
	}
	if got := s.recent(t); got.Status != scores.StatusMissing || len(got.Songs) != 0 || got.Songs == nil {
		t.Fatalf("without a file: %+v", got)
	}
	s.save(t, 0, playedChart{looseChart, 5, 1000})
	if got := s.recent(t); got.Status != scores.StatusOK || len(got.Songs) != 0 {
		t.Fatalf("the baseline: %+v", got)
	}

	s.save(t, 1, playedChart{looseChart, 5, 1000}, playedChart{packedNotes, 1, 700}, playedChart{"not in the library", 1, 5})
	got := s.recent(t)
	if len(got.Songs) != 1 || got.Songs[0].Song.Title != "Packed" || !got.Songs[0].NewBest || got.Songs[0].Score.Score != 700 ||
		got.Unmatched != 1 || got.Pending != 0 {
		t.Fatalf("a new chart: %+v", got)
	}

	s.save(t, 2, playedChart{looseChart, 6, 1000}, playedChart{packedNotes, 1, 700})
	got = s.recent(t)
	if len(got.Songs) != 2 {
		t.Fatalf("a replay: %+v", got)
	}
	first := got.Songs[0]
	if first.Song.Title != "Loose" || first.Song.Artist != "Band" || first.Song.Charter != "" || first.Plays != 6 ||
		first.NewBest || first.Score.Score != 1000 || !first.PlayedAt.After(got.Songs[1].PlayedAt) {
		t.Errorf("newest: %+v %+v", first, first.Score)
	}
	// Only what is shown is stripped.
	songs, err := s.store.ListSongsByGame(context.Background(), "clone-hero")
	if err != nil {
		t.Fatal(err)
	}
	for _, song := range songs {
		if song.FilePath == "Loose" && song.Title != "<color=orange>Loose</color>" {
			t.Errorf("the catalog was rewritten: %q", song.Title)
		}
	}
	if data, err := os.ReadFile(filepath.Join(s.root, "Loose", "song.ini")); err != nil || string(data) != taggedIni {
		t.Errorf("song.ini was rewritten: %q %v", data, err)
	}

	wantStatus(t, send(s.h, "GET", gameURL+"scores/recent", "", ""), 401)
	wantStatus(t, send(s.h, "POST", gameURL+"scores/recent", s.admin, ""), 405)
}

func TestScoredFilter(t *testing.T) {
	s := scoreSetup(t)
	write(t, filepath.Join(s.root, "Loose", "song.ini"), taggedIni)
	if _, err := scanner.ScanAndSync(context.Background(), s.store, "clone-hero", s.root); err != nil {
		t.Fatal(err)
	}
	type reply struct {
		Songs        []manifestSong `json:"songs"`
		Total        int            `json:"total"`
		LibraryTotal int            `json:"library_total"`
		Pending      int            `json:"pending"`
		ScoreStatus  scores.Status  `json:"score_status"`
	}
	list := func(query string) reply {
		return decode[reply](t, send(s.h, "GET", gameURL+"manifest?page=1&page_size=10"+query, s.user, ""), 200)
	}
	if got := list("&scored=1"); got.Total != 0 || got.LibraryTotal != 3 || got.ScoreStatus != scores.StatusMissing {
		t.Errorf("without a file: %+v", got)
	}
	s.save(t, 0, playedChart{looseChart, 5, 1000}, playedChart{packedNotes, 1, 700})
	got := list("&scored=1")
	if got.Total != 2 || got.LibraryTotal != 3 || got.Pending != 0 || got.ScoreStatus != scores.StatusOK ||
		got.Songs[0].Title != "Loose" || got.Songs[1].Title != "Packed" {
		t.Errorf("scored: %+v", got)
	}
	// The filter and all songs see the names as shown, in their order.
	if got := list("&scored=1&q=band"); got.Total != 1 || got.Songs[0].Title != "Loose" {
		t.Errorf("by shown name: %+v", got)
	}
	if got := list(""); got.Total != 3 || got.Songs[0].Title != "Loose" || got.Songs[1].Title != "Packed" {
		t.Errorf("all: %+v", got)
	}
	if got := list("&q=color"); got.Total != 0 {
		t.Errorf("markup matched: %+v", got)
	}
}

func TestSearchAndPlaysShowPlainNames(t *testing.T) {
	result := providers.SearchResult{ProviderID: "fake", ProviderSongID: "1", Title: "<b>Song</b>", Artist: "<#00ff00>Band",
		Album: "<i>Album</i>", Charter: "<color=red>Charter</color>"}
	h, _, _ := setupSearch(t, spyProvider{page: providers.SearchPage{Results: []providers.SearchResult{result}}})
	got := decode[searchResponse](t, request(h, "GET", gameURL+"search?q=a"), 200).Results[0]
	if got.Title != "Song" || got.Artist != "Band" || got.Album != "Album" || got.Charter != "Charter" {
		t.Errorf("search: %+v", got)
	}

	s := scoreSetup(t)
	if err := s.store.RecordPlay(context.Background(), db.Play{GameID: "clone-hero", DeviceName: "PC",
		Title: "<b>Song</b>", Artist: "<i>Band</i>", Charter: "<color=red>C"}); err != nil {
		t.Fatal(err)
	}
	plays := decode[struct{ Plays []playView }](t, send(s.h, "GET", gameURL+"plays", s.user, ""), 200)
	if p := plays.Plays[0]; p.Title != "Song" || p.Artist != "Band" || p.Charter != "C" {
		t.Errorf("plays: %+v", p)
	}
}
