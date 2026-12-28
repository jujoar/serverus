package main

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"serverus/internal/auth"
	"serverus/internal/db"
)

// resetPassword is the local recovery for a lost password: whoever can write the
// database file may set a new one.
func resetPassword(ctx context.Context, dbPath, username string, in io.Reader, out io.Writer) error {
	if username = strings.TrimSpace(username); username == "" {
		return errors.New("-reset-password requires -user <username>")
	}
	// db.Open would create a missing file, hiding a wrong -db path.
	if _, err := os.Stat(dbPath); err != nil {
		return fmt.Errorf("database %s not found, point -db at it: %w", dbPath, err)
	}
	store, err := db.Open(dbPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer store.Close()

	fmt.Fprintf(out, "New password for %s (input is visible): ", username)
	lines := bufio.NewScanner(in)
	if !lines.Scan() {
		if err := lines.Err(); err != nil {
			return fmt.Errorf("read password: %w", err)
		}
		return errors.New("no password given")
	}
	// Spaces are part of the password; a BOM added by a Windows pipe is not.
	password := strings.TrimPrefix(lines.Text(), "\ufeff")
	if err := auth.ValidatePassword(password); err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	if err := store.ResetUserPassword(ctx, username, hash); errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("user %q not found", username)
	} else if err != nil {
		return err
	}
	fmt.Fprintf(out, "\nPassword updated for %s. The account is active and all its sessions were ended.\n", username)
	return nil
}
