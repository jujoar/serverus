package db

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"serverus/internal/mesh"
)

// Account request statuses.
const (
	AccountPending  = "pending"
	AccountApproved = "approved"
	AccountDenied   = "denied"
)

// MaxPendingAccountRequests caps the queue that anonymous visitors can fill.
const MaxPendingAccountRequests = 50

var (
	// ErrTooManyRequests means the pending queue is full.
	ErrTooManyRequests = errors.New("too many pending account requests")
	// ErrAccountReviewed means the request is no longer pending.
	ErrAccountReviewed = errors.New("account request already reviewed")
	// ErrNoPassword means the request was denied before hashes were kept.
	ErrNoPassword = errors.New("this request's password was not kept; ask them to register again")
)

// AccountRequest is a row of the account_requests table.
type AccountRequest struct {
	ID            string
	Username      string
	PasswordHash  string // empty once approved
	RequestedRole string
	AssignedRole  string // empty unless approved
	Status        string
	ReviewedBy    *int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

const accountColumns = `id, username, password_hash, requested_role,
	COALESCE(assigned_role, ''), status, reviewed_by, created_at, updated_at`

func scanAccountRequest(row interface{ Scan(...any) error }) (AccountRequest, error) {
	var a AccountRequest
	err := row.Scan(&a.ID, &a.Username, &a.PasswordHash, &a.RequestedRole,
		&a.AssignedRole, &a.Status, &a.ReviewedBy, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

// CreateAccountRequest queues a pending request. It returns ErrUsernameTaken if
// a user or a pending request has the name, or ErrTooManyRequests.
func (d *DB) CreateAccountRequest(ctx context.Context, username, passwordHash, role string) (AccountRequest, error) {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return AccountRequest{}, fmt.Errorf("create account request: %w", err)
	}
	defer tx.Rollback()

	var taken bool
	var pending int
	err = tx.QueryRowContext(ctx, `SELECT
		EXISTS (SELECT 1 FROM users WHERE LOWER(username) = LOWER(?1)) OR
		EXISTS (SELECT 1 FROM account_requests WHERE status = 'pending' AND LOWER(username) = LOWER(?1)),
		(SELECT COUNT(*) FROM account_requests WHERE status = 'pending')`,
		username).Scan(&taken, &pending)
	switch {
	case err != nil:
		return AccountRequest{}, fmt.Errorf("check account request %q: %w", username, err)
	case taken:
		return AccountRequest{}, ErrUsernameTaken
	case pending >= MaxPendingAccountRequests:
		return AccountRequest{}, ErrTooManyRequests
	}

	a, err := scanAccountRequest(tx.QueryRowContext(ctx, `
		INSERT INTO account_requests (id, username, password_hash, requested_role, sync_id, updated_at)
		VALUES (?, ?, ?, ?, ?, ?) RETURNING `+accountColumns,
		rand.Text(), username, passwordHash, role, mesh.NewUUID(), syncNow()))
	if err != nil {
		return AccountRequest{}, fmt.Errorf("create account request %q: %w", username, err)
	}
	if err := tx.Commit(); err != nil {
		return AccountRequest{}, fmt.Errorf("create account request %q: %w", username, err)
	}
	return a, nil
}

// GetAccountRequest returns a request by id; the bool is false if none exists.
func (d *DB) GetAccountRequest(ctx context.Context, id string) (AccountRequest, bool, error) {
	a, err := scanAccountRequest(d.db.QueryRowContext(ctx,
		`SELECT `+accountColumns+` FROM account_requests WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return AccountRequest{}, false, nil
	}
	if err != nil {
		return AccountRequest{}, false, fmt.Errorf("get account request %s: %w", id, err)
	}
	return a, true, nil
}

// ListAccountRequests returns the newest requests first. An empty status means
// all; a limit of 0 or less means 100.
func (d *DB) ListAccountRequests(ctx context.Context, statusFilter string, limit int) ([]AccountRequest, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := d.db.QueryContext(ctx, `SELECT `+accountColumns+` FROM account_requests
		WHERE ?1 = '' OR status = ?1 ORDER BY created_at DESC, rowid DESC LIMIT ?2`,
		statusFilter, limit)
	if err != nil {
		return nil, fmt.Errorf("list account requests: %w", err)
	}
	defer rows.Close()

	list := []AccountRequest{}
	for rows.Next() {
		a, err := scanAccountRequest(rows)
		if err != nil {
			return nil, fmt.Errorf("scan account request: %w", err)
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate account requests: %w", err)
	}
	return list, nil
}

// CountPendingAccountRequests returns the size of the pending queue.
func (d *DB) CountPendingAccountRequests(ctx context.Context) (int, error) {
	var n int
	err := d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM account_requests WHERE status = 'pending'`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count pending account requests: %w", err)
	}
	return n, nil
}
