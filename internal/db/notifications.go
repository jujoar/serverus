package db

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"time"

	"serverus/internal/mesh"
)

const defaultNotificationLimit = 50

// Notification kinds raised by the API and the syncer.
const (
	KindAccessRequest     = "access_request"
	KindSongRequest       = "song_request"
	KindSongRequestUpdate = "song_request_update"
	KindPeerJoined        = "peer_joined"  // each node notices its own peers
	KindJoinRequest       = "join_request" // only the asked node can answer it
)

// Notification is an in-app alert for one user, one role or, with neither, all.
// Read state belongs to the row, so a shared alert is read for all its viewers.
type Notification struct {
	ID               int64
	SyncID           string // empty: assigned on creation
	TargetRole       string
	TargetUserSyncID string
	Kind             string
	Title            string
	Body             string
	LinkTab          string
	RefID            string    // the account or song request it is about, if any
	ActionStatus     string    // that request's status; filled in when listing
	ReadAt           time.Time // zero: unread
	CreatedAt        time.Time // zero: now
}

// actionStatus is the current status of the request that a row refers to.
const actionStatus = `COALESCE(CASE kind
	WHEN 'access_request' THEN (SELECT status FROM account_requests a WHERE a.id = ref_id)
	WHEN 'song_request' THEN (SELECT status FROM song_requests s WHERE s.id = ref_id)
END, '')`

// visibleTo limits rows to those of viewer ?1 (role) and ?2 (user sync_id).
const visibleTo = `((target_user_sync_id <> '' AND target_user_sync_id = ?2) OR
	(target_user_sync_id = '' AND (target_role = '' OR target_role = ?1)))`

// CreateNotification stores an alert. A repeated SyncID is ignored, so that
// receiving one again from a peer is harmless.
func (d *DB) CreateNotification(ctx context.Context, n Notification) error {
	_, err := d.db.ExecContext(ctx, `
		INSERT INTO notifications (sync_id, target_role, target_user_sync_id, kind, title, body,
			link_tab, read_at, created_at, ref_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?)
		ON CONFLICT(sync_id) DO NOTHING`,
		cmp.Or(n.SyncID, mesh.NewUUID()), n.TargetRole, n.TargetUserSyncID, n.Kind, n.Title, n.Body,
		n.LinkTab, formatSyncTime(n.ReadAt), cmp.Or(formatSyncTime(n.CreatedAt), syncNow()), n.RefID)
	if err != nil {
		return fmt.Errorf("create notification %q: %w", n.Kind, err)
	}
	return nil
}

// ListNotifications returns the viewer's alerts, newest first.
func (d *DB) ListNotifications(ctx context.Context, role, userSyncID string, limit int) ([]Notification, error) {
	if limit <= 0 {
		limit = defaultNotificationLimit
	}
	rows, err := d.db.QueryContext(ctx, `SELECT id, sync_id, target_role, target_user_sync_id,
		kind, title, body, link_tab, COALESCE(read_at, ''), created_at, ref_id, `+actionStatus+`
		FROM notifications WHERE `+visibleTo+` ORDER BY created_at DESC, id DESC LIMIT ?3`, role, userSyncID, limit)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()

	list := []Notification{}
	for rows.Next() {
		var n Notification
		var read, created string
		if err := rows.Scan(&n.ID, &n.SyncID, &n.TargetRole, &n.TargetUserSyncID, &n.Kind,
			&n.Title, &n.Body, &n.LinkTab, &read, &created, &n.RefID, &n.ActionStatus); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}
		n.ReadAt, n.CreatedAt = parseSyncTime(read), parseSyncTime(created)
		list = append(list, n)
	}
	return list, rows.Err()
}

// MarkNotificationRead marks one of the viewer's alerts; others give an error
// wrapping sql.ErrNoRows.
func (d *DB) MarkNotificationRead(ctx context.Context, id int64, role, userSyncID string) error {
	res, err := d.db.ExecContext(ctx, `UPDATE notifications SET read_at = COALESCE(read_at, ?4)
		WHERE id = ?3 AND `+visibleTo, role, userSyncID, id, syncNow())
	if err == nil {
		var n int64
		if n, err = res.RowsAffected(); err == nil && n == 0 {
			err = sql.ErrNoRows
		}
	}
	if err != nil {
		return fmt.Errorf("mark notification %d read: %w", id, err)
	}
	return nil
}

// MarkAllNotificationsRead marks every unread alert the viewer can see.
func (d *DB) MarkAllNotificationsRead(ctx context.Context, role, userSyncID string) error {
	_, err := d.db.ExecContext(ctx, `UPDATE notifications SET read_at = ?3
		WHERE read_at IS NULL AND `+visibleTo, role, userSyncID, syncNow())
	if err != nil {
		return fmt.Errorf("mark notifications read: %w", err)
	}
	return nil
}

// CountUnreadNotifications counts all unread alerts the viewer can see.
func (d *DB) CountUnreadNotifications(ctx context.Context, role, userSyncID string) (int, error) {
	var n int
	err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notifications
		WHERE read_at IS NULL AND `+visibleTo, role, userSyncID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count unread notifications: %w", err)
	}
	return n, nil
}

// NotifyPeerJoined tells admins about a node, only the first time it is seen.
func (d *DB) NotifyPeerJoined(ctx context.Context, nodeID, name string) error {
	return d.CreateNotification(ctx, Notification{SyncID: KindPeerJoined + ":" + nodeID,
		TargetRole: RoleAdmin, Kind: KindPeerJoined, Title: "New node in the network",
		Body: cmp.Or(name, "A new node") + " joined the network.", LinkTab: "network"})
}
