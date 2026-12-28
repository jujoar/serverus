package syncer_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
)

var farFuture = time.Now().Add(time.Hour)

func TestSyncReceivesSongs(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("One")
	if err := os.WriteFile(filepath.Join(a.root, "Two.sng"), []byte("sng bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.scan()
	b.sync()
	b.want("One", "Two.sng")

	got, _ := b.store.ListSongsByGame(ctx, game)
	want, _ := a.store.ListSongsByGame(ctx, game)
	for i := range want {
		if got[i].FileHash != want[i].FileHash || got[i].Title != want[i].Title ||
			!got[i].ModifiedAt.Equal(want[i].ModifiedAt) {
			t.Errorf("song %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
	if p := b.sy.Progress(); p.Running || p.Percent != 100 || p.Processed != 2 || p.Total != 2 || p.LastError != "" {
		t.Errorf("progress = %+v", p)
	}
	if left, _ := filepath.Glob(filepath.Join(b.root, ".serverus-*")); len(left) != 0 {
		t.Errorf("temp files left: %v", left)
	}
	peers, _ := b.store.ListPeers(ctx)
	if len(peers) != 1 || peers[0].NodeID != "node-a" || peers[0].Status != "online" || peers[0].LastSyncAt.IsZero() {
		t.Errorf("peers = %+v", peers)
	}
	if body := b.admin("GET", "/api/mesh/status", 200); !strings.Contains(body, `"percent":100`) {
		t.Errorf("status = %s", body)
	}
}

func TestSingleDeletionPropagates(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("Admin")
	a.addSong("Explorer")
	a.addSong("Keep")
	a.scan()
	b.sync()

	songs, _ := a.store.ListSongsByGame(ctx, game)
	for _, s := range songs {
		if s.FilePath == "Admin" {
			a.admin("DELETE", "/api/games/clone-hero/songs/"+strconv.FormatInt(s.ID, 10), 200)
		}
	}
	a.remove("Explorer") // noticed by the sync itself, without a manual rescan
	a.sync()
	a.want("Keep") // B still has both, but they must not come back
	b.sync()
	b.want("Keep")
	a.sync()
	a.want("Keep")

	// Putting a deleted song back by hand publishes it again.
	a.addSong("Admin")
	a.scan()
	b.sync()
	b.want("Admin", "Keep")
}

// bulk gives both nodes six songs, then deletes five of them on A by hand.
func bulk(t *testing.T) (a, b *node, all []string) {
	t.Helper()
	a, b = pair(t, config.SyncReadWrite)
	for i := range 6 {
		name := fmt.Sprintf("Song %d", i)
		a.addSong(name)
		all = append(all, name)
	}
	a.scan()
	b.sync()
	a.remove(all[:5]...)
	a.scan()

	batches := a.pending()
	if len(batches) != 1 || batches[0].Source != "local" || batches[0].Count != 5 {
		t.Fatalf("batches = %+v", batches)
	}
	if tombstones, _ := a.store.ListTombstones(ctx, time.Time{}); len(tombstones) != 0 {
		t.Fatalf("tombstones before confirmation: %+v", tombstones)
	}
	notes, _ := a.store.ListNotifications(ctx, "admin", "", 0)
	notes = slices.DeleteFunc(notes, func(n db.Notification) bool { return n.Kind == db.KindPeerJoined })
	if len(notes) != 1 || notes[0].Kind != "bulk_delete_paused" {
		t.Fatalf("notifications = %+v", notes)
	}
	b.sync()
	b.want(all...)
	a.sync()
	a.want(all[5]) // not restored while an admin decides
	return a, b, all
}

func resolvePath(n *node, action string) string {
	return fmt.Sprintf("/api/mesh/bulk-deletes/%d/%s", n.pending()[0].ID, action)
}

func TestBulkDeletionConfirmed(t *testing.T) {
	a, b, all := bulk(t)
	path := resolvePath(a, "confirm")
	a.admin("POST", path, 200)
	a.admin("POST", path, 404)

	// The receiving node has its own brake.
	b.sync()
	b.sync()
	b.want(all...)
	if batches := b.pending(); len(batches) != 1 || batches[0].Source != "peer" || batches[0].PeerNodeID != "node-a" {
		t.Fatalf("batches = %+v", batches)
	}
	b.admin("POST", resolvePath(b, "confirm"), 200)
	b.want(all[5])
	b.sync()
	a.sync()
	a.want(all[5])
	b.want(all[5])
}

func TestBulkDeletionCancelled(t *testing.T) {
	t.Run("on the node that deleted", func(t *testing.T) {
		a, b, all := bulk(t)
		a.admin("POST", resolvePath(a, "cancel"), 200)
		a.sync()
		a.want(all...)
		b.sync()
		b.want(all...)
	})
	t.Run("on the receiving node", func(t *testing.T) {
		a, b, all := bulk(t)
		a.admin("POST", resolvePath(a, "confirm"), 200)
		b.sync()
		b.admin("POST", resolvePath(b, "cancel"), 200)
		b.sync()
		b.want(all...)
		if len(b.pending()) != 0 {
			t.Fatalf("paused again: %+v", b.pending())
		}
		a.sync()
		a.want(all...)
	})
}
