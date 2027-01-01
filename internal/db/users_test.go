package db

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func memory(t *testing.T) (*DB, context.Context) {
	t.Helper()
	d, err := Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d, context.Background()
}

func newUser(t *testing.T, d *DB, name string) User {
	t.Helper()
	u, err := d.CreateUser(context.Background(), name, "hash", RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestMigrationsIdempotentOnReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	for run := range 2 {
		d, err := Open(path)
		if err != nil {
			t.Fatalf("open %d: %v", run, err)
		}
		if run == 0 {
			newUser(t, d, "ana")
		}
		var migrations, foreignKeys int
		if err := d.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&migrations); err != nil {
			t.Fatal(err)
		}
		if err := d.db.QueryRow(`PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil {
			t.Fatal(err)
		}
		n, err := d.CountUsers(context.Background())
		if err != nil || n != 1 || migrations != 12 || foreignKeys != 1 {
			t.Errorf("open %d: users=%d migrations=%d foreign_keys=%d err=%v", run, n, migrations, foreignKeys, err)
		}
		d.Close()
	}
}

func TestUsers(t *testing.T) {
	d, ctx := memory(t)
	bob := newUser(t, d, "bob")
	newUser(t, d, "ana")

	if !bob.Active || bob.Role != RoleUser || bob.CreatedAt.IsZero() {
		t.Errorf("created = %+v", bob)
	}
	if _, err := d.CreateUser(ctx, "BOB", "h", RoleAdmin); !errors.Is(err, ErrUsernameTaken) {
		t.Errorf("duplicate: %v", err)
	}
	if _, err := d.CreateUser(ctx, "eve", "h", "root"); err == nil {
		t.Error("invalid role accepted")
	}
	if got, ok, err := d.GetUserByUsername(ctx, "Bob"); err != nil || !ok || got.ID != bob.ID {
		t.Errorf("by name = %+v, %v, %v", got, ok, err)
	}
	if _, ok, err := d.GetUserByID(ctx, 999); ok || err != nil {
		t.Errorf("missing user: %v, %v", ok, err)
	}
	users, err := d.ListUsers(ctx)
	if err != nil || len(users) != 2 || users[0].Username != "ana" {
		t.Errorf("list = %+v, %v", users, err)
	}
	if err := d.SetUserActive(ctx, bob.ID, false); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := d.GetUserByID(ctx, bob.ID); got.Active {
		t.Error("still active")
	}
	if err := d.SetUserActive(ctx, 999, false); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("missing user: %v", err)
	}
}

func TestSessions(t *testing.T) {
	d, ctx := memory(t)
	u := newUser(t, d, "ana")
	// A non-UTC zone must not shift the expiry.
	zone := time.FixedZone("west", -5*60*60)
	for hash, ttl := range map[string]time.Duration{"live": time.Hour, "old": -time.Hour} {
		if err := d.CreateSession(ctx, Session{TokenHash: hash, UserID: u.ID, ExpiresAt: time.Now().In(zone).Add(ttl)}); err != nil {
			t.Fatal(err)
		}
	}
	got, ok, err := d.GetSessionByTokenHash(ctx, "live")
	if err != nil || !ok || got.UserID != u.ID || time.Until(got.ExpiresAt) < 59*time.Minute {
		t.Errorf("live = %+v, %v, %v", got, ok, err)
	}
	if _, ok, _ := d.GetSessionByTokenHash(ctx, "old"); ok {
		t.Error("expired session returned")
	}
	if n, err := d.DeleteExpiredSessions(ctx); err != nil || n != 1 {
		t.Errorf("deleted = %d, %v", n, err)
	}
	if err := d.DeleteSession(ctx, "live"); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := d.GetSessionByTokenHash(ctx, "live"); ok {
		t.Error("deleted session returned")
	}

	// Disabling a user ends the session, and re-enabling does not revive it.
	if err := d.CreateSession(ctx, Session{TokenHash: "s", UserID: u.ID, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	for _, active := range []bool{false, true} {
		if err := d.SetUserActive(ctx, u.ID, active); err != nil {
			t.Fatal(err)
		}
		if _, ok, _ := d.GetSessionByTokenHash(ctx, "s"); ok {
			t.Errorf("session survived, active=%v", active)
		}
	}
	if err := d.CreateSession(ctx, Session{TokenHash: "x", UserID: 999, ExpiresAt: time.Now()}); err == nil {
		t.Error("session for unknown user accepted")
	}
}
