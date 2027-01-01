package db

import (
	"fmt"
	"testing"
	"time"

	"serverus/internal/scores"
)

// The retention rule holds for a whole scores.db read again and again.
func TestImportPlays(t *testing.T) {
	d, ctx := memory(t)
	now := time.Now()
	var plays []ImportedPlay
	for i := range 620 {
		ago := 48*time.Hour + time.Duration(i)*time.Minute
		if i < 20 {
			ago = time.Duration(i) * time.Minute // the last day, all kept
		}
		plays = append(plays, ImportedPlay{SyncID: fmt.Sprintf("yarg-%d", i), Play: Play{GameID: "clone-hero",
			SourceGame: scores.YARG, Title: "t", DeviceName: "PC", PlayedAt: now.Add(-ago)}})
	}
	for range 2 {
		if err := d.ImportPlays(ctx, plays); err != nil {
			t.Fatal(err)
		}
	}
	got, err := d.ListPlaysByGame(ctx, "clone-hero", "", 0)
	if err != nil || len(got) != 20+keptPlays {
		t.Fatalf("%d plays, %v", len(got), err)
	}
	if got[0].SourceGame != scores.YARG || got[0].SyncID != "yarg-0" || got[len(got)-1].SyncID != "yarg-519" {
		t.Errorf("newest %+v, oldest %q", got[0], got[len(got)-1].SyncID)
	}

	// The device of a play read before the node had an ID is filled in, once.
	plays[0].DeviceID = "node-1"
	if err := d.ImportPlays(ctx, plays[:1]); err != nil {
		t.Fatal(err)
	}
	plays[0].DeviceID = "node-2"
	if err := d.ImportPlays(ctx, plays[:1]); err != nil {
		t.Fatal(err)
	}
	if got, err := d.ListPlaysByGame(ctx, "clone-hero", "", 1); err != nil || got[0].DeviceID != "node-1" {
		t.Errorf("%+v %v", got, err)
	}
}
