package db

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

// cluster makes n plays of a device, one a second, going back from newest.
func playsOf(prefix, id, name string, n int, newest time.Time) []ClusterPlay {
	out := make([]ClusterPlay, n)
	for i := range out {
		at := newest.Add(-time.Duration(i) * time.Second).UTC().Format(playedAtFormat)
		out[i] = ClusterPlay{SyncID: fmt.Sprintf("%s-%d", prefix, i), GameID: "clone-hero", Title: prefix,
			DeviceID: id, DeviceName: name, PlayedAt: at, UpdatedAt: syncNow()}
	}
	return out
}

func TestPlayRetention(t *testing.T) {
	d, ctx := memory(t)
	now := time.Now()
	var plays []ClusterPlay
	plays = append(plays, playsOf("today", "a", "Desktop", 700, now.Add(-time.Minute))...)
	plays = append(plays, playsOf("old", "a", "Desktop", 530, now.Add(-48*time.Hour))...)
	// Rows from before IDs count with the device of their name.
	plays = append(plays, playsOf("legacy", "", "Desktop", 20, now.Add(-200*time.Hour))...)
	plays = append(plays, playsOf("ally", "b", "Ally", 520, now.Add(-48*time.Hour))...)
	plays = append(plays, playsOf("few", "c", "Phone", 3, now.Add(-999*time.Hour))...)
	count := func() map[string]int {
		t.Helper()
		all, err := d.ListPlaysByGame(ctx, "clone-hero", "", 0)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]int{}
		for _, p := range all {
			out[p.Title]++
		}
		return out
	}
	want := map[string]int{"today": 700, "old": 500, "ally": 500, "few": 3}
	// Twice: what was pruned must not come back to stay when a peer still has it.
	for range 2 {
		if err := d.MergeCluster(ctx, Cluster{Plays: plays}, nil); err != nil {
			t.Fatal(err)
		}
		if got := count(); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("kept %v, want %v", got, want)
		}
	}
	// The newest of the old ones stay.
	all, err := d.ListPlaysByGame(ctx, "clone-hero", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range all {
		if p.SyncID == "old-500" || p.SyncID == "ally-500" {
			t.Errorf("kept %s", p.SyncID)
		}
	}
	// A new play prunes too, and never one of the last day.
	if err := d.RecordPlay(ctx, Play{GameID: "clone-hero", Title: "today", DeviceID: "a", DeviceName: "Desktop"}); err != nil {
		t.Fatal(err)
	}
	if got := count(); got["today"] != 701 || got["old"] != 500 {
		t.Errorf("after a play: %v", got)
	}
}

func TestRecentPlayLogRetention(t *testing.T) {
	d, ctx := memory(t)
	var played []RecentPlay
	for i := range 620 {
		played = append(played, RecentPlay{MD5: "today", PlayedAt: time.Now().Add(-time.Duration(i) * time.Second).UnixMilli()})
	}
	for i := range 540 {
		played = append(played, RecentPlay{MD5: "old", PlayedAt: time.Now().Add(-48*time.Hour - time.Duration(i)*time.Second).UnixMilli()})
	}
	if err := d.SaveScoreSnapshot(ctx, "file", true, nil, played); err != nil {
		t.Fatal(err)
	}
	kept, err := d.RecentPlays(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, p := range kept {
		got[p.MD5]++
	}
	if got["today"] != 620 || got["old"] != 500 {
		t.Errorf("kept %v", got)
	}
}

// v1.3 sends plays without a device ID or a score, and ignores ours.
func TestPlaysOfOlderPeers(t *testing.T) {
	d, ctx := memory(t)
	old := `{"play_history":[{"SyncID":"s1","GameID":"clone-hero","SongPath":"","Title":"T","Artist":"A",` +
		`"Charter":"","DeviceName":"pc","PlayedAt":"2026-01-01 10:00:00","UpdatedAt":"2026-01-01T10:00:00.000000000Z"}]}`
	merge := func(text string) Play {
		t.Helper()
		var c Cluster
		if err := json.Unmarshal([]byte(text), &c); err != nil {
			t.Fatal(err)
		}
		if err := d.MergeCluster(ctx, c, nil); err != nil {
			t.Fatal(err)
		}
		all, err := d.ListPlaysByGame(ctx, "clone-hero", "", 0)
		if err != nil || len(all) != 1 {
			t.Fatalf("plays %+v, %v", all, err)
		}
		return all[0]
	}
	if p := merge(old); p.DeviceID != "" || p.Score != "" {
		t.Errorf("from v1.3: %+v", p)
	}
	scored := `{"play_history":[{"SyncID":"s1","GameID":"clone-hero","Title":"T","DeviceName":"pc",` +
		`"PlayedAt":"2026-01-01 10:00:00","UpdatedAt":"2026-01-01T10:04:00.000000000Z",` +
		`"DeviceID":"n1","Score":"{\"score\":5}","NewBest":true}]}`
	if p := merge(scored); p.DeviceID != "n1" || p.Score != `{"score":5}` || !p.NewBest {
		t.Errorf("with the score: %+v", p)
	}
	// Relayed by a node that drops the fields, they stay.
	if p := merge(old); p.DeviceID != "n1" || p.Score == "" || !p.NewBest {
		t.Errorf("relayed: %+v", p)
	}
	// What a v1.3 node decodes.
	exported, err := d.ExportCluster(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(exported)
	if err != nil {
		t.Fatal(err)
	}
	var seen struct {
		Plays []struct{ SyncID, Title, DeviceName, PlayedAt string } `json:"play_history"`
	}
	if err := json.Unmarshal(raw, &seen); err != nil || len(seen.Plays) != 1 || seen.Plays[0].Title != "T" {
		t.Errorf("as v1.3 reads it: %+v %v", seen, err)
	}
}
