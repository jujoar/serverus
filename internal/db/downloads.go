package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Download queue statuses.
const (
	StatusPending     = "pending"
	StatusDownloading = "downloading"
	StatusCompleted   = "completed"
	StatusFailed      = "failed"
)

// CancelledMessage is the error message that tells a cancelled download from
// one that failed; both are stored as failed.
const CancelledMessage = "cancelled"

const defaultDownloadLimit = 100

// Download represents a queued provider download in the downloads table.
type Download struct {
	ID             string
	GameID         string
	ProviderID     string
	ProviderSongID string
	Title          string
	Artist         string
	Charter        string
	Status         string
	Progress       int
	ErrorMessage   string // empty is stored as NULL
	Downchart      bool   // generate missing difficulties after downloading
	Note           string // what that did; empty if not asked for
	FilePath       string // of the song, relative to the songs folder; empty until then
	Meta           string // JSON of what the search told of the chart; may be empty
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

const downloadColumns = `id, game_id, provider_id, provider_song_id, title, artist, charter,
	status, progress, COALESCE(error_message, ''), downchart, note, file_path, meta, created_at, updated_at`

func scanDownload(row interface{ Scan(...any) error }) (Download, error) {
	var d Download
	err := row.Scan(
		&d.ID, &d.GameID, &d.ProviderID, &d.ProviderSongID, &d.Title, &d.Artist, &d.Charter,
		&d.Status, &d.Progress, &d.ErrorMessage, &d.Downchart, &d.Note, &d.FilePath, &d.Meta,
		&d.CreatedAt, &d.UpdatedAt,
	)
	return d, err
}

// CreateDownload inserts a download. An empty Status means pending;
// CreatedAt and UpdatedAt are always set by the database. Without Meta, as on a
// retry, it takes that of an earlier download of the same chart.
func (d *DB) CreateDownload(ctx context.Context, dl Download) error {
	if dl.Status == "" {
		dl.Status = StatusPending
	}
	_, err := d.db.ExecContext(ctx, `
		INSERT INTO downloads (
			id, game_id, provider_id, provider_song_id, title, artist, charter,
			status, progress, error_message, downchart, meta
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?,
			COALESCE(NULLIF(?, ''), (SELECT meta FROM downloads
				WHERE provider_id = ? AND provider_song_id = ? AND meta <> ''
				ORDER BY rowid DESC LIMIT 1), ''))`,
		dl.ID, dl.GameID, dl.ProviderID, dl.ProviderSongID, dl.Title, dl.Artist, dl.Charter,
		dl.Status, dl.Progress, dl.ErrorMessage, dl.Downchart, dl.Meta, dl.ProviderID, dl.ProviderSongID,
	)
	if err != nil {
		return fmt.Errorf("create download %q: %w", dl.ID, err)
	}
	return nil
}

// GetDownload returns the download with the given id; the bool is false if none exists.
func (d *DB) GetDownload(ctx context.Context, id string) (Download, bool, error) {
	dl, err := scanDownload(d.db.QueryRowContext(ctx,
		`SELECT `+downloadColumns+` FROM downloads WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Download{}, false, nil
	}
	if err != nil {
		return Download{}, false, fmt.Errorf("get download %q: %w", id, err)
	}
	return dl, true, nil
}

// ListDownloadsByGame returns up to limit downloads for gameID, newest first.
// A limit of 0 means the default one, which also keeps every download still
// queued or running, however old: a large batch must not hide its own jobs.
func (d *DB) ListDownloadsByGame(ctx context.Context, gameID string, limit int) ([]Download, error) {
	// rowid breaks ties: CURRENT_TIMESTAMP only has one-second resolution.
	const newest = ` ORDER BY created_at DESC, rowid DESC`
	query, args := ` WHERE game_id = ?`+newest+` LIMIT ?`, []any{gameID, limit}
	if limit <= 0 {
		query = ` WHERE game_id = ? AND (status IN (?, ?) OR rowid IN
			(SELECT rowid FROM downloads WHERE game_id = ?` + newest + ` LIMIT ?))` + newest
		args = []any{gameID, StatusPending, StatusDownloading, gameID, defaultDownloadLimit}
	}
	rows, err := d.db.QueryContext(ctx, `SELECT `+downloadColumns+` FROM downloads`+query, args...)
	if err != nil {
		return nil, fmt.Errorf("list downloads for %q: %w", gameID, err)
	}
	defer rows.Close()

	downloads := []Download{}
	for rows.Next() {
		dl, err := scanDownload(rows)
		if err != nil {
			return nil, fmt.Errorf("scan download: %w", err)
		}
		downloads = append(downloads, dl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate downloads: %w", err)
	}
	return downloads, nil
}

// CompletedDownloads returns every completed download of a provider.
func (d *DB) CompletedDownloads(ctx context.Context, gameID, providerID string) ([]Download, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT `+downloadColumns+` FROM downloads
		WHERE game_id = ? AND status = ? AND provider_id = ?`, gameID, StatusCompleted, providerID)
	if err != nil {
		return nil, fmt.Errorf("list completed downloads for %q: %w", gameID, err)
	}
	defer rows.Close()
	var downloads []Download
	for rows.Next() {
		dl, err := scanDownload(rows)
		if err != nil {
			return nil, fmt.Errorf("scan download: %w", err)
		}
		downloads = append(downloads, dl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate downloads: %w", err)
	}
	return downloads, nil
}

// ClaimNextPendingDownload marks the oldest pending download as downloading
// and returns it; the bool is false if the queue is empty.
func (d *DB) ClaimNextPendingDownload(ctx context.Context) (Download, bool, error) {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return Download{}, false, fmt.Errorf("begin claim tx: %w", err)
	}
	defer tx.Rollback()

	var id string
	err = tx.QueryRowContext(ctx, `SELECT id FROM downloads WHERE status = ?
		ORDER BY created_at, rowid LIMIT 1`, StatusPending).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Download{}, false, nil
	}
	if err != nil {
		return Download{}, false, fmt.Errorf("find pending download: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `UPDATE downloads
		SET status = ?, progress = 0, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`, StatusDownloading, id); err != nil {
		return Download{}, false, fmt.Errorf("claim download %q: %w", id, err)
	}
	dl, err := scanDownload(tx.QueryRowContext(ctx,
		`SELECT `+downloadColumns+` FROM downloads WHERE id = ?`, id))
	if err != nil {
		return Download{}, false, fmt.Errorf("read claimed download %q: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return Download{}, false, fmt.Errorf("commit claim tx: %w", err)
	}
	return dl, true, nil
}

// UpdateDownloadProgress sets progress, clamped to 0-100.
func (d *DB) UpdateDownloadProgress(ctx context.Context, id string, progress int) error {
	return d.updateDownload(ctx, id, `progress = ?`, min(max(progress, 0), 100))
}

// CompleteDownload marks a download as completed and clears any error.
func (d *DB) CompleteDownload(ctx context.Context, id string) error {
	return d.updateDownload(ctx, id,
		`status = ?, progress = 100, error_message = NULL`, StatusCompleted)
}

// FailDownload marks a download as failed with the given error message.
func (d *DB) FailDownload(ctx context.Context, id, errMsg string) error {
	return d.updateDownload(ctx, id,
		`status = ?, error_message = ?`, StatusFailed, errMsg)
}

// CancelDownload fails a queued or running download; false means it had already
// finished or does not exist.
func (d *DB) CancelDownload(ctx context.Context, id string) (bool, error) {
	res, err := d.db.ExecContext(ctx, `UPDATE downloads
		SET status = ?, error_message = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND status IN (?, ?)`,
		StatusFailed, CancelledMessage, id, StatusPending, StatusDownloading)
	if err != nil {
		return false, fmt.Errorf("cancel download %q: %w", id, err)
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// SetDownloadMetadata replaces the title, artist and charter of a download.
func (d *DB) SetDownloadMetadata(ctx context.Context, id, title, artist, charter string) error {
	return d.updateDownload(ctx, id, `title = ?, artist = ?, charter = ?`, title, artist, charter)
}

// SetDownloadPath records where the song landed in the songs folder.
func (d *DB) SetDownloadPath(ctx context.Context, id, path string) error {
	return d.updateDownload(ctx, id, `file_path = ?`, path)
}

// SetDownloadNote records what generating difficulties did.
func (d *DB) SetDownloadNote(ctx context.Context, id, note string) error {
	return d.updateDownload(ctx, id, `note = ?`, note)
}

// updateDownload applies a constant SET clause to one row and touches updated_at.
// It returns an error wrapping sql.ErrNoRows if the id does not exist.
func (d *DB) updateDownload(ctx context.Context, id, set string, args ...any) error {
	res, err := d.db.ExecContext(ctx,
		`UPDATE downloads SET `+set+`, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		append(args, id)...)
	if err != nil {
		return fmt.Errorf("update download %q: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update download %q: %w", id, err)
	}
	if n == 0 {
		return fmt.Errorf("update download %q: %w", id, sql.ErrNoRows)
	}
	return nil
}

// ResetStaleDownloads requeues downloads left in downloading state by a crash
// or restart. Call it on startup, before any worker runs.
func (d *DB) ResetStaleDownloads(ctx context.Context) (int64, error) {
	res, err := d.db.ExecContext(ctx, `UPDATE downloads
		SET status = ?, progress = 0, updated_at = CURRENT_TIMESTAMP
		WHERE status = ?`, StatusPending, StatusDownloading)
	if err != nil {
		return 0, fmt.Errorf("reset stale downloads: %w", err)
	}
	return res.RowsAffected()
}
