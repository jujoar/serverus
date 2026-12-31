package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"serverus/internal/mesh"
)

// User roles.
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// ErrUsernameTaken means a user with that name (ignoring ASCII case) exists.
// Usernames are stored as typed; every match on them is made on LOWER(username).
var ErrUsernameTaken = errors.New("username already taken")

// sqlTimeFormat matches CURRENT_TIMESTAMP, so that stored times compare as text.
const sqlTimeFormat = "2006-01-02 15:04:05"

// User is a row of the users table.
type User struct {
	ID           int64
	Username     string
	PasswordHash string
	Role         string
	Active       bool
	CreatedAt    time.Time
	SyncID       string // identifies the user across nodes
	Preferences  Preferences
}

// Session is a login session, identified by the hash of its token.
type Session struct {
	TokenHash string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}

const userColumns = `id, username, password_hash, role, active, created_at, sync_id, theme, language`

func scanUser(row interface{ Scan(...any) error }) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.Active, &u.CreatedAt, &u.SyncID,
		&u.Preferences.Theme, &u.Preferences.Language)
	return u, err
}

// fallbackUpdatedAt is older than any real change, so that in a sync the other
// record of the same user always wins.
const fallbackUpdatedAt = "1970-01-01T00:00:00.000000000Z"

// CreateUser inserts an active user. It returns ErrUsernameTaken on a duplicate.
func (d *DB) CreateUser(ctx context.Context, username, passwordHash, role string) (User, error) {
	return d.createUser(ctx, username, passwordHash, role, syncNow())
}

// CreateFallbackAdmin inserts a temporary admin for a node that joined a network
// without reaching it. The network's account of that name replaces it.
func (d *DB) CreateFallbackAdmin(ctx context.Context, username, passwordHash string) (User, error) {
	return d.createUser(ctx, username, passwordHash, RoleAdmin, fallbackUpdatedAt)
}

func (d *DB) createUser(ctx context.Context, username, passwordHash, role, updatedAt string) (User, error) {
	u, err := scanUser(d.db.QueryRowContext(ctx, `
		INSERT INTO users (username, password_hash, role, sync_id, updated_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT DO NOTHING RETURNING `+userColumns,
		username, passwordHash, role, mesh.NewUUID(), updatedAt))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUsernameTaken
	}
	if err != nil {
		return User{}, fmt.Errorf("create user %q: %w", username, err)
	}
	return u, nil
}

// GetUserByID returns the user with the given id; the bool is false if none exists.
func (d *DB) GetUserByID(ctx context.Context, id int64) (User, bool, error) {
	return d.getUser(ctx, `id = ?`, id)
}

// GetUserByUsername looks a user up ignoring ASCII case.
func (d *DB) GetUserByUsername(ctx context.Context, username string) (User, bool, error) {
	return d.getUser(ctx, `LOWER(username) = LOWER(?)`, username)
}

func (d *DB) getUser(ctx context.Context, where string, arg any) (User, bool, error) {
	u, err := scanUser(d.db.QueryRowContext(ctx,
		`SELECT `+userColumns+` FROM users WHERE `+where, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, false, nil
	}
	if err != nil {
		return User{}, false, fmt.Errorf("get user %v: %w", arg, err)
	}
	return u, true, nil
}

// ListUsers returns all users ordered by username.
func (d *DB) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT `+userColumns+` FROM users ORDER BY username`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

// CountUsers returns the number of users, active or not.
func (d *DB) CountUsers(ctx context.Context) (int, error) {
	var n int
	if err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return n, nil
}

// CreateSession stores a session; CreatedAt is set by the database.
func (d *DB) CreateSession(ctx context.Context, s Session) error {
	_, err := d.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
		s.TokenHash, s.UserID, s.ExpiresAt.UTC().Format(sqlTimeFormat))
	if err != nil {
		return fmt.Errorf("create session for user %d: %w", s.UserID, err)
	}
	return nil
}

// GetSessionByTokenHash returns a session only if it has not expired and its
// user is active.
func (d *DB) GetSessionByTokenHash(ctx context.Context, tokenHash string) (Session, bool, error) {
	var s Session
	err := d.db.QueryRowContext(ctx, `
		SELECT s.token_hash, s.user_id, s.expires_at, s.created_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > CURRENT_TIMESTAMP AND u.active = 1`,
		tokenHash).Scan(&s.TokenHash, &s.UserID, &s.ExpiresAt, &s.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, false, nil
	}
	if err != nil {
		return Session{}, false, fmt.Errorf("get session: %w", err)
	}
	return s, true, nil
}

// DeleteSession removes a session; a missing one is not an error.
func (d *DB) DeleteSession(ctx context.Context, tokenHash string) error {
	if _, err := d.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// DeleteExpiredSessions removes expired sessions and returns how many.
func (d *DB) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	res, err := d.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= CURRENT_TIMESTAMP`)
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}
	return res.RowsAffected()
}
