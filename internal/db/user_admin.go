package db

import (
	"context"
	"errors"
	"fmt"
)

// ErrLastAdmin means the change would leave no active admin.
var ErrLastAdmin = errors.New("at least one active admin is required")

const countActiveAdmins = `SELECT COUNT(*) FROM users WHERE role = 'admin' AND active = 1`

// CountActiveAdmins returns the number of admins who can log in.
func (d *DB) CountActiveAdmins(ctx context.Context) (int, error) {
	var n int
	if err := d.db.QueryRowContext(ctx, countActiveAdmins).Scan(&n); err != nil {
		return 0, fmt.Errorf("count active admins: %w", err)
	}
	return n, nil
}

// UpdateUserRole changes a user's role. Like SetUserActive and DeleteUser, it
// returns an error wrapping sql.ErrNoRows or ErrLastAdmin.
func (d *DB) UpdateUserRole(ctx context.Context, id int64, role string) error {
	return d.changeUser(ctx, id, []statement{
		{`UPDATE users SET role = ?, updated_at = ? WHERE id = ?`, []any{role, syncNow(), id}}})
}

// DeleteUser removes a user; their sessions and song requests go with them. A
// tombstone makes peers remove them too.
func (d *DB) DeleteUser(ctx context.Context, id int64) error {
	return d.changeUser(ctx, id, []statement{
		{`INSERT OR REPLACE INTO tombstones (entity_type, entity_key, deleted_at, deleted_by_node)
			SELECT 'user', sync_id, ?, ? FROM users WHERE id = ?`, []any{syncNow(), d.publisherID(), id}},
		{`DELETE FROM users WHERE id = ?`, []any{id}},
	})
}

// SetUserActive enables or disables a user; disabling also ends their sessions.
func (d *DB) SetUserActive(ctx context.Context, id int64, active bool) error {
	return d.changeUser(ctx, id, []statement{
		{`UPDATE users SET active = ?, updated_at = ? WHERE id = ?`, []any{active, syncNow(), id}}})
}

// ResetUserPassword sets a new password hash, re-enables the user and ends all of
// their sessions. An unknown username gives an error wrapping sql.ErrNoRows.
func (d *DB) ResetUserPassword(ctx context.Context, username, passwordHash string) error {
	fail := func(err error) error { return fmt.Errorf("reset password of %q: %w", username, err) }
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRowContext(ctx,
		`UPDATE users SET password_hash = ?, active = 1, updated_at = ? WHERE LOWER(username) = LOWER(?) RETURNING id`,
		passwordHash, syncNow(), username).Scan(&id)
	if err != nil {
		return fail(err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, id); err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return nil
}

type statement struct {
	query string
	args  []any
}

// changeUser applies statements to an existing user, rolling them back if they
// removed the last active admin.
func (d *DB) changeUser(ctx context.Context, id int64, statements []statement) error {
	fail := func(err error) error { return fmt.Errorf("change user %d: %w", id, err) }
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()

	var wasAdmin bool
	err = tx.QueryRowContext(ctx,
		`SELECT role = 'admin' AND active = 1 FROM users WHERE id = ?`, id).Scan(&wasAdmin)
	if err != nil {
		return fail(err)
	}
	for _, s := range statements {
		if _, err := tx.ExecContext(ctx, s.query, s.args...); err != nil {
			return fail(err)
		}
	}
	// Disabled users keep no sessions.
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE id = ? AND active = 0)`, id); err != nil {
		return fail(err)
	}
	if wasAdmin {
		var admins int
		if err := tx.QueryRowContext(ctx, countActiveAdmins).Scan(&admins); err != nil {
			return fail(err)
		}
		if admins == 0 {
			return fail(ErrLastAdmin)
		}
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return nil
}
