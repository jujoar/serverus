package db

import (
	"cmp"
	"context"
	"fmt"
	"time"
)

// Tombstone records a deletion, so that peers delete too instead of restoring.
type Tombstone struct {
	EntityType    string    `json:"entity_type"`
	EntityKey     string    `json:"entity_key"`
	DeletedAt     time.Time `json:"deleted_at"` // zero: now
	DeletedByNode string    `json:"deleted_by_node"`
}

// UpsertTombstone stores a deletion, keeping the newest one for an entity.
func (d *DB) UpsertTombstone(ctx context.Context, t Tombstone) error {
	_, err := d.db.ExecContext(ctx, `
		INSERT INTO tombstones (entity_type, entity_key, deleted_at, deleted_by_node)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(entity_type, entity_key) DO UPDATE SET
			deleted_at = excluded.deleted_at, deleted_by_node = excluded.deleted_by_node
		WHERE excluded.deleted_at > deleted_at`,
		t.EntityType, t.EntityKey, cmp.Or(formatSyncTime(t.DeletedAt), syncNow()), t.DeletedByNode)
	if err != nil {
		return fmt.Errorf("upsert tombstone %s %q: %w", t.EntityType, t.EntityKey, err)
	}
	return nil
}

// ListTombstones returns deletions after since (zero: all), oldest first.
func (d *DB) ListTombstones(ctx context.Context, since time.Time) ([]Tombstone, error) {
	rows, err := d.db.QueryContext(ctx, `
		SELECT entity_type, entity_key, deleted_at, deleted_by_node FROM tombstones
		WHERE deleted_at > ? ORDER BY deleted_at, entity_type, entity_key`, formatSyncTime(since))
	if err != nil {
		return nil, fmt.Errorf("list tombstones: %w", err)
	}
	defer rows.Close()

	list := []Tombstone{}
	for rows.Next() {
		var t Tombstone
		var at string
		if err := rows.Scan(&t.EntityType, &t.EntityKey, &at, &t.DeletedByNode); err != nil {
			return nil, fmt.Errorf("scan tombstone: %w", err)
		}
		t.DeletedAt = parseSyncTime(at)
		list = append(list, t)
	}
	return list, rows.Err()
}

// Peer is another node of the network.
type Peer struct {
	NodeID     string
	Name       string
	Address    string
	SyncMode   string // empty: read_write
	LastSeenAt time.Time
	LastSyncAt time.Time
	Status     string // empty: unknown
}

// UpsertPeer stores a peer by node ID. Zero times keep the stored ones.
func (d *DB) UpsertPeer(ctx context.Context, p Peer) error {
	_, err := d.db.ExecContext(ctx, `
		INSERT INTO peers (node_id, name, address, sync_mode, last_seen_at, last_sync_at, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(node_id) DO UPDATE SET name = excluded.name, address = excluded.address,
			sync_mode = excluded.sync_mode, status = excluded.status,
			last_seen_at = COALESCE(NULLIF(excluded.last_seen_at, ''), last_seen_at),
			last_sync_at = COALESCE(NULLIF(excluded.last_sync_at, ''), last_sync_at)`,
		p.NodeID, p.Name, p.Address, cmp.Or(p.SyncMode, "read_write"),
		formatSyncTime(p.LastSeenAt), formatSyncTime(p.LastSyncAt), cmp.Or(p.Status, "unknown"))
	if err != nil {
		return fmt.Errorf("upsert peer %q: %w", p.NodeID, err)
	}
	return nil
}

// ListPeers returns all peers ordered by name.
func (d *DB) ListPeers(ctx context.Context) ([]Peer, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT node_id, name, address, sync_mode,
		last_seen_at, last_sync_at, status FROM peers ORDER BY name, node_id`)
	if err != nil {
		return nil, fmt.Errorf("list peers: %w", err)
	}
	defer rows.Close()

	list := []Peer{}
	for rows.Next() {
		var p Peer
		var seen, synced string
		if err := rows.Scan(&p.NodeID, &p.Name, &p.Address, &p.SyncMode, &seen, &synced, &p.Status); err != nil {
			return nil, fmt.Errorf("scan peer: %w", err)
		}
		p.LastSeenAt, p.LastSyncAt = parseSyncTime(seen), parseSyncTime(synced)
		list = append(list, p)
	}
	return list, rows.Err()
}

// DeletePeer forgets a peer; a missing one is not an error.
func (d *DB) DeletePeer(ctx context.Context, nodeID string) error {
	if _, err := d.db.ExecContext(ctx, `DELETE FROM peers WHERE node_id = ?`, nodeID); err != nil {
		return fmt.Errorf("delete peer %q: %w", nodeID, err)
	}
	return nil
}
