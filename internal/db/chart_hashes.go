package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// SongHashes are the stored notes hashes of a song and the fingerprint they are of.
type SongHashes struct {
	FileSize, ModTime int64
	MD5s              []string // that of the file a setlist names first
	SHA1              string   // upper-case; "" if there is no chart
}

func splitHashes(joined string) []string {
	return strings.FieldsFunc(joined, func(r rune) bool { return r == ',' })
}

// ChartHashes returns the stored notes hashes of a song as ListSongsByGame gave
// it; the bool is false if there are none for what is on disk now.
func (d *DB) ChartHashes(ctx context.Context, s Song) (SongHashes, bool, error) {
	h := SongHashes{FileSize: s.FileSize, ModTime: s.ModTime}
	var joined string
	err := d.db.QueryRowContext(ctx, `SELECT md5s, sha1 FROM chart_hashes
		WHERE song_id = ? AND file_size = ? AND mod_time = ? AND sha1 IS NOT NULL`,
		s.ID, s.FileSize, s.ModTime).Scan(&joined, &h.SHA1)
	if errors.Is(err, sql.ErrNoRows) {
		return h, false, nil
	}
	if err != nil {
		return h, false, fmt.Errorf("chart hashes of song %d: %w", s.ID, err)
	}
	h.MD5s = splitHashes(joined)
	return h, true, nil
}

// SetChartHashes stores the notes hashes of a song, unless it is gone meanwhile.
func (d *DB) SetChartHashes(ctx context.Context, s Song, md5s []string, sha1 string) error {
	_, err := d.db.ExecContext(ctx, `
		INSERT INTO chart_hashes (song_id, file_size, mod_time, md5s, sha1)
		SELECT id, ?, ?, ?, ? FROM songs WHERE id = ?
		ON CONFLICT(song_id) DO UPDATE SET file_size = excluded.file_size,
			mod_time = excluded.mod_time, md5s = excluded.md5s, sha1 = excluded.sha1`,
		s.FileSize, s.ModTime, strings.Join(md5s, ","), sha1, s.ID)
	if err != nil {
		return fmt.Errorf("store chart hashes of song %d: %w", s.ID, err)
	}
	return nil
}

// AllChartHashes returns every stored hash by song ID.
func (d *DB) AllChartHashes(ctx context.Context) (map[int64]SongHashes, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT song_id, file_size, mod_time, md5s, sha1
		FROM chart_hashes WHERE sha1 IS NOT NULL`)
	if err != nil {
		return nil, fmt.Errorf("chart hashes: %w", err)
	}
	defer rows.Close()
	out := map[int64]SongHashes{}
	for rows.Next() {
		var id int64
		var h SongHashes
		var joined string
		if err := rows.Scan(&id, &h.FileSize, &h.ModTime, &joined, &h.SHA1); err != nil {
			return nil, fmt.Errorf("chart hashes: %w", err)
		}
		h.MD5s = splitHashes(joined)
		out[id] = h
	}
	return out, rows.Err()
}
