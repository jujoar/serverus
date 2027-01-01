package db

import (
	"context"
	"fmt"
	"time"

	"serverus/internal/mesh"
)

// UnpublishedPlays lists the score-file plays not yet in the history, oldest
// first, so that each takes its own report.
func (d *DB) UnpublishedPlays(ctx context.Context) ([]RecentPlay, error) {
	return d.recentPlays(ctx, `WHERE history_sync_id = '' ORDER BY played_at, id`)
}

// PublishPlay puts the score-file play recentID, p, into the history. Where this
// device also reported its start, that row takes the score and keeps its time:
// pick chooses among the reports between p.PlayedAt-before and
// p.PlayedAt+after, answering -1 for none.
func (d *DB) PublishPlay(ctx context.Context, recentID int64, p Play, before, after time.Duration, pick func([]Play) int) error {
	fail := func(err error) error { return fmt.Errorf("publish play of %q: %w", p.Title, err) }
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()

	// Only this device's reports. One without an ID is taken by name only if it
	// was made before IDs were kept, or if this node has none.
	at := p.PlayedAt.UTC()
	rows, err := tx.QueryContext(ctx, `
		SELECT `+playColumns+` FROM play_history
		WHERE game_id = ?1 AND score = ''
			AND datetime(played_at) BETWEEN datetime(?2) AND datetime(?3)
			AND ((device_id = ?4 AND (?4 <> '' OR device_name = ?5))
				OR (device_id = '' AND device_name = ?5 AND datetime(played_at) <=
					(SELECT datetime(applied_at) FROM schema_migrations WHERE version = '015_play_devices.sql')))
			AND sync_id NOT IN (SELECT history_sync_id FROM recent_plays)
		ORDER BY played_at DESC, id DESC`,
		p.GameID, at.Add(-before).Format(playedAtFormat), at.Add(after).Format(playedAtFormat), p.DeviceID, p.DeviceName)
	if err != nil {
		return fail(err)
	}
	reports, err := scanPlays(rows)
	if err != nil {
		return fail(err)
	}

	var syncID string
	if i := pick(reports); i >= 0 {
		syncID = reports[i].SyncID
		_, err = tx.ExecContext(ctx, `UPDATE play_history SET score = ?, new_best = ?, device_id = ?,
			song_id = COALESCE(NULLIF(?, 0), song_id), updated_at = ? WHERE id = ?`,
			p.Score, p.NewBest, p.DeviceID, p.SongID, syncNow(), reports[i].ID)
	} else {
		syncID = mesh.NewUUID()
		err = insertPlay(ctx, tx, syncID, p)
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE recent_plays SET history_sync_id = ? WHERE id = ?`, syncID, recentID)
	}
	if err == nil {
		err = prunePlays(ctx, tx)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		return fail(err)
	}
	return nil
}

// CatalogStamp changes whenever the songs of a game do.
func (d *DB) CatalogStamp(ctx context.Context, gameID string) (string, error) {
	var stamp string
	err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) || '/' || COALESCE(MAX(id), 0) || '/' ||
		COALESCE(MAX(updated_at), '') || '/' || TOTAL(mod_time) || '/' || TOTAL(file_size)
		FROM songs WHERE game_id = ?`, gameID).Scan(&stamp)
	if err != nil {
		return "", fmt.Errorf("catalog stamp of %q: %w", gameID, err)
	}
	return stamp, nil
}
