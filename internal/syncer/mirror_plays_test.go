package syncer_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
)

// A read-only handheld shares what was played on it, and nothing else of its own.
func TestReadOnlyPeerSharesOnlyItsPlays(t *testing.T) {
	a, b := pair(t, config.SyncReadOnly)
	a.addSong("Edited")
	a.addSong("Removed")
	a.scan()
	b.sync()
	b.want("Edited", "Removed")

	// On the mirror: a changed chart, a deleted song, a user, and plays of its
	// own, of another device and of none.
	notes := filepath.Join(b.root, "Edited", "notes.chart")
	if err := os.WriteFile(notes, []byte("changed on the mirror"), 0o644); err != nil {
		t.Fatal(err)
	}
	b.remove("Removed")
	b.scan()
	if _, err := b.store.CreateUser(ctx, "mirror-user", "hash", db.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	for title, id := range map[string]string{"own": "node-b", "others": "node-c", "unknown": ""} {
		if err := b.store.RecordPlay(ctx, db.Play{GameID: game, Title: title, DeviceID: id, DeviceName: "Ally", Score: `{"score":1}`}); err != nil {
			t.Fatal(err)
		}
	}

	for range 2 {
		a.sync()
	}
	plays, err := a.store.ListPlaysByGame(ctx, game, "", 0)
	if err != nil || len(plays) != 1 || plays[0].Title != "own" || plays[0].DeviceID != "node-b" || plays[0].Score == "" {
		t.Fatalf("plays %+v, %v", plays, err)
	}
	a.want("Edited", "Removed")
	if got, err := os.ReadFile(filepath.Join(a.root, "Edited", "notes.chart")); err != nil || string(got) != "notes of Edited" {
		t.Errorf("the mirror changed a song: %q %v", got, err)
	}
	users, _ := a.store.ListUsers(ctx)
	tombstones, _ := a.store.ListTombstones(ctx, time.Time{})
	if len(users) != 0 || len(tombstones) != 0 {
		t.Errorf("users %+v, tombstones %+v", users, tombstones)
	}
}
