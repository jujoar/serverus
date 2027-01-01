package db

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"serverus/internal/scores"
	"serverus/internal/yarg"
)

// mergeRecords applies the records that refer to users.
func mergeRecords(ctx context.Context, tx *sql.Tx, c Cluster, users map[string]int64) error {
	for _, r := range c.SongRequests {
		by := users[r.RequestedBy]
		if by == 0 || r.SyncID == "" || (r.Status != RequestPending && r.Status != RequestApproved && r.Status != RequestDenied) {
			continue
		}
		// A review is final: a pending copy never reverts it.
		if _, err := tx.ExecContext(ctx, `INSERT INTO song_requests (sync_id, id, game_id, provider_id,
			provider_song_id, title, artist, charter, requested_by, reviewed_by, status, download_id,
			created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, 0), ?, NULLIF(?, ''), ?, ?)
			ON CONFLICT(id) DO UPDATE SET status = excluded.status, reviewed_by = excluded.reviewed_by,
				download_id = excluded.download_id, updated_at = excluded.updated_at
			WHERE excluded.updated_at > updated_at AND excluded.status <> 'pending'`,
			r.SyncID, r.ID, r.GameID, r.ProviderID, r.ProviderSongID, r.Title, r.Artist, r.Charter,
			by, users[r.ReviewedBy], r.Status, r.DownloadID, r.CreatedAt, r.UpdatedAt); err != nil {
			return err
		}
	}
	for _, a := range c.Accounts {
		if err := mergeAccount(ctx, tx, a, users[a.ReviewedBy]); err != nil {
			return err
		}
	}
	for _, p := range c.Plays {
		if p.SyncID == "" {
			continue
		}
		// A device and a score are only ever added to a play, and a score only ever
		// made richer, so this converges, also when an older node relays the row
		// without them.
		if _, err := tx.ExecContext(ctx, `INSERT INTO play_history (sync_id, game_id, song_id, title,
			artist, charter, device_name, played_at, updated_at, device_id, score, new_best, source_game)
			VALUES (?1, ?2, (SELECT id FROM songs WHERE game_id = ?2 AND file_path = ?3),
				?4, ?5, ?6, ?7, ?8, ?9, ?10, ?11, ?12, ?13)
			ON CONFLICT(sync_id) WHERE sync_id <> '' DO UPDATE SET
				song_id = COALESCE(song_id, excluded.song_id),
				device_id = COALESCE(NULLIF(device_id, ''), excluded.device_id),
				score = CASE WHEN score = '' OR `+richerScore+` THEN excluded.score ELSE score END,
				new_best = MAX(new_best, excluded.new_best),
				updated_at = MAX(updated_at, excluded.updated_at)
			WHERE (device_id = '' AND excluded.device_id <> '') OR (score = '' AND excluded.score <> '')
				OR `+richerScore,
			p.SyncID, p.GameID, p.SongPath, p.Title, p.Artist, p.Charter, p.DeviceName,
			p.PlayedAt, p.UpdatedAt, p.DeviceID, p.Score, p.NewBest, sourceGame(p)); err != nil {
			return err
		}
	}
	// Here, so that an old play a peer still has does not come back to stay.
	if len(c.Plays) > 0 {
		if err := prunePlays(ctx, tx); err != nil {
			return err
		}
	}
	for _, n := range c.Notifications {
		if n.SyncID == "" || n.Kind == KindBulkDeletePaused || n.Kind == KindDiskFull || n.Kind == KindJoinRequest {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO notifications (sync_id, target_role,
			target_user_sync_id, kind, title, body, link_tab, read_at, created_at, ref_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?)
			ON CONFLICT(sync_id) DO UPDATE SET read_at = COALESCE(read_at, excluded.read_at)`,
			n.SyncID, n.TargetRole, n.TargetUser, n.Kind, n.Title, n.Body, n.LinkTab,
			n.ReadAt, n.CreatedAt, n.RefID); err != nil {
			return err
		}
	}
	return nil
}

// sourceGame is the game of a peer's play. A v1.4 peer sends none, also for a
// YARG play it relays, which its sync_id still tells.
func sourceGame(p ClusterPlay) string {
	if p.SourceGame == scores.YARG || strings.HasPrefix(p.SyncID, yarg.SyncPrefix) {
		return scores.YARG
	}
	return scores.CloneHero
}

// mergeAccount keeps one pending request per username: the one with the smaller
// sync_id, which every node picks alike.
func mergeAccount(ctx context.Context, tx *sql.Tx, a ClusterAccount, reviewer int64) error {
	validRole := func(r string) bool { return r == RoleAdmin || r == RoleUser }
	if a.SyncID == "" || !validRole(a.RequestedRole) || (a.AssignedRole != "" && !validRole(a.AssignedRole)) ||
		(a.Status != AccountPending && a.Status != AccountApproved && a.Status != AccountDenied) {
		return nil
	}
	if a.Status == AccountPending {
		var other string
		err := tx.QueryRowContext(ctx, `SELECT sync_id FROM account_requests
			WHERE status = 'pending' AND LOWER(username) = LOWER(?) AND sync_id <> ?`, a.Username, a.SyncID).Scan(&other)
		switch {
		case errors.Is(err, sql.ErrNoRows):
		case err != nil:
			return err
		case other < a.SyncID:
			return nil
		default:
			if _, err := tx.ExecContext(ctx, `DELETE FROM account_requests WHERE sync_id = ?`, other); err != nil {
				return err
			}
		}
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO account_requests (sync_id, id, username, password_hash,
		requested_role, assigned_role, status, reviewed_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), ?, NULLIF(?, 0), ?, ?)
		ON CONFLICT(id) DO UPDATE SET status = excluded.status, assigned_role = excluded.assigned_role,
			reviewed_by = excluded.reviewed_by, updated_at = excluded.updated_at,
			password_hash = CASE excluded.status WHEN 'approved' THEN '' ELSE excluded.password_hash END
		WHERE excluded.updated_at > updated_at AND excluded.status <> 'pending'`,
		a.SyncID, a.ID, a.Username, a.PasswordHash, a.RequestedRole, a.AssignedRole, a.Status,
		reviewer, a.CreatedAt, a.UpdatedAt)
	return err
}
