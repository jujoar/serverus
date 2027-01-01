package db

import (
	"context"
	"fmt"
)

// Notification kinds that describe one node only and are never synchronized.
const (
	KindBulkDeletePaused = "bulk_delete_paused"
	KindDiskFull         = "disk_full"
	// KindRecycleUnavailable means a peer's deletion was not applied here.
	KindRecycleUnavailable = "recycle_unavailable"
)

// Cluster records travel between peers. Times are the stored text, so that they
// round-trip exactly; users are referenced by sync_id, not local row ID.
type (
	ClusterUser struct {
		SyncID       string `json:"sync_id"`
		Username     string `json:"username"`
		PasswordHash string `json:"password_hash"`
		Role         string `json:"role"`
		Active       bool   `json:"active"`
		CreatedAt    string `json:"created_at"`
		UpdatedAt    string `json:"updated_at"`
	}
	ClusterRequest struct {
		SyncID, ID, GameID, ProviderID, ProviderSongID, Title, Artist, Charter string
		RequestedBy, ReviewedBy, Status, DownloadID, CreatedAt, UpdatedAt      string
	}
	ClusterAccount struct {
		SyncID, ID, Username, PasswordHash, RequestedRole, AssignedRole string
		Status, ReviewedBy, CreatedAt, UpdatedAt                        string
	}
	ClusterPlay struct {
		SyncID, GameID, SongPath, Title, Artist, Charter, DeviceName, PlayedAt, UpdatedAt string
		// Since v1.4; older nodes ignore them and send none.
		DeviceID, Score string
		NewBest         bool
		// Since v1.5; "" from older nodes, which also drop it when they relay.
		SourceGame string `json:"source_game,omitempty"`
	}
	ClusterNotification struct {
		SyncID, TargetRole, TargetUser, Kind, Title, Body, LinkTab, ReadAt, CreatedAt, RefID string
	}
)

// Cluster is every synchronized record other than songs.
type Cluster struct {
	Users         []ClusterUser         `json:"users"`
	SongRequests  []ClusterRequest      `json:"song_requests"`
	Accounts      []ClusterAccount      `json:"account_requests"`
	Plays         []ClusterPlay         `json:"play_history"`
	Notifications []ClusterNotification `json:"notifications"`
	// Since v1.5, with their tombstones; older nodes ignore them and send none.
	Setlists []Setlist `json:"setlists,omitempty"`
}

// ExportCluster reads the records to send to peers.
func (d *DB) ExportCluster(ctx context.Context) (c Cluster, err error) {
	c.Users, err = collect(ctx, d, `SELECT sync_id, username, password_hash, role, active,
		CAST(created_at AS TEXT), updated_at FROM users`, func(u *ClusterUser) []any {
		return []any{&u.SyncID, &u.Username, &u.PasswordHash, &u.Role, &u.Active, &u.CreatedAt, &u.UpdatedAt}
	})
	if err != nil {
		return c, err
	}
	c.SongRequests, err = collect(ctx, d, `SELECT r.sync_id, r.id, r.game_id, r.provider_id,
		r.provider_song_id, r.title, r.artist, r.charter, u.sync_id, COALESCE(v.sync_id, ''), r.status,
		COALESCE(r.download_id, ''), CAST(r.created_at AS TEXT), CAST(r.updated_at AS TEXT)
		FROM song_requests r JOIN users u ON u.id = r.requested_by
		LEFT JOIN users v ON v.id = r.reviewed_by`, func(r *ClusterRequest) []any {
		return []any{&r.SyncID, &r.ID, &r.GameID, &r.ProviderID, &r.ProviderSongID, &r.Title, &r.Artist,
			&r.Charter, &r.RequestedBy, &r.ReviewedBy, &r.Status, &r.DownloadID, &r.CreatedAt, &r.UpdatedAt}
	})
	if err != nil {
		return c, err
	}
	c.Accounts, err = collect(ctx, d, `SELECT a.sync_id, a.id, a.username, a.password_hash,
		a.requested_role, COALESCE(a.assigned_role, ''), a.status, COALESCE(v.sync_id, ''),
		CAST(a.created_at AS TEXT), CAST(a.updated_at AS TEXT)
		FROM account_requests a LEFT JOIN users v ON v.id = a.reviewed_by`, func(a *ClusterAccount) []any {
		return []any{&a.SyncID, &a.ID, &a.Username, &a.PasswordHash, &a.RequestedRole, &a.AssignedRole,
			&a.Status, &a.ReviewedBy, &a.CreatedAt, &a.UpdatedAt}
	})
	if err != nil {
		return c, err
	}
	c.Plays, err = collect(ctx, d, `SELECT p.sync_id, p.game_id, COALESCE(s.file_path, ''), p.title,
		p.artist, p.charter, p.device_name, CAST(p.played_at AS TEXT), p.updated_at,
		p.device_id, p.score, p.new_best, p.source_game
		FROM play_history p LEFT JOIN songs s ON s.id = p.song_id`, func(p *ClusterPlay) []any {
		return []any{&p.SyncID, &p.GameID, &p.SongPath, &p.Title, &p.Artist, &p.Charter, &p.DeviceName,
			&p.PlayedAt, &p.UpdatedAt, &p.DeviceID, &p.Score, &p.NewBest, &p.SourceGame}
	})
	if err != nil {
		return c, err
	}
	c.Notifications, err = collect(ctx, d, `SELECT sync_id, target_role, target_user_sync_id, kind,
		title, body, link_tab, COALESCE(read_at, ''), created_at, ref_id FROM notifications
		WHERE kind NOT IN ('`+KindBulkDeletePaused+`', '`+KindDiskFull+`', '`+KindPeerJoined+`', '`+KindJoinRequest+`', '`+KindRecycleUnavailable+`')`, func(n *ClusterNotification) []any {
		return []any{&n.SyncID, &n.TargetRole, &n.TargetUser, &n.Kind, &n.Title, &n.Body, &n.LinkTab,
			&n.ReadAt, &n.CreatedAt, &n.RefID}
	})
	if err != nil {
		return c, err
	}
	c.Setlists, err = d.ListSetlists(ctx, true)
	return c, err
}

// collect scans every row of query into the fields that fields points at.
func collect[T any](ctx context.Context, d *DB, query string, fields func(*T) []any, args ...any) ([]T, error) {
	rows, err := d.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("export cluster records: %w", err)
	}
	defer rows.Close()
	list := []T{}
	for rows.Next() {
		var item T
		if err := rows.Scan(fields(&item)...); err != nil {
			return nil, fmt.Errorf("scan cluster record: %w", err)
		}
		list = append(list, item)
	}
	return list, rows.Err()
}
