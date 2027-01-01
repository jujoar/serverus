package db

import (
	"context"
	"database/sql"
	"fmt"
)

// FillSetlistHashes gives the songs of a setlist the hash they lack, taken from
// items that name the same charts. It is not a change of the setlist: every node
// can work it out, and peers at the same revision take it over.
func (d *DB) FillSetlistHashes(ctx context.Context, id string, items []SetlistItem) error {
	return d.inTx(ctx, "fill setlist hashes", func(tx *sql.Tx) error { return fillSetlist(ctx, tx, id, items) })
}

func fillSetlist(ctx context.Context, tx *sql.Tx, id string, items []SetlistItem) error {
	for i, item := range items {
		if item.MD5 == "" || item.SHA1 == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE setlist_items SET song_sha1 = ?
			WHERE setlist_id = ? AND position = ? AND song_md5 = ? AND song_sha1 IS NULL`,
			item.SHA1, id, i, item.MD5); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE setlist_items SET song_md5 = ?
			WHERE setlist_id = ? AND position = ? AND song_md5 = '' AND song_sha1 = ?`,
			item.MD5, id, i, item.SHA1); err != nil {
			return err
		}
	}
	return nil
}

// SwapSetlistHashes renames charts in every setlist: swaps maps an old MD5 or
// SHA-1 to the new one. Each setlist it touches is changed by nodeID, so that
// peers take it. It returns how many were.
func (d *DB) SwapSetlistHashes(ctx context.Context, swaps map[string]string, nodeID string) (int, error) {
	changed := 0
	if len(swaps) == 0 {
		return 0, nil
	}
	err := d.inTx(ctx, "swap setlist hashes", func(tx *sql.Tx) error {
		lists, err := readSetlists(ctx, tx, `WHERE deleted_at = ''`)
		if err != nil {
			return err
		}
		for _, s := range lists {
			touched := false
			for i := range s.Items {
				for _, hash := range []*string{&s.Items[i].MD5, &s.Items[i].SHA1} {
					if next := swaps[*hash]; *hash != "" && next != "" && next != *hash {
						*hash, touched = next, true
					}
				}
			}
			if !touched {
				continue
			}
			s.UpdatedAt, s.UpdatedBy = laterThan(s.UpdatedAt), nodeID
			if err := writeSetlist(ctx, tx, s); err != nil {
				return err
			}
			changed++
		}
		return nil
	})
	return changed, err
}

// RecordChartSwaps remembers charts this node rewrote, old hash to new. A chart
// rewritten twice leads straight to the newest, and one put back is forgotten.
func (d *DB) RecordChartSwaps(ctx context.Context, swaps map[string]string) error {
	return d.inTx(ctx, "record chart swaps", func(tx *sql.Tx) error {
		for old, next := range swaps {
			for _, q := range []struct {
				query string
				args  []any
			}{
				{`DELETE FROM chart_swaps WHERE old = ?`, []any{next}},
				{`UPDATE chart_swaps SET new = ? WHERE new = ?`, []any{next, old}},
				{`INSERT OR REPLACE INTO chart_swaps (old, new) VALUES (?, ?)`, []any{old, next}},
			} {
				if _, err := tx.ExecContext(ctx, q.query, q.args...); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// ChartSwaps returns the recorded rewrites by old hash.
func (d *DB) ChartSwaps(ctx context.Context) (map[string]string, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT old, new FROM chart_swaps`)
	if err != nil {
		return nil, fmt.Errorf("chart swaps: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var old, next string
		if err := rows.Scan(&old, &next); err != nil {
			return nil, fmt.Errorf("chart swaps: %w", err)
		}
		out[old] = next
	}
	return out, rows.Err()
}
