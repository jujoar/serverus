package db

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
	"time"

	"serverus/internal/scores"
)

const (
	poorRun = `{"instrument":"guitar","score":10,"player":"a"}`
	richRun = `{"instrument":"guitar","score":10,"player":"a","notes_hit":9,"notes_missed":1,"band_score":30,"match":"m1"}`
)

func lineupPlay(score string) ClusterPlay {
	return ClusterPlay{SyncID: "yarg-1", GameID: "clone-hero", Title: "t", DeviceName: "PC", DeviceID: "node",
		PlayedAt: time.Now().UTC().Format(playedAtFormat), UpdatedAt: "2", Score: score, SourceGame: scores.YARG}
}

// v1.5 and older nodes keep and relay a run as the text it arrived as. The richer
// run of v1.6 replaces the poorer one, never the reverse.
func TestLineupSyncWithOlderPeers(t *testing.T) {
	for name, order := range map[string][]string{
		"the richer arrives second": {poorRun, richRun},
		"the poorer arrives second": {richRun, poorRun},
		"an older relay blanks it":  {richRun, ""},
		"it arrives after a blank":  {"", richRun},
	} {
		d, ctx := memory(t)
		for _, run := range order {
			if err := d.MergeCluster(ctx, Cluster{Plays: []ClusterPlay{lineupPlay(run)}}, nil); err != nil {
				t.Fatal(err)
			}
		}
		got, err := d.ExportCluster(ctx)
		if err != nil || len(got.Plays) != 1 || got.Plays[0].Score != richRun {
			t.Errorf("%s: %+v %v", name, got.Plays, err)
		}
	}
}

// Nothing new travels outside the run: a play has the fields it had in v1.5.
func TestClusterPlayFieldsAreUnchanged(t *testing.T) {
	data, err := json.Marshal(lineupPlay(richRun))
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	want := []string{"Artist", "Charter", "DeviceID", "DeviceName", "GameID", "NewBest", "PlayedAt", "Score",
		"SongPath", "SyncID", "Title", "UpdatedAt", "source_game"}
	if got := slices.Sorted(maps.Keys(fields)); !slices.Equal(got, want) {
		t.Errorf("fields %v", got)
	}
	// A v1.5 node reads the run into fewer fields and ignores the rest.
	var older struct {
		Instrument string `json:"instrument"`
		Score      int    `json:"score"`
		Player     string `json:"player"`
	}
	if err := json.Unmarshal([]byte(richRun), &older); err != nil || older.Score != 10 || older.Player != "a" {
		t.Errorf("%+v %v", older, err)
	}
}

// A play published by v1.5 gets the richer run when its scores.db is read again,
// once, and keeps it.
func TestImportPlaysEnrichesOnce(t *testing.T) {
	d, ctx := memory(t)
	play := ImportedPlay{SyncID: "yarg-1", Play: Play{GameID: "clone-hero", SourceGame: scores.YARG, Title: "t",
		DeviceID: "node", DeviceName: "PC", PlayedAt: time.Now(), Score: poorRun}}
	for _, step := range []struct{ run, want string }{{poorRun, poorRun}, {richRun, richRun}, {poorRun, richRun}} {
		play.Score = step.run
		if err := d.ImportPlays(ctx, []ImportedPlay{play}); err != nil {
			t.Fatal(err)
		}
		got, err := d.ListPlaysByGame(ctx, "clone-hero", "", 0)
		if err != nil || len(got) != 1 || got[0].Score != step.want {
			t.Errorf("after %s: %+v %v", step.run, got, err)
		}
	}
}
