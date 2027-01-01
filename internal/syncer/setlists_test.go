package syncer_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/setlists"
	"serverus/internal/syncer"
)

const (
	md5A = "0123456789abcdef0123456789abcdef"
	md5B = "fedcba9876543210fedcba9876543210"
)

// keepSetlists gives a node a setlists folder of its own, written after each sync.
func keepSetlists(n *node) (dir string, manager *setlists.Manager) {
	dir = filepath.Join(n.t.TempDir(), setlists.FolderName)
	manager = setlists.NewManager(n.store, nil, func() string { return dir }, func() string { return "" },
		func() bool { return n.cfg.SyncMode == config.SyncReadOnly })
	n.sy.SetAfterSync(manager.Refresh)
	return dir, manager
}

func (n *node) newSetlist(name string, hashes ...string) db.Setlist {
	n.t.Helper()
	var items []db.SetlistItem
	for _, h := range hashes {
		items = append(items, db.SetlistItem{MD5: h, Speed: 100, Title: "Title " + h[:2], Artist: "Band"})
	}
	s, err := n.store.CreateSetlist(ctx, game, name, n.cfg.NodeID, items)
	if err != nil {
		n.t.Fatal(err)
	}
	return s
}

func (n *node) editSetlist(id string, change func(*db.Setlist)) {
	n.t.Helper()
	if _, err := n.store.ChangeSetlist(ctx, id, n.cfg.NodeID, func(s *db.Setlist) error {
		change(s)
		return nil
	}); err != nil {
		n.t.Fatal(err)
	}
}

func (n *node) setlists() []db.Setlist {
	n.t.Helper()
	list, err := n.store.ListSetlists(ctx, false)
	if err != nil {
		n.t.Fatal(err)
	}
	return list
}

// wantFile checks the songs and speeds in a node's setlist file.
func wantFile(t *testing.T, dir, name string, want ...setlists.Entry) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	got, err := setlists.Parse(data)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("%s: %v %v, want %v", name, got, err, want)
	}
}

func TestSetlistsSyncBothWays(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	dirA, filesA := keepSetlists(a)
	dirB, filesB := keepSetlists(b)
	for _, dir := range []string{dirA, dirB} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	made := a.newSetlist("Rock", md5A)
	filesA.Refresh(ctx)
	b.sync()
	got := b.setlists()
	if len(got) != 1 || got[0].ID != made.ID || got[0].Items[0].Title != "Title 01" || got[0].UpdatedAt != made.UpdatedAt {
		t.Fatalf("%+v", got)
	}
	wantFile(t, dirB, "Rock.setlist", setlists.Entry{MD5: md5A, Speed: 100})

	// An edit on B, with order and speed, comes back to A.
	b.editSetlist(made.ID, func(s *db.Setlist) {
		s.Items = []db.SetlistItem{{MD5: md5B, Speed: 300}, s.Items[0]}
	})
	filesB.Refresh(ctx)
	a.sync()
	wantFile(t, dirA, "Rock.setlist", setlists.Entry{MD5: md5B, Speed: 300}, setlists.Entry{MD5: md5A, Speed: 100})
	if items := a.setlists()[0].Items; items[0].MD5 != md5B || items[0].Speed != 300 {
		t.Fatalf("%+v", items)
	}

	// Both edit before either syncs: the later one wins on both.
	a.editSetlist(made.ID, func(s *db.Setlist) { s.Name = "Older" })
	b.editSetlist(made.ID, func(s *db.Setlist) { s.Name = "Newer" })
	a.sync()
	b.sync()
	a.sync()
	for _, n := range []*node{a, b} {
		if name := n.setlists()[0].Name; name != "Newer" {
			t.Errorf("%s kept %q", n.cfg.NodeID, name)
		}
	}
	for _, dir := range []string{dirA, dirB} {
		if names, _ := filepath.Glob(filepath.Join(dir, "*.setlist")); len(names) != 1 || filepath.Base(names[0]) != "Newer.setlist" {
			t.Errorf("%s: %v", dir, names)
		}
	}

	// A deletion travels, removes the file, and an older copy does not undo it.
	if err := b.store.DeleteSetlist(ctx, made.ID, b.cfg.NodeID); err != nil {
		t.Fatal(err)
	}
	a.sync()
	b.sync()
	if len(a.setlists()) != 0 || len(b.setlists()) != 0 {
		t.Fatalf("came back: %+v %+v", a.setlists(), b.setlists())
	}
	if _, err := os.Stat(filepath.Join(dirA, "Newer.setlist")); !os.IsNotExist(err) {
		t.Errorf("A kept the file of a deleted setlist: %v", err)
	}
}

