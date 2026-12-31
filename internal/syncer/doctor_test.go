package syncer_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
)

const songsURL = "/api/games/clone-hero/songs/"

func (n *node) song(path string) db.Song {
	n.t.Helper()
	list, err := n.store.ListSongsByGame(ctx, game)
	if err != nil {
		n.t.Fatal(err)
	}
	for _, s := range list {
		if s.FilePath == path {
			return s
		}
	}
	n.t.Fatalf("%s has no song at %q", n.cfg.NodeID, path)
	return db.Song{}
}

func (n *node) move(from, to string) {
	n.t.Helper()
	n.send("POST", fmt.Sprintf("%s%d/move", songsURL, n.song(from).ID), `{"folder":"`+to+`"}`, 200)
}

// binned reports whether this node sent anything to the Recycle Bin.
func (n *node) binned() bool {
	bin.mu.Lock()
	defer bin.mu.Unlock()
	for path := range bin.items {
		if strings.HasPrefix(path, n.root) {
			return true
		}
	}
	return false
}

func TestRenameMovesOnPeers(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("One")
	a.scan()
	b.sync()
	before := b.song("One")

	a.move("One", "Pack/Renamed")
	b.sync()
	b.want("Pack/Renamed")
	if after := b.song("Pack/Renamed"); after.ID != before.ID || after.FileHash != before.FileHash {
		t.Errorf("not moved: %+v then %+v", before, after)
	}
	if b.binned() {
		t.Error("the peer used the Recycle Bin for a rename")
	}
	a.sync()
	a.want("Pack/Renamed")

	// And back again, which must outlive the deletion of the first name.
	a.move("Pack/Renamed", "One")
	b.sync()
	a.sync()
	b.sync()
	a.want("One")
	b.want("One")
	if b.binned() {
		t.Error("the peer used the Recycle Bin for a rename")
	}
	if _, err := os.Stat(filepath.Join(b.root, "Pack")); !os.IsNotExist(err) {
		t.Errorf("empty pack left on the peer: %v", err)
	}
}

func TestRenameByCaseOnly(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("song")
	a.scan()
	b.sync()
	a.move("song", "Song")
	b.sync()
	a.sync()
	b.sync()
	a.want("Song")
	b.want("Song")
}

func TestManyRenamesDoNotPause(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	var want []string
	for i := range db.BulkDeleteThreshold + 1 {
		a.addSong(fmt.Sprint("Song ", i))
		want = append(want, fmt.Sprint("Moved/Song ", i))
	}
	a.scan()
	b.sync()
	for i := range want {
		a.move(fmt.Sprint("Song ", i), want[i])
	}
	b.sync()
	if len(b.pending()) != 0 {
		t.Fatalf("renames paused as deletions: %+v", b.pending())
	}
	b.want(want...)
}

func TestEditPropagates(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("One")
	a.scan()
	b.sync()
	url := fmt.Sprintf("%s%d/ini", songsURL, a.song("One").ID)
	a.send("PATCH", url, `{"fields":{"name":"Better","year":"1999"}}`, 200)
	b.sync()
	if got := b.song("One"); got.Title != "Better" || got.Year != "1999" || got.FileHash != a.song("One").FileHash {
		t.Errorf("peer has %+v", got)
	}
	a.sync()
	if got := a.song("One"); got.Title != "Better" {
		t.Errorf("the edit was undone: %+v", got)
	}
}

func TestDoctorDeletionPropagates(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("Keep")
	a.addSong("Extra")
	a.scan()
	b.sync()
	body := a.send("POST", "/api/games/clone-hero/doctor/delete", `{"paths":["Extra"],"mode":"recycle"}`, 200)
	var reply struct{ Results []struct{ Status string } }
	if err := json.Unmarshal([]byte(body), &reply); err != nil || len(reply.Results) != 1 || reply.Results[0].Status != "deleted" {
		t.Fatalf("%s %v", body, err)
	}
	if !a.binned() {
		t.Error("not moved to the bin")
	}
	b.sync()
	a.sync()
	a.want("Keep")
	b.want("Keep")
	if tombstones, _ := a.store.ListTombstones(ctx, time.Time{}); len(tombstones) != 2 { // path and hash
		t.Errorf("tombstones %+v", tombstones)
	}
}
