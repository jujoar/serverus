package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"serverus/internal/mesh"
)

// PauseBulkDelete stores a deletion batch and alerts the admins.
func (d *DB) PauseBulkDelete(ctx context.Context, source, peerNodeID string, items []BulkItem) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("pause bulk delete: %w", err)
	}
	defer tx.Rollback()
	if err := pauseBulkDelete(ctx, tx, source, peerNodeID, items); err != nil {
		return err
	}
	return tx.Commit()
}

func pauseBulkDelete(ctx context.Context, x execer, source, peerNodeID string, items []BulkItem) error {
	data, err := json.Marshal(items)
	if err == nil {
		_, err = x.ExecContext(ctx, `INSERT INTO pending_bulk_deletes
			(source, peer_node_id, song_keys_json, song_count, created_at) VALUES (?, ?, ?, ?, ?)`,
			source, peerNodeID, string(data), len(items), syncNow())
	}
	if err == nil {
		_, err = x.ExecContext(ctx, `INSERT INTO notifications (sync_id, target_role, kind, title, body, created_at)
			VALUES (?, 'admin', ?, ?, ?, ?)`, mesh.NewUUID(), KindBulkDeletePaused, "Bulk deletion paused",
			fmt.Sprintf("%d songs would be deleted (%s). Confirm or cancel the deletion.", len(items), source), syncNow())
	}
	if err != nil {
		return fmt.Errorf("pause bulk delete: %w", err)
	}
	return nil
}

const batchColumns = `id, source, peer_node_id, song_keys_json, song_count, status, created_at`

func scanBatch(row interface{ Scan(...any) error }) (BulkDelete, error) {
	var b BulkDelete
	var data, created string
	err := row.Scan(&b.ID, &b.Source, &b.PeerNodeID, &data, &b.Count, &b.Status, &created)
	if err == nil {
		b.CreatedAt = parseSyncTime(created)
		err = json.Unmarshal([]byte(data), &b.Songs)
	}
	return b, err
}

// PendingBulkDeletes returns the batches awaiting an admin, oldest first.
func (d *DB) PendingBulkDeletes(ctx context.Context) ([]BulkDelete, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT `+batchColumns+` FROM pending_bulk_deletes
		WHERE status = 'pending' ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list bulk deletes: %w", err)
	}
	defer rows.Close()
	list := []BulkDelete{}
	for rows.Next() {
		b, err := scanBatch(rows)
		if err != nil {
			return nil, fmt.Errorf("scan bulk delete: %w", err)
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

// GetPendingBulkDelete returns a batch still pending; the bool is false otherwise.
func (d *DB) GetPendingBulkDelete(ctx context.Context, id int64) (BulkDelete, bool, error) {
	b, err := scanBatch(d.db.QueryRowContext(ctx,
		`SELECT `+batchColumns+` FROM pending_bulk_deletes WHERE id = ? AND status = 'pending'`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return BulkDelete{}, false, nil
	}
	if err != nil {
		return BulkDelete{}, false, fmt.Errorf("get bulk delete %d: %w", id, err)
	}
	return b, true, nil
}

// CloseBulkDelete marks a batch confirmed or cancelled.
func (d *DB) CloseBulkDelete(ctx context.Context, id int64, status string) error {
	if _, err := d.db.ExecContext(ctx,
		`UPDATE pending_bulk_deletes SET status = ? WHERE id = ?`, status, id); err != nil {
		return fmt.Errorf("close bulk delete %d: %w", id, err)
	}
	return nil
}

// SetSongModified changes when a song's content counts as last changed.
func (d *DB) SetSongModified(ctx context.Context, songID int64, at time.Time) error {
	if _, err := d.db.ExecContext(ctx,
		`UPDATE songs SET modified_at = ? WHERE id = ?`, formatSyncTime(at), songID); err != nil {
		return fmt.Errorf("set song %d modified time: %w", songID, err)
	}
	return nil
}