func TestReadOnlyMirrorTakesSetlistsAndGivesNone(t *testing.T) {
	a, b := pair(t, config.SyncReadOnly)
	dirB, filesB := keepSetlists(b)
	// Clone Hero is there on the mirror, but has no setlists folder yet.
	made := a.newSetlist("Party", md5A, md5B)
	own := b.newSetlist("Mirror only", md5A)
	filesB.Refresh(ctx)
	b.sync()
	wantFile(t, dirB, "Party.setlist", setlists.Entry{MD5: md5A, Speed: 100}, setlists.Entry{MD5: md5B, Speed: 100})

	// Whatever the mirror holds or changes stays on it.
	b.editSetlist(made.ID, func(s *db.Setlist) { s.Name = "Changed on the mirror" })
	a.sync()
	a.sync()
	if got := a.setlists(); len(got) != 1 || got[0].ID != made.ID || got[0].Name != "Party" {
		t.Fatalf("the mirror pushed: %+v (its own is %s)", got, own.ID)
	}

	if err := a.store.DeleteSetlist(ctx, made.ID, a.cfg.NodeID); err != nil {
		t.Fatal(err)
	}
	// A deletion that is later than the mirror's own change.
	b.sync()
	if _, err := os.Stat(filepath.Join(dirB, "Party.setlist")); !os.IsNotExist(err) {
		t.Errorf("the mirror kept the file: %v", err)
	}
}

// What v1.4 reads of a state, and sends: it knows nothing of setlists.
type oldState struct {
	NodeID        string                   `json:"node_id"`
	Songs         []syncer.Song            `json:"songs"`
	Users         []db.ClusterUser         `json:"users"`
	Plays         []db.ClusterPlay         `json:"play_history"`
	Notifications []db.ClusterNotification `json:"notifications"`
}

func TestSetlistsAndV14Peers(t *testing.T) {
	a, _ := pair(t, config.SyncReadWrite)
	a.newSetlist("Rock", md5A)
	cluster, err := a.store.ExportCluster(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sent, err := json.Marshal(syncer.State{NodeID: "node-a", Cluster: cluster})
	if err != nil {
		t.Fatal(err)
	}
	var old oldState
	if err := json.Unmarshal(sent, &old); err != nil || old.NodeID != "node-a" {
		t.Fatalf("a v1.4 node cannot read the state: %v", err)
	}
	// Its answer has no setlists, which must not remove any.
	reply, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	var state syncer.State
	if err := json.Unmarshal(reply, &state); err != nil || state.Setlists != nil {
		t.Fatalf("%+v %v", state.Setlists, err)
	}
	if err := a.store.MergeCluster(ctx, state.Cluster, state.Tombstones); err != nil {
		t.Fatal(err)
	}
	if got := a.setlists(); len(got) != 1 || len(got[0].Items) != 1 {
		t.Fatalf("%+v", got)
	}
}

func TestBadPeerSetlistsAreLeftOut(t *testing.T) {
	a, _ := pair(t, config.SyncReadWrite)
	good := db.Setlist{ID: "good", GameID: game, Name: "Good", UpdatedAt: "2026-01-02T03:04:05Z",
		Items: []db.SetlistItem{{MD5: md5A, Speed: 99999}}}
	bad := []db.Setlist{
		{ID: "hash", GameID: game, Name: "x", UpdatedAt: good.UpdatedAt, Items: []db.SetlistItem{{MD5: "../.."}}},
		{ID: "time", GameID: game, Name: "x", UpdatedAt: "yesterday"},
		{ID: "name", GameID: game, Name: " ", UpdatedAt: good.UpdatedAt},
		{ID: "", GameID: game, Name: "x", UpdatedAt: good.UpdatedAt},
	}
	if err := a.store.MergeCluster(ctx, db.Cluster{Setlists: append(bad, good)}, nil); err != nil {
		t.Fatal(err)
	}
	got := a.setlists()
	if len(got) != 1 || got[0].ID != "good" || got[0].Items[0].Speed != setlists.MaxSpeed {
		t.Fatalf("%+v", got)
	}
}
