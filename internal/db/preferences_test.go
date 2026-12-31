package db

import (
	"context"
	"database/sql"
	"io/fs"
	"path"
	"path/filepath"
	"testing"
)

// An existing database, from before preferences, gains them without losing users.
func TestPreferencesMigrationOnExistingDB(t *testing.T) {
	file := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := old.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE TABLE schema_migrations (version TEXT PRIMARY KEY,
		applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP)`)
	names, err := fs.Glob(migrationsFS, path.Join(migrationsDir, "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if path.Base(name) >= "011" {
			continue
		}
		raw, err := migrationsFS.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		exec(string(raw))
		exec(`INSERT INTO schema_migrations (version) VALUES (?)`, path.Base(name))
	}
	exec(`INSERT INTO users (username, password_hash, role) VALUES ('carol', 'h', 'user')`)
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	store, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	u, found, err := store.GetUserByUsername(context.Background(), "carol")
	if err != nil || !found {
		t.Fatalf("user lost: found=%v err=%v", found, err)
	}
	if u.Preferences != (Preferences{}) || u.PasswordHash != "h" {
		t.Errorf("got %+v, want unset preferences and the same hash", u)
	}
}

func TestUpdateUserPreferences(t *testing.T) {
	store, err := Memory()
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	u, err := store.CreateUser(ctx, "carol", "h", RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	updatedAt := func() (s string) {
		t.Helper()
		if err := store.db.QueryRow(`SELECT updated_at FROM users WHERE id = ?`, u.ID).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	before := updatedAt()
	str := func(s string) *string { return &s }

	for _, step := range []struct {
		theme, language *string
		want            Preferences
	}{
		{str("light"), nil, Preferences{Theme: "light"}},
		{nil, str("es"), Preferences{Theme: "light", Language: "es"}},
		{str(""), nil, Preferences{Language: "es"}},
		{nil, nil, Preferences{Language: "es"}},
	} {
		got, err := store.UpdateUserPreferences(ctx, u.ID, step.theme, step.language)
		if err != nil || got != step.want {
			t.Errorf("got %+v %v, want %+v", got, err, step.want)
		}
	}
	// A newer updated_at would override a peer's password or role change.
	if after := updatedAt(); after != before {
		t.Errorf("updated_at changed from %s to %s", before, after)
	}
	if _, err := store.UpdateUserPreferences(ctx, u.ID+1, str("light"), nil); err == nil {
		t.Error("no error for a missing user")
	}
}
