package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	// ErrNotApproved means only an approved request can be revoked.
	ErrNotApproved = errors.New("request is not approved")
	// ErrRevokeSelf stops admins from deleting their own account.
	ErrRevokeSelf = errors.New("you cannot revoke your own account")
	// ErrRevokeAdmin protects admin accounts: they must be demoted first.
	ErrRevokeAdmin = errors.New("this account is an admin; make it a user in Users before revoking")
)

// RevokeAccountRequest flips an approved request back to denied and deletes the
// account it created, if that still exists. The account's password hash returns
// to the request, so that it can be approved again. Errors: sql.ErrNoRows
// (wrapped), ErrNotApproved, ErrRevokeSelf, ErrRevokeAdmin or ErrLastAdmin.
func (d *DB) RevokeAccountRequest(ctx context.Context, id string, reviewerID int64) (AccountRequest, error) {
	fail := func(err error) (AccountRequest, error) {
		return AccountRequest{}, fmt.Errorf("revoke account request %s: %w", id, err)
	}
	node := d.publisherID() // read before the transaction holds the connection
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
	if a.Status != AccountApproved {
		return fail(ErrNotApproved)
	}

	hash := ""
	u, err := scanUser(tx.QueryRowContext(ctx,
		`SELECT `+userColumns+` FROM users WHERE LOWER(username) = LOWER(?)`, a.Username))
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return fail(err)
	// Created after the approval: a later account that reuses the name.
	case u.CreatedAt.After(a.UpdatedAt):
	default:
		if err := revocable(ctx, tx, u, reviewerID); err != nil {
			return fail(err)
		}
		hash = u.PasswordHash
		// The tombstone makes peers delete the account too.
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO tombstones
			(entity_type, entity_key, deleted_at, deleted_by_node) VALUES (?, ?, ?, ?)`,
			EntityUser, u.SyncID, syncNow(), node); err != nil {
			return fail(err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, u.ID); err != nil {
			return fail(err)
		}
	}

	a, err = scanAccountRequest(tx.QueryRowContext(ctx, `
		UPDATE account_requests SET status = ?, assigned_role = NULL,
			reviewed_by = ?, password_hash = ?, updated_at = ?
		WHERE id = ? RETURNING `+accountColumns,
		AccountDenied, reviewerID, hash, syncNow(), id))
	if err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return a, nil
}

// revocable reports why reviewerID may not delete u.
func revocable(ctx context.Context, tx *sql.Tx, u User, reviewerID int64) error {
	if u.ID == reviewerID {
		return ErrRevokeSelf
	}
	if u.Role != RoleAdmin {
		return nil
	}
	only, err := lastAdmin(ctx, tx, u.ID)
	switch {
	case err != nil:
		return err
	case only:
		return ErrLastAdmin
	}
	return ErrRevokeAdmin
}
