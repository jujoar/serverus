package db

import (
	"path/filepath"
	"testing"
	"time"
)

// syncMeta returns the sync columns of the only row of a table.
func syncMeta(t *testing.T, d *DB, table string) (id, updated string) {
	t.Helper()
	// CAST stops the driver from turning DATETIME columns into time.Time.
	err := d.db.QueryRow(`SELECT sync_id, CAST(updated_at AS TEXT) FROM `+table).Scan(&id, &updated)
	if _, perr := time.Parse(syncTimeFormat, updated); err != nil || perr != nil || len(id) != 36 {
		t.Fatalf("%s: sync_id=%q updated_at=%q: %v %v", table, id, updated, err, perr)
	}
	return id, updated
}

func TestSyncMetadataOnWrites(t *testing.T) {
	d, ctx := memory(t)
	u := newUser(t, d, "ana")
	id, created := syncMeta(t, d, "users")
	for _, change := range []func() error{
		func() error { return d.SetUserActive(ctx, u.ID, false) },
		func() error { return d.UpdateUserRole(ctx, u.ID, RoleAdmin) },
		func() error { return d.ResetUserPassword(ctx, "ana", "new") },
	} {
		if err := change(); err != nil {
			t.Fatal(err)
		}
		newID, updated := syncMeta(t, d, "users")
		if newID != id || updated < created {
			t.Errorf("sync_id %q -> %q, updated_at %q -> %q", id, newID, created, updated)
		}
		created = updated
	}

	if err := d.CreateSongRequest(ctx, SongRequest{ID: "r", GameID: "g", RequestedBy: u.ID}); err != nil {
		t.Fatal(err)
	}
	syncMeta(t, d, "song_requests")
	if err := d.ReviewSongRequest(ctx, "r", RequestDenied, u.ID, ""); err != nil {
		t.Fatal(err)
	}
	syncMeta(t, d, "song_requests")
	if r, ok, err := d.GetSongRequest(ctx, "r"); err != nil || !ok || r.UpdatedAt.IsZero() {
		t.Errorf("request = %+v, %v", r, err)
	}
	if err := d.RecordPlay(ctx, Play{GameID: "g", Title: "t", DeviceName: "pc"}); err != nil {
		t.Fatal(err)
	}
	syncMeta(t, d, "play_history")

	a, err := d.CreateAccountRequest(ctx, "bob", "h", RoleUser)
	if err != nil || a.UpdatedAt.IsZero() {
		t.Fatalf("account request = %+v, %v", a, err)
	}
	syncMeta(t, d, "account_requests")
	if _, _, err := d.ApproveAccountRequest(ctx, a.ID, RoleUser, u.ID); err != nil {
		t.Fatal(err)
	}
	syncMeta(t, d, "account_requests")
	var missing int
	if err := d.db.QueryRow(`SELECT COUNT(*) FROM users WHERE sync_id = '' OR updated_at = ''`).Scan(&missing); err != nil || missing != 0 {
		t.Errorf("users without sync metadata: %d, %v", missing, err)
	}
}

func TestBackfillOnOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// Rows as written before migration 005.
	for _, q := range []string{
		`INSERT INTO users (id, username, password_hash, role) VALUES (1, 'ana', 'h', 'admin'), (2, 'bob', 'h', 'user')`,
		`INSERT INTO song_requests (id, game_id, provider_id, provider_song_id, requested_by, updated_at)
			VALUES ('r', 'g', 'p', 's', 1, '2025-03-04 05:06:07')`,
	} {
		if _, err := d.db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	d.Close()

	var first string
	for run := range 2 {
		if d, err = Open(path); err != nil {
			t.Fatal(err)
		}
		var ids, updated string
		if err := d.db.QueryRow(`SELECT group_concat(sync_id || updated_at) FROM users`).Scan(&ids); err != nil {
			t.Fatal(err)
		}
		var distinct int
		if err := d.db.QueryRow(`SELECT COUNT(DISTINCT sync_id) FROM users WHERE sync_id <> ''`).Scan(&distinct); err != nil || distinct != 2 {
			t.Fatalf("distinct sync_id = %d, %v", distinct, err)
		}
		if _, updated = syncMeta(t, d, "song_requests"); updated != "2025-03-04T05:06:07.000000000Z" {
			t.Errorf("old timestamp became %q", updated)
		}
		if run == 0 {
			first = ids
		} else if ids != first {
			t.Error("backfill is not idempotent")
		}
		d.Close()
	}
}

func TestTombstonesAndPeers(t *testing.T) {
	d, ctx := memory(t)
	old := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	newer := old.Add(100 * time.Millisecond)
	for _, at := range []time.Time{old, newer, old} {
		if err := d.UpsertTombstone(ctx, Tombstone{"song", "k", at, "n"}); err != nil {
			t.Fatal(err)
		}
	}
	list, err := d.ListTombstones(ctx, old)
	if err != nil || len(list) != 1 || !list[0].DeletedAt.Equal(newer) {
		t.Errorf("tombstones = %+v, %v", list, err)
	}
	if list, _ = d.ListTombstones(ctx, newer); len(list) != 0 {
		t.Errorf("since is not exclusive: %+v", list)
	}

	if err := d.UpsertPeer(ctx, Peer{NodeID: "p", Address: "http://a", LastSeenAt: old}); err != nil {
		t.Fatal(err)
	}
	if err := d.UpsertPeer(ctx, Peer{NodeID: "p", Address: "http://b", Status: "online"}); err != nil {
		t.Fatal(err)
	}
	peers, err := d.ListPeers(ctx)
	if err != nil || len(peers) != 1 || peers[0].Address != "http://b" || peers[0].SyncMode != "read_write" ||
		peers[0].Status != "online" || !peers[0].LastSeenAt.Equal(old) {
		t.Errorf("peers = %+v, %v", peers, err)
	}
	if err := d.DeletePeer(ctx, "p"); err != nil {
		t.Fatal(err)
	}
	if peers, _ = d.ListPeers(ctx); len(peers) != 0 {
		t.Errorf("peer not deleted: %+v", peers)
	}
}
