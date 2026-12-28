package db

import (
	"database/sql"
	"fmt"
	"time"

	"serverus/internal/mesh"
)

// syncTimeFormat is RFC 3339 in UTC with all nine fraction digits, unlike
// time.RFC3339Nano, so that stored sync times compare as text.
const syncTimeFormat = "2006-01-02T15:04:05.000000000Z07:00"

func formatSyncTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(syncTimeFormat)
}

// parseSyncTime returns the zero time for "" or an unreadable value.
func parseSyncTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

func syncNow() string { return formatSyncTime(time.Now()) }

// backfillSyncMetadata gives rows from before the mesh a sync_id and an
// updated_at in syncTimeFormat. It does nothing to rows that have both.
func backfillSyncMetadata(sqlDB *sql.DB) error {
	tx, err := sqlDB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, table := range []string{"users", "song_requests", "account_requests", "play_history"} {
		ids, err := staleRows(tx, table)
		if err != nil {
			return fmt.Errorf("find rows of %s: %w", table, err)
		}
		for _, id := range ids {
			// Old CURRENT_TIMESTAMP values keep their instant.
			_, err := tx.Exec(`UPDATE `+table+` SET
				sync_id = CASE sync_id WHEN '' THEN ? ELSE sync_id END,
				updated_at = CASE
					WHEN updated_at = '' THEN ?
					WHEN updated_at LIKE '%T%' THEN updated_at
					ELSE strftime('%Y-%m-%dT%H:%M:%f', updated_at) || '000000Z' END
				WHERE rowid = ?`, mesh.NewUUID(), syncNow(), id)
			if err != nil {
				return fmt.Errorf("update %s: %w", table, err)
			}
		}
	}
	return tx.Commit()
}

func staleRows(tx *sql.Tx, table string) ([]int64, error) {
	rows, err := tx.Query(`SELECT rowid FROM ` + table +
		` WHERE sync_id = '' OR updated_at NOT LIKE '%T%'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
