package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"serverus/internal/mesh"
)

// ApproveAccountRequest creates the user of a pending request with assignedRole.
// Errors: sql.ErrNoRows (wrapped), ErrAccountReviewed or ErrUsernameTaken.
func (d *DB) ApproveAccountRequest(ctx context.Context, id, assignedRole string, reviewerID int64) (AccountRequest, User, error) {
	return d.reviewAccountRequest(ctx, id, AccountApproved, assignedRole, reviewerID)
}

// DenyAccountRequest rejects a pending request, with the errors of approval.
func (d *DB) DenyAccountRequest(ctx context.Context, id string, reviewerID int64) (AccountRequest, error) {
	a, _, err := d.reviewAccountRequest(ctx, id, AccountDenied, "", reviewerID)
	return a, err
}

func (d *DB) reviewAccountRequest(ctx context.Context, id, status, role string, reviewerID int64) (AccountRequest, User, error) {
	fail := func(err error) (AccountRequest, User, error) {
		return AccountRequest{}, User{}, fmt.Errorf("review account request %s: %w", id, err)
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()

	a, err := scanAccountRequest(tx.QueryRowContext(ctx,
		`SELECT `+accountColumns+` FROM account_requests WHERE id = ?`, id))
	if err != nil {
		return fail(err)
	}
	if a.Status != AccountPending {
		return fail(ErrAccountReviewed)
	}

	var u User
	if status == AccountApproved {
		u, err = scanUser(tx.QueryRowContext(ctx, `
			INSERT INTO users (username, password_hash, role, active, sync_id, updated_at)
			VALUES (?, ?, ?, 1, ?, ?)
			ON CONFLICT(username) DO NOTHING RETURNING `+userColumns,
			a.Username, a.PasswordHash, role, mesh.NewUUID(), syncNow()))
		if errors.Is(err, sql.ErrNoRows) {
			return fail(ErrUsernameTaken)
		}
		if err != nil {
			return fail(err)
		}
	}

	a, err = scanAccountRequest(tx.QueryRowContext(ctx, `
		UPDATE account_requests SET status = ?, assigned_role = NULLIF(?, ''),
			reviewed_by = ?, password_hash = '', updated_at = ?
		WHERE id = ? RETURNING `+accountColumns,
		status, role, reviewerID, syncNow(), id))
	if err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return a, u, nil
}
