package syncer_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/recycle"
)

// deleteByAPI deletes a song as the Library view does.
func (n *node) deleteByAPI(name string) {
	n.t.Helper()
	songs, err := n.store.ListSongsByGame(ctx, game)
	if err != nil {
		n.t.Fatal(err)
	}
	i := slices.IndexFunc(songs, func(s db.Song) bool { return s.FilePath == name })
	if i < 0 {
		n.t.Fatalf("%s has no %s", n.cfg.NodeID, name)
	}
	n.admin("DELETE", fmt.Sprintf("/api/games/%s/songs/%d", game, songs[i].ID), http.StatusOK)
}

func (n *node) tombstonesOf(name string) (found []db.Tombstone) {
	n.t.Helper()
	all, err := n.store.ListTombstones(ctx, time.Time{})
	if err != nil {
		n.t.Fatal(err)
	}
	for _, t := range all {
		if t.EntityKey == db.SongKey(game, name) {
			found = append(found, t)
		}
	}
	return found
}

// shared is a song that two nodes both have.
func shared(t *testing.T) (a, b *node) {
	a, b = pair(t, config.SyncReadWrite)
	a.addSong("Song")
	a.addSong("Other")
	a.scan()
	b.sync()
	b.want("Song", "Other")
	return a, b
}

func settle(a, b *node) {
	for range 2 {
		a.sync()
		b.sync()
	}
}

func TestSyncedDeletionUsesEachNodesBin(t *testing.T) {
	a, b := shared(t)
	a.deleteByAPI("Song")
	b.sync()
	b.want("Other")
	if !bin.holds(filepath.Join(a.root, "Song")) || !bin.holds(filepath.Join(b.root, "Song")) {
		t.Fatal("a deletion did not go to the bin")
	}

	b.cfg.DeleteMode = config.DeletePermanent
	a.deleteByAPI("Other")
	b.sync()
	b.want()
	if !bin.holds(filepath.Join(a.root, "Other")) || bin.holds(filepath.Join(b.root, "Other")) {
		t.Fatal("each node must follow its own setting")
	}
}

func TestRestoredSongComesBack(t *testing.T) {
	for _, on := range []string{"where it was deleted", "on the peer"} {
		t.Run(on, func(t *testing.T) {
			a, b := shared(t)
			a.deleteByAPI("Song")
			b.sync()
			b.want("Other")
			if len(a.tombstonesOf("Song")) == 0 || len(b.tombstonesOf("Song")) == 0 {
				t.Fatal("no tombstones")
			}

			from, to := a, b
			if on == "on the peer" {
				from, to = b, a
			}
			bin.restore(t, filepath.Join(from.root, "Song"))
			from.sync() // notices it without a manual rescan
			from.want("Song", "Other")
			if got := from.tombstonesOf("Song"); len(got) != 0 {
				t.Fatalf("tombstone not cleared: %+v", got)
			}
			to.sync()
			to.want("Song", "Other")
			if got := to.tombstonesOf("Song"); len(got) != 0 {
				t.Fatalf("the peer kept the tombstone: %+v", got)
			}
			settle(a, b) // and nothing deletes it again
			a.want("Song", "Other")
			b.want("Song", "Other")
		})
	}
}

// A deletion dated by a clock that runs ahead must still lose to the restore.
func TestRestoreBeatsAClockAhead(t *testing.T) {
	a, b := shared(t)
	a.deleteByAPI("Song")
	ahead := db.Tombstone{EntityType: db.EntitySong, EntityKey: db.SongKey(game, "Song"),
		DeletedAt: time.Now().Add(time.Hour), DeletedByNode: "node-b"}
	for _, n := range []*node{a, b} {
		if err := n.store.UpsertTombstone(ctx, ahead); err != nil {
			t.Fatal(err)
		}
	}
	b.sync()
	b.want("Other")

	bin.restore(t, filepath.Join(a.root, "Song"))
	a.scan()
	settle(a, b)
	a.want("Song", "Other")
	b.want("Song", "Other")
}

func TestDeletionWithoutABinKeepsTheSong(t *testing.T) {
	a, b := shared(t)
	saved := recycle.Trash
	t.Cleanup(func() { recycle.Trash = saved })
	recycle.Trash = func(path string) error {
		if filepath.Dir(path) == b.root {
			return fmt.Errorf("%w: it is on a network share", recycle.ErrUnavailable)
		}
		return saved(path)
	}
	a.deleteByAPI("Song")
	a.addSong("New")
	a.scan()
	for range 2 {
		b.sync() // no error, and the rest still syncs
		b.want("Song", "Other", "New")
	}
	told := 0
	notices, err := b.store.ListNotifications(ctx, db.RoleAdmin, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range notices {
		if n.Kind == db.KindRecycleUnavailable {
			told++
		}
	}
	if told != 1 {
		t.Errorf("admins told %d times", told)
	}
	a.sync()
	a.want("Other", "New") // the deleting node does not take it back

	b.cfg.DeleteMode = config.DeletePermanent
	b.sync()
	b.want("Other", "New")
	if _, err := os.Stat(filepath.Join(b.root, "Song")); !os.IsNotExist(err) {
		t.Error(err)
	}
}

func TestRestoreDuringAPausedBulkDelete(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	var names []string
	for i := range db.BulkDeleteThreshold {
		names = append(names, fmt.Sprintf("Song %d", i))
		a.addSong(names[i])
	}
	a.scan()
	b.sync()

	aside := t.TempDir()
	for _, name := range names {
		if err := os.Rename(filepath.Join(a.root, name), filepath.Join(aside, name)); err != nil {
			t.Fatal(err)
		}
	}
	a.scan()
	batches := a.pending()
	if len(batches) != 1 {
		t.Fatalf("batches %+v", batches)
	}
	for _, name := range names {
		if err := os.Rename(filepath.Join(aside, name), filepath.Join(a.root, name)); err != nil {
			t.Fatal(err)
		}
	}
	// Confirming after all must not record deletions of songs that are back.
	if err := a.sy.Resolve(ctx, batches[0].ID, true); err != nil {
		t.Fatal(err)
	}
	settle(a, b)
	a.want(names...)
	b.want(names...)
}
