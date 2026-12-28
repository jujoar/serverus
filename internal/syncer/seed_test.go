package syncer_test

import (
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
)

func TestReadOnlyPeerIsBackupSeed(t *testing.T) {
	a, b := pair(t, config.SyncReadOnly)
	a.addSong("Lost")
	a.addSong("Deleted")
	a.addSong("Shared")
	a.scan()
	b.sync()

	// A loses its drive contents without publishing any deletion.
	a.remove("Lost", "Shared")
	songs, _ := a.store.ListSongsByGame(ctx, game)
	for _, s := range songs {
		if s.FilePath != "Deleted" {
			if _, _, err := a.store.DeleteSong(ctx, game, s.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	tombstones, _ := a.store.ListTombstones(ctx, time.Time{})
	for _, tomb := range tombstones {
		t.Fatalf("unexpected tombstone %+v", tomb)
	}
	// A deletes one song on purpose; the mirror still has it.
	a.remove("Deleted")
	a.scan()
	// The mirror's own tombstone and records must not travel.
	if err := b.store.UpsertTombstone(ctx, db.Tombstone{EntityType: db.EntitySong,
		EntityKey: db.SongKey(game, "Shared"), DeletedAt: farFuture, DeletedByNode: "node-b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.store.CreateUser(ctx, "mirror-user", "hash", db.RoleAdmin); err != nil {
		t.Fatal(err)
	}

	a.sync()
	a.want("Lost", "Shared") // restored from the mirror; Deleted stays deleted
	got, _ := a.store.ListTombstones(ctx, time.Time{})
	users, _ := a.store.ListUsers(ctx)
	if len(got) == 0 || len(users) != 0 {
		t.Fatalf("tombstones %+v users %+v", got, users)
	}
	for _, tomb := range got {
		if tomb.DeletedByNode == "node-b" {
			t.Errorf("took a mirror tombstone: %+v", tomb)
		}
	}
}
