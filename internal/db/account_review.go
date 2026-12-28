package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"serverus/internal/mesh"
)

// ApproveAccountRequest creates the user of a pending or denied request with
// assignedRole. Errors: sql.ErrNoRows (wrapped), ErrAccountReviewed,
// ErrUsernameTaken or ErrNoPassword.
func (d *DB) ApproveAccountRequest(ctx context.Context, id, assignedRole string, reviewerID int64) (AccountRequest, User, error) {
	return d.reviewAccountRequest(ctx, id, AccountApproved, assignedRole, reviewerID)
}

// DenyAccountRequest rejects a pending request. It keeps the password hash, so
// that the request can still be approved later.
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
	reopen := status == AccountApproved && a.Status == AccountDenied
	if a.Status != AccountPending && !reopen {
		return fail(ErrAccountReviewed)
	}

	var u User
	if status == AccountApproved {
		if a.PasswordHash == "" {
			return fail(ErrNoPassword)
		}
		u, err = scanUser(tx.QueryRowContext(ctx, `
			INSERT INTO users (username, password_hash, role, active, sync_id, updated_at)
			VALUES (?, ?, ?, 1, ?, ?)
			ON CONFLICT DO NOTHING RETURNING `+userColumns,
			a.Username, a.PasswordHash, role, mesh.NewUUID(), syncNow()))
		if errors.Is(err, sql.ErrNoRows) {
			return fail(ErrUsernameTaken)
		}
		if err != nil {
			return fail(err)
		}
	}

	hash := a.PasswordHash
	if status == AccountApproved {
		hash = "" // the user row holds it now
	}
	a, err = scanAccountRequest(tx.QueryRowContext(ctx, `
		UPDATE account_requests SET status = ?, assigned_role = NULLIF(?, ''),
			reviewed_by = ?, password_hash = ?, updated_at = ?
		WHERE id = ? RETURNING `+accountColumns,
		status, role, reviewerID, hash, syncNow(), id))
	if err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return a, u, nil
}
