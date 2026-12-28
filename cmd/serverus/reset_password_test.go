package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/auth"
	"serverus/internal/db"
)

func TestResetPassword(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "serverus.db")
	store, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	user, err := store.CreateUser(ctx, "Boss", "old hash", db.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}

	reset := func(name, input string) error {
		return resetPassword(ctx, path, name, strings.NewReader(input), io.Discard)
	}
	for _, c := range []struct{ name, input, want string }{
		{"", "long enough\n", "requires -user"},
		{"boss", "", "no password"},
		{"boss", "short\n", "at least 8"},
		{"boss", strings.Repeat("x", 129) + "\n", "at most 128"},
		{"nobody", "long enough\n", "not found"},
	} {
		if err := reset(c.name, c.input); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q %q: got %v, want %q", c.name, c.input, err, c.want)
		}
	}

	if err := store.CreateSession(ctx, db.Session{TokenHash: "t", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := reset("boss", "\ufeff new password \r\n"); err != nil {
		t.Fatal(err)
	}
	got, _, err := store.GetUserByID(ctx, user.ID)
	if err != nil || !auth.VerifyPassword(" new password ", got.PasswordHash) {
		t.Fatalf("new password does not verify: %v", err)
	}
	if _, found, err := store.GetSessionByTokenHash(ctx, "t"); found || err != nil {
		t.Fatalf("old session survived: %v", err)
	}

	missing := filepath.Join(t.TempDir(), "none.db")
	if err := resetPassword(ctx, missing, "boss", strings.NewReader(""), io.Discard); err == nil {
		t.Fatal("missing database accepted")
	}
	if _, err := os.Stat(missing); err == nil {
		t.Fatal("database was created")
	}
}
