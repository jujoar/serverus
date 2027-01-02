package syncer_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"serverus/internal/auth"
	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/mesh"
	"serverus/internal/scanner"
	"serverus/internal/server"
	"serverus/internal/syncer"
)

const game = "clone-hero"

var ctx = context.Background()

// node is a real peer: its own songs folder, database, HTTP server and syncer.
type node struct {
	t     *testing.T
	cfg   *config.Config
	store *db.DB
	sy    *syncer.Syncer
	root  string
	url   string
}

func newNode(t *testing.T, id, syncMode, networkKey string) *node {
	t.Helper()
	root := t.TempDir()
	custom := filepath.Join(t.TempDir(), "Custom") // never that of whoever runs the test
	if err := os.Mkdir(custom, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Mode: config.ModeNode, NodeID: id, NodeName: id, NetworkID: "net",
		NetworkKey: networkKey, SyncMode: syncMode, CustomDir: custom,
		Server: &config.ServerConfig{SongsDirs: map[string]string{game: root}}}
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	sy := syncer.New(cfg, store, quiet)
	srv := httptest.NewServer(server.New(cfg, store, server.WithSyncer(sy), server.WithLogger(quiet)))
	t.Cleanup(srv.Close)
	return &node{t: t, cfg: cfg, store: store, sy: sy, root: root, url: srv.URL}
}

// pair returns two nodes of one network that know each other.
func pair(t *testing.T, modeB string) (a, b *node) {
	t.Helper()
	key := mesh.NewNetworkKey()
	a, b = newNode(t, "node-a", config.SyncReadWrite, key), newNode(t, "node-b", modeB, key)
	a.cfg.Peers, b.cfg.Peers = []string{b.url}, []string{a.url}
	return a, b
}

func (n *node) addSong(name string) {
	n.t.Helper()
	dir := filepath.Join(n.root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		n.t.Fatal(err)
	}
	for file, content := range map[string]string{
		"song.ini": "[song]\nname = " + name + "\nartist = Band\n", "notes.chart": "notes of " + name,
	} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
			n.t.Fatal(err)
		}
	}
}

func (n *node) remove(names ...string) {
	n.t.Helper()
	for _, name := range names {
		if err := os.RemoveAll(filepath.Join(n.root, name)); err != nil {
			n.t.Fatal(err)
		}
	}
}

func (n *node) scan() {
	n.t.Helper()
	if _, err := scanner.ScanAndSync(ctx, n.store, game, n.root); err != nil {
		n.t.Fatal(err)
	}
}

func (n *node) sync() {
	n.t.Helper()
	if err := n.sy.SyncNow(ctx); err != nil {
		n.t.Fatal(err)
	}
}

// songs lists the catalog, checking that the disk holds exactly the same.
func (n *node) songs() []string {
	n.t.Helper()
	list, err := n.store.ListSongsByGame(ctx, game)
	if err != nil {
		n.t.Fatal(err)
	}
	names := []string{}
	for _, s := range list {
		names = append(names, s.FilePath)
	}
	slices.Sort(names)
	found, err := scanner.ScanDir(game, n.root)
	if err != nil {
		n.t.Fatal(err)
	}
	disk := []string{}
	for _, s := range found {
		disk = append(disk, s.FilePath)
	}
	slices.Sort(disk)
	if !slices.Equal(names, disk) {
		n.t.Fatalf("%s: catalog %v, disk %v", n.cfg.NodeID, names, disk)
	}
	return names
}

func (n *node) want(names ...string) {
	n.t.Helper()
	slices.Sort(names)
	if got := n.songs(); !slices.Equal(got, names) {
		n.t.Fatalf("%s songs = %v, want %v", n.cfg.NodeID, got, names)
	}
}

func (n *node) pending() []db.BulkDelete {
	n.t.Helper()
	batches, err := n.store.PendingBulkDeletes(ctx)
	if err != nil {
		n.t.Fatal(err)
	}
	return batches
}

// admin calls an endpoint of the node as a freshly created admin.
func (n *node) admin(method, path string, status int) string {
	n.t.Helper()
	return n.send(method, path, "", status)
}

// send is admin with a request body.
func (n *node) send(method, path, content string, status int) string {
	n.t.Helper()
	user, ok, err := n.store.GetUserByUsername(ctx, "caller-"+n.cfg.NodeID)
	if err == nil && !ok {
		user, err = n.store.CreateUser(ctx, "caller-"+n.cfg.NodeID, "unused", db.RoleAdmin)
	}
	token := mesh.NewUUID()
	if err == nil {
		err = n.store.CreateSession(ctx, db.Session{TokenHash: auth.HashToken(token), UserID: user.ID,
			ExpiresAt: farFuture})
	}
	if err != nil {
		n.t.Fatal(err)
	}
	req, err := http.NewRequest(method, n.url+path, strings.NewReader(content))
	if err != nil {
		n.t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		n.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != status {
		n.t.Fatalf("%s %s = %d %s, want %d", method, path, resp.StatusCode, body, status)
	}
	return string(body)
}
