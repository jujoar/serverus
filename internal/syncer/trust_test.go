package syncer_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/mesh"
)

func TestReadOnlyNodeOnlyMirrors(t *testing.T) {
	a, b := pair(t, config.SyncReadOnly)
	a.addSong("One")
	a.addSong("Two")
	a.scan()
	b.sync()
	b.want("One", "Two")

	a.remove("One")
	a.scan()
	b.sync()
	b.want("Two")

	b.remove("Two")
	b.addSong("Mine")
	b.scan()
	b.admin("GET", "/api/mesh/status", 200) // creates a local admin
	a.sync()
	a.want("Two")
	if users, _ := a.store.ListUsers(ctx); len(users) != 0 {
		t.Errorf("took records from a read-only peer: %+v", users)
	}
	b.sync()
	b.want("Mine", "Two") // the mirror gets its deleted song back
}

func TestDuplicateUsernamesMerge(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	old, err := a.store.CreateUser(ctx, "Admin", "hash-a", db.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if _, err := b.store.CreateUser(ctx, "admin", "hash-b", db.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		b.sync()
		a.sync()
	}
	var syncIDs []string
	for _, n := range []*node{a, b} {
		c, err := n.store.ExportCluster(ctx)
		if err != nil || len(c.Users) != 1 || c.Users[0].PasswordHash != "hash-b" {
			t.Fatalf("%s users = %+v err=%v", n.cfg.NodeID, c.Users, err)
		}
		syncIDs = append(syncIDs, c.Users[0].SyncID)
	}
	if syncIDs[0] != syncIDs[1] {
		t.Fatalf("sync IDs differ: %v", syncIDs)
	}

	// A deleted user goes from the peers too.
	extra, err := a.store.CreateUser(ctx, "guest", "hash", db.RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	b.sync()
	time.Sleep(5 * time.Millisecond)
	if err := a.store.DeleteUser(ctx, extra.ID); err != nil {
		t.Fatal(err)
	}
	a.sync() // B still has the user, which must not come back
	b.sync()
	for _, n := range []*node{a, b} {
		if users, _ := n.store.ListUsers(ctx); len(users) != 1 || users[0].Username != old.Username && users[0].Username != "admin" {
			t.Errorf("%s users = %+v", n.cfg.NodeID, users)
		}
	}
}

func TestTamperedResponseIsRejected(t *testing.T) {
	a, b := pair(t, config.SyncReadWrite)
	a.addSong("One")
	a.scan()
	if _, err := a.store.CreateUser(ctx, "admin", "hash", db.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	b.addSong("Mine")
	b.scan()

	target, _ := url.Parse(a.url)
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ModifyResponse = func(r *http.Response) error {
		body, err := io.ReadAll(r.Body)
		body = bytes.Replace(body, []byte(`"tombstones":[`), []byte(`"tombstones":[{"entity_type":"song",`+
			`"entity_key":"clone-hero/Mine","deleted_at":"2999-01-01T00:00:00Z","deleted_by_node":"x"}`), 1)
		r.Body, r.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
		r.Header.Del("Content-Length")
		return err
	}
	attacker := httptest.NewServer(proxy)
	defer attacker.Close()
	b.cfg.Peers = []string{attacker.URL}

	if err := b.sy.SyncNow(ctx); err == nil {
		t.Fatal("tampered response accepted")
	}
	b.want("Mine")
	users, _ := b.store.ListUsers(ctx)
	tombstones, _ := b.store.ListTombstones(ctx, time.Time{})
	peers, _ := b.store.ListPeers(ctx)
	if len(users)+len(tombstones)+len(peers) != 0 || b.sy.Progress().LastError == "" {
		t.Fatalf("changed by a forged response: %v %v %v", users, tombstones, peers)
	}
}

func TestOwnAddressAndWrongKey(t *testing.T) {
	a := newNode(t, "node-a", config.SyncReadWrite, mesh.NewNetworkKey())
	a.cfg.Peers = []string{a.url}
	a.sync() // its own address is skipped without an error

	stranger := newNode(t, "node-c", config.SyncReadWrite, mesh.NewNetworkKey())
	a.cfg.Peers = []string{stranger.url}
	if err := a.sy.SyncNow(ctx); err == nil {
		t.Fatal("synced with a node of another key")
	}
}
