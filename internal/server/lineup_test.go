package server

import (
	"os"
	"slices"
	"testing"
	"time"

	"serverus/internal/db"
	"serverus/internal/scores"
	"serverus/internal/yarg/yargtest"
)

// The players of one game of YARG come with each of its rows, read from a copy
// of scores.db, whatever the filters leave listed.
func TestYargLineup(t *testing.T) {
	s := scoreSetup(t)
	path := yargDB(t, s.yargBase)
	band := yargGame(1, time.Hour, looseChart, "a", 0)
	band.BandScore, band.BandStars = 15500, 6
	band.Scores = []yargtest.Score{
		{Player: "a", Instrument: 0, Difficulty: 4, Points: 6000, Stars: 4, Hit: 180, Missed: 20, Percent: 0.9},
		{Player: "b", Instrument: 1, Difficulty: 3, Points: 9500, Stars: 6, Hit: 300, FC: true, Percent: 1},
	}
	add(t, path, band, yargGame(2, 2*time.Hour, looseChart, "a", 100)) // the second alone
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	got := history(t, s.h, s.user, "")
	if got.Total != 3 {
		t.Fatalf("%+v", got.Plays)
	}
	for _, play := range got.Plays[:2] {
		if len(play.Players) != 2 {
			t.Fatalf("players: %+v", play.Players)
		}
		first, second := play.Players[0], play.Players[1]
		want := scores.Score{SourceGame: scores.YARG, Player: "Player b", Instrument: "bass", InstrumentID: 1,
			Difficulty: "hard", Score: 9500, Stars: 5, StarTier: "gold", Percent: 100, FullCombo: true, Speed: 100,
			NotesHit: 300, BandScore: 15500, BandStars: 5, BandStarTier: "gold", Match: play.Score.Match}
		if first != want {
			t.Errorf("first %+v, want %+v", first, want)
		}
		if second.Player != "Player a" || second.Instrument != "guitar" || second.Difficulty != "expert" ||
			second.NotesHit != 180 || second.NotesMissed != 20 || second.Percent != 90 || second.Match != first.Match {
			t.Errorf("second %+v", second)
		}
	}
	if alone := got.Plays[2]; alone.Players != nil || alone.Score.Match == got.Plays[0].Score.Match {
		t.Errorf("one player: %+v", alone)
	}
	if one := history(t, s.h, s.user, "?limit=1"); len(one.Plays) != 1 || len(one.Plays[0].Players) != 2 {
		t.Errorf("limit: %+v", one.Plays)
	}
	if after, err := os.ReadFile(path); err != nil || !slices.Equal(before, after) {
		t.Errorf("scores.db changed: %v", err)
	}

	// Rows of a v1.5 peer name no game: they stay as they are, one player each.
	old := func(id, player string) db.ClusterPlay {
		return db.ClusterPlay{SyncID: "yarg-" + id, GameID: "clone-hero", Title: "Peer song", DeviceName: "Deck",
			DeviceID: "deck-id", PlayedAt: time.Now().UTC().Format("2006-01-02 15:04:05"), SourceGame: scores.YARG,
			UpdatedAt: "1", Score: `{"instrument":"guitar","score":5,"player":"` + player + `"}`}
	}
	if err := s.store.MergeCluster(t.Context(), db.Cluster{Plays: []db.ClusterPlay{old("1", "x"), old("2", "y")}}, nil); err != nil {
		t.Fatal(err)
	}
	for _, play := range history(t, s.h, s.user, "?device=deck-id").Plays {
		if play.Players != nil || play.Score == nil || play.Score.NotesHit != 0 {
			t.Errorf("v1.5 row: %+v", play)
		}
	}
}
