package db

import (
	"context"
	"fmt"
)

// Preferences are a user's own UI settings. Empty means unset.
type Preferences struct {
	Theme    string `json:"theme"`
	Language string `json:"language"`
}

// UpdateUserPreferences changes the preferences that are not nil and returns the
// result. updated_at is left alone: it decides which account wins a mesh merge.
func (d *DB) UpdateUserPreferences(ctx context.Context, id int64, theme, language *string) (Preferences, error) {
	var p Preferences
	err := d.db.QueryRowContext(ctx, `UPDATE users SET theme = COALESCE(?, theme),
		language = COALESCE(?, language) WHERE id = ? RETURNING theme, language`,
		theme, language, id).Scan(&p.Theme, &p.Language)
	if err != nil {
		return Preferences{}, fmt.Errorf("update preferences of user %d: %w", id, err)
	}
	return p, nil
}
