package syncer_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/setlists"
	"serverus/internal/yarg"
)

var sha1A, sha1B = strings.Repeat("A1", 20), strings.Repeat("B2", 20)

// keepPlaylists is keepSetlists with a YARG playlists folder too.
func keepPlaylists(t *testing.T, n *node) (dir string, manager *setlists.Manager) {
	t.Helper()
	dir = filepath.Join(t.TempDir(), yarg.PlaylistsName)
	_, manager = keepSetlists(n)
	manager.SetYARG(func() string { return dir })
	return dir, manager
}

func wantPlaylist(t *testing.T, dir, name, id string, hashes ...string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, yarg.FileName(name, id)))
	if err != nil {
		t.Fatal(err)
	}
	p, err := yarg.Parse(data)
	if err != nil || p.ID != id || !slices.Equal(p.SongHashes, hashes) {
		t.Fatalf("%+v %v, want %v", p, err, hashes)
	}
}

func TestReadOnlyMirrorWritesYargPlaylists(t *testing.T) {
	a, b := pair(t, config.SyncReadOnly)
	dirA, filesA := keepPlaylists(t, a)
	dirB, _ := keepPlaylists(t, b)
	// Neither has a playlists folder yet; it is made where its parent is there.
	made, err := a.store.CreateSetlist(ctx, game, "Party", a.cfg.NodeID, []db.SetlistItem{
		{MD5: md5A, SHA1: sha1A, Speed: 100}, {MD5: md5B, Speed: 150}})
	if err != nil {
		t.Fatal(err)
	}
	filesA.Refresh(ctx)
	b.sync()
	wantPlaylist(t, dirA, "Party", made.ID, sha1A)
	wantPlaylist(t, dirB, "Party", made.ID, sha1A)

	// A learns the second SHA-1 without changing the setlist: the mirror takes it.
	made.Items[1].SHA1 = sha1B
	if err := a.store.FillSetlistHashes(ctx, made.ID, made.Items); err != nil {
		t.Fatal(err)
	}
	b.sync()
	if got := b.setlists()[0]; got.Items[1].SHA1 != sha1B || got.UpdatedAt != made.UpdatedAt {
		t.Fatalf("%+v", got)
	}
	wantPlaylist(t, dirB, "Party", made.ID, sha1A, sha1B)

	// Charts rewritten on A reach the mirror's playlist.
	next := strings.Repeat("C3", 20)
	if n, err := a.store.SwapSetlistHashes(ctx, map[string]string{sha1A: next}, a.cfg.NodeID); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	b.sync()
	wantPlaylist(t, dirB, "Party", made.ID, next, sha1B)

	if err := a.store.DeleteSetlist(ctx, made.ID, a.cfg.NodeID); err != nil {
		t.Fatal(err)
	}
	b.sync()
	if files, _ := filepath.Glob(filepath.Join(dirB, "*.json")); len(files) != 0 {
		t.Errorf("the mirror kept %v", files)
	}
}

func TestYargOnlySongsSync(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	// A song only YARG has named so far has no MD5.
	if _, err := a.store.CreateSetlist(ctx, game, "Yarg", a.cfg.NodeID, []db.SetlistItem{{SHA1: sha1A}}); err != nil {
		t.Fatal(err)
	}
	b.sync()
	got := b.setlists()
	if len(got) != 1 || len(got[0].Items) != 1 || got[0].Items[0].SHA1 != sha1A || got[0].Items[0].MD5 != "" {
		t.Fatalf("%+v", got)
	}
}
