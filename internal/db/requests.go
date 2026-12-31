package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"serverus/internal/mesh"
)

// Song request statuses.
const (
	RequestPending  = "pending"
	RequestApproved = "approved"
	RequestDenied   = "denied"
)

// ErrAlreadyReviewed means the request is no longer pending.
var ErrAlreadyReviewed = errors.New("song request already reviewed")

const defaultRequestLimit = 100

// SongRequest is a row of the song_requests table.
type SongRequest struct {
	ID             string
	GameID         string
	ProviderID     string
	ProviderSongID string
	Title          string
	Artist         string
	Charter        string
	RequestedBy    int64
	Status         string
	ReviewedBy     int64  // 0 is stored as NULL
	DownloadID     string // empty is stored as NULL
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

const requestColumns = `id, game_id, provider_id, provider_song_id, title, artist, charter,
	requested_by, status, COALESCE(reviewed_by, 0), COALESCE(download_id, ''), created_at, updated_at`

func scanRequest(row interface{ Scan(...any) error }) (SongRequest, error) {
	var r SongRequest
	err := row.Scan(&r.ID, &r.GameID, &r.ProviderID, &r.ProviderSongID, &r.Title, &r.Artist, &r.Charter,
		&r.RequestedBy, &r.Status, &r.ReviewedBy, &r.DownloadID, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

// CreateSongRequest inserts a pending request. Status, review fields and
// timestamps of r are ignored.
func (d *DB) CreateSongRequest(ctx context.Context, r SongRequest) error {
	_, err := d.db.ExecContext(ctx, `
		INSERT INTO song_requests (
			id, game_id, provider_id, provider_song_id, title, artist, charter, requested_by,
			sync_id, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.GameID, r.ProviderID, r.ProviderSongID, r.Title, r.Artist, r.Charter, r.RequestedBy,
		mesh.NewUUID(), syncNow())
	if err != nil {
		return fmt.Errorf("create song request %q: %w", r.ID, err)
	}
	return nil
}

// GetSongRequest returns the request with the given id; the bool is false if none exists.
func (d *DB) GetSongRequest(ctx context.Context, id string) (SongRequest, bool, error) {
	r, err := scanRequest(d.db.QueryRowContext(ctx,
		`SELECT `+requestColumns+` FROM song_requests WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return SongRequest{}, false, nil
	}
	if err != nil {
		return SongRequest{}, false, fmt.Errorf("get song request %q: %w", id, err)
	}
	return r, true, nil
}

// ListSongRequestsByGame returns up to limit requests, newest first. An empty
// statusFilter matches every status.
func (d *DB) ListSongRequestsByGame(ctx context.Context, gameID, statusFilter string, limit int) ([]SongRequest, error) {
	if limit <= 0 {
		limit = defaultRequestLimit
	}
	rows, err := d.db.QueryContext(ctx, `SELECT `+requestColumns+` FROM song_requests
		WHERE game_id = ? AND (? = '' OR status = ?)
		ORDER BY created_at DESC, rowid DESC LIMIT ?`, gameID, statusFilter, statusFilter, limit)
	if err != nil {
		return nil, fmt.Errorf("list song requests for %q: %w", gameID, err)
	}
	defer rows.Close()

	requests := []SongRequest{}
	for rows.Next() {
		r, err := scanRequest(rows)
		if err != nil {
			return nil, fmt.Errorf("scan song request: %w", err)
		}
		requests = append(requests, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate song requests: %w", err)
	}
	return requests, nil
}

// CountPendingSongRequests counts the requests of all games awaiting review.
func (d *DB) CountPendingSongRequests(ctx context.Context) (int, error) {
	var n int
	err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM song_requests WHERE status = 'pending'`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count pending song requests: %w", err)
	}
	return n, nil
}

// RequestedDownloadIDs are the downloads queued for the requests of userID.
func (d *DB) RequestedDownloadIDs(ctx context.Context, userID int64) (map[string]bool, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT download_id FROM song_requests
		WHERE requested_by = ? AND download_id IS NOT NULL`, userID)
	if err != nil {
		return nil, fmt.Errorf("list requested downloads: %w", err)
	}
	defer rows.Close()

	ids := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan requested download: %w", err)
		}
		ids[id] = true
	}
	return ids, rows.Err()
}

// ReviewSongRequest approves a pending or denied request, or denies a pending
// one. It returns ErrAlreadyReviewed for any other status, and an error
// wrapping sql.ErrNoRows if the request does not exist.
func (d *DB) ReviewSongRequest(ctx context.Context, id, status string, reviewerID int64, downloadID string) error {
	if status != RequestApproved && status != RequestDenied {
		return fmt.Errorf("review song request %q: invalid status %q", id, status)
	}
	from := RequestPending
	if status == RequestApproved {
		from = RequestDenied // a denial can be reversed
	}
	return d.setRequestStatus(ctx, id, status, reviewerID, downloadID, RequestPending, from)
}

// RevokeSongRequest turns an approved request into a denied one, with the errors
// of ReviewSongRequest.
func (d *DB) RevokeSongRequest(ctx context.Context, id string, reviewerID int64) error {
	return d.setRequestStatus(ctx, id, RequestDenied, reviewerID, "", RequestApproved, RequestApproved)
}

// setRequestStatus updates a request whose status is from1 or from2.
func (d *DB) setRequestStatus(ctx context.Context, id, status string, reviewerID int64, downloadID, from1, from2 string) error {
	res, err := d.db.ExecContext(ctx, `UPDATE song_requests
		SET status = ?, reviewed_by = ?, download_id = NULLIF(?, ''), updated_at = ?
		WHERE id = ? AND status IN (?, ?)`, status, reviewerID, downloadID, syncNow(), id, from1, from2)
	if err != nil {
		return fmt.Errorf("review song request %q: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("review song request %q: %w", id, err)
	}
	if n > 0 {
		return nil
	}
	_, found, err := d.GetSongRequest(ctx, id)
	switch {
	case err != nil:
		return err
	case !found:
		return fmt.Errorf("review song request %q: %w", id, sql.ErrNoRows)
	}
	return ErrAlreadyReviewed
}
