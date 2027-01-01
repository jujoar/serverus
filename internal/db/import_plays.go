package db

import (
	"context"
	"database/sql"
	"slices"
	"time"
)

// ImportedPlay is a play read from a game's own record of it. SyncID names it the
// same way at every read.
type ImportedPlay struct {
	SyncID string
	Play
}

// richerScore holds where the incoming run of a play says which game it was of,
// which runs stored before v1.6 do not. It only ever adds, so that nodes
// converge, also when an older one relays the poorer run.
const richerScore = `(instr(excluded.score, '"match":') > 0 AND instr(score, '"match":') = 0)`

// ImportPlays adds to the history the plays it does not hold yet, and fills in
// the song or the device of those it does, and what a newer reader tells of the
// run. Reading a record again changes nothing. The plays are of one device.
func (d *DB) ImportPlays(ctx context.Context, plays []ImportedPlay) error {
	if len(plays) == 0 {
		return nil
	}
	plays = slices.Clone(plays)
	slices.SortStableFunc(plays, func(a, b ImportedPlay) int { return b.PlayedAt.Compare(a.PlayedAt) })
	// Older ones than the history keeps would only be inserted and pruned again.
	since := time.Now().Add(-playsAlwaysKept)
	older := 0
	return d.inTx(ctx, "import plays", func(tx *sql.Tx) error {
		for _, p := range plays {
			if p.PlayedAt.Before(since) {
				if older++; older > keptPlays {
					break
				}
			}
			if _, err := tx.ExecContext(ctx, insertPlayQuery+`
				ON CONFLICT(sync_id) WHERE sync_id <> '' DO UPDATE SET
					song_id = COALESCE(song_id, excluded.song_id),
					device_id = COALESCE(NULLIF(device_id, ''), excluded.device_id),
					score = CASE WHEN `+richerScore+` THEN excluded.score ELSE score END,
					updated_at = excluded.updated_at
				WHERE (song_id IS NULL AND excluded.song_id IS NOT NULL)
					OR (device_id = '' AND excluded.device_id <> '') OR `+richerScore, playValues(p.SyncID, p.Play)...); err != nil {
				return err
			}
		}
		return prunePlays(ctx, tx)
	})
}
