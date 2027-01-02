package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// MediaHash returns the stored SHA-256 of the file at path, if it still has this
// size and mtime.
func (d *DB) MediaHash(ctx context.Context, path string, size, mtime int64) (string, bool, error) {
	var sha string
	err := d.db.QueryRowContext(ctx, `SELECT sha256 FROM media_hashes
		WHERE path = ? AND size = ? AND mtime = ?`, path, size, mtime).Scan(&sha)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("media hash of %q: %w", path, err)
	}
	return sha, true, nil
}

// SetMediaHash records what the file at path holds.
func (d *DB) SetMediaHash(ctx context.Context, path, sha string, size, mtime int64) error {
	_, err := d.db.ExecContext(ctx, `INSERT OR REPLACE INTO media_hashes (path, sha256, size, mtime)
		VALUES (?, ?, ?, ?)`, path, sha, size, mtime)
	if err != nil {
		return fmt.Errorf("store media hash of %q: %w", path, err)
	}
	return nil
}

// MediaPaths are the paths this computer has had the content sha at.
func (d *DB) MediaPaths(ctx context.Context, sha string) ([]string, error) {
	return collect(ctx, d, `SELECT path FROM media_hashes WHERE sha256 = ?`,
		func(p *string) []any { return []any{p} }, sha)
}
