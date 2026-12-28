package db

import (
	"context"
	"fmt"
)

// ChangeUserPassword sets a user's password hash and ends their sessions except
// keepTokenHash. The new updated_at carries the hash to peers, except from a
// fallback admin, which the network's account must still replace.
func (d *DB) ChangeUserPassword(ctx context.Context, id int64, passwordHash, keepTokenHash string) error {
	fail := func(err error) error { return fmt.Errorf("change password of user %d: %w", id, err) }
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ?,
		updated_at = CASE WHEN updated_at = ? THEN updated_at ELSE ? END WHERE id = ?`,
		passwordHash, fallbackUpdatedAt, syncNow(), id); err != nil {
		return fail(err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM sessions WHERE user_id = ? AND token_hash <> ?`, id, keepTokenHash); err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return nil
}
