package db

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// MergeCluster applies a peer's records and user tombstones. It is idempotent,
// and the newest updated_at wins.
func (d *DB) MergeCluster(ctx context.Context, c Cluster, tombstones []Tombstone) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, t := range tombstones {
		if t.EntityType == EntityUser {
			if err := applyUserTombstone(ctx, tx, t); err != nil {
				return err
			}
		}
	}
	// users maps the peer's sync_id to the local row, which may be a merged one.
	users := map[string]int64{}
	for _, u := range c.Users {
		id, err := mergeUser(ctx, tx, u)
		if err != nil {
			return err
		}
		if id != 0 {
			users[u.SyncID] = id
		}
	}
	if err := mergeRecords(ctx, tx, c, users); err != nil {
		return err
	}
	if err := mergeSetlists(ctx, tx, c.Setlists); err != nil {
		return err
	}
	return tx.Commit()
}

// lastAdmin reports whether id is the only active admin.
func lastAdmin(ctx context.Context, tx *sql.Tx, id int64) (bool, error) {
	var only bool
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) = 1 AND MAX(id) = ?
		FROM users WHERE role = 'admin' AND active = 1`, id).Scan(&only)
	return only, err
}

func applyUserTombstone(ctx context.Context, tx *sql.Tx, t Tombstone) error {
	var id int64
	var updated string
	err := tx.QueryRowContext(ctx, `SELECT id, updated_at FROM users WHERE sync_id = ?`, t.EntityKey).Scan(&id, &updated)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return err
	case !t.DeletedAt.After(parseSyncTime(updated)):
		return nil // changed since it was deleted
	default:
		if only, err := lastAdmin(ctx, tx, id); err != nil || only {
			return err // never leave a node without an admin
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO tombstones (entity_type, entity_key, deleted_at, deleted_by_node)
		VALUES (?, ?, ?, ?) ON CONFLICT(entity_type, entity_key) DO UPDATE SET
		deleted_at = excluded.deleted_at, deleted_by_node = excluded.deleted_by_node
		WHERE excluded.deleted_at > deleted_at`,
		t.EntityType, t.EntityKey, formatSyncTime(t.DeletedAt), t.DeletedByNode)
	return err
}

// mergeUser returns the local ID of u, or 0 if it was skipped. Two users created
// offline with one username become one: it keeps the smaller sync_id, which every
// node picks alike, and the newest fields.
func mergeUser(ctx context.Context, tx *sql.Tx, u ClusterUser) (int64, error) {
	updated := parseSyncTime(u.UpdatedAt)
	if u.SyncID == "" || u.Username == "" || updated.IsZero() || (u.Role != RoleAdmin && u.Role != RoleUser) {
		return 0, nil
	}
	var deletedAt string
	err := tx.QueryRowContext(ctx, `SELECT deleted_at FROM tombstones
		WHERE entity_type = ? AND entity_key = ?`, EntityUser, u.SyncID).Scan(&deletedAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if deletedAt != "" && parseSyncTime(deletedAt).After(updated) {
		return 0, nil
	}

	var id int64
	var syncID, hash, localUpdated string
	const find = `SELECT id, sync_id, password_hash, updated_at FROM users WHERE `
	err = tx.QueryRowContext(ctx, find+`sync_id = ?`, u.SyncID).Scan(&id, &syncID, &hash, &localUpdated)
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, find+`LOWER(username) = LOWER(?)`, u.Username).Scan(&id, &syncID, &hash, &localUpdated)
	}
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, `INSERT INTO users
			(username, password_hash, role, active, created_at, sync_id, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			u.Username, u.PasswordHash, u.Role, u.Active, u.CreatedAt, u.SyncID, u.UpdatedAt).Scan(&id)
		return id, err
	}
	if err != nil {
		return 0, err
	}
	if u.SyncID < syncID {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET sync_id = ? WHERE id = ?`, u.SyncID, id); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE notifications SET target_user_sync_id = ?
			WHERE target_user_sync_id = ?`, u.SyncID, syncID); err != nil {
			return 0, err
		}
	}
	mine := parseSyncTime(localUpdated)
	// The hash breaks a tie the same way on both sides.
	if !newer(updated, mine, u.PasswordHash, hash) {
		return id, nil
	}
	if u.Role != RoleAdmin || !u.Active {
		if only, err := lastAdmin(ctx, tx, id); err != nil || only {
			return id, err
		}
	}
	// The winner's capitalization spreads too, so that every node shows the same.
	if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ?, role = ?, active = ?, updated_at = ?,
		username = CASE WHEN LOWER(username) = LOWER(?) THEN ? ELSE username END
		WHERE id = ?`, u.PasswordHash, u.Role, u.Active, u.UpdatedAt, u.Username, u.Username, id); err != nil {
		return 0, err
	}
	if !u.Active || u.PasswordHash != hash {
		_, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, id)
	}
	return id, err
}

func newer(a, b time.Time, tieA, tieB string) bool {
	return a.After(b) || (a.Equal(b) && tieA > tieB)
}
