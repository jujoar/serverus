package db

import (
	"errors"
	"testing"
)

func TestUsernameCasing(t *testing.T) {
	d, ctx := memory(t)
	if u := newUser(t, d, "JuJoAr"); u.Username != "JuJoAr" {
		t.Errorf("created as %q", u.Username)
	}
	for _, name := range []string{"jujoar", "JUJOAR"} {
		if u, ok, err := d.GetUserByUsername(ctx, name); err != nil || !ok || u.Username != "JuJoAr" {
			t.Errorf("lookup %q = %+v, %v, %v", name, u, ok, err)
		}
		if _, err := d.CreateUser(ctx, name, "hash", RoleUser); !errors.Is(err, ErrUsernameTaken) {
			t.Errorf("duplicate %q: %v", name, err)
		}
		if _, err := d.CreateAccountRequest(ctx, name, "hash", RoleUser); !errors.Is(err, ErrUsernameTaken) {
			t.Errorf("request %q: %v", name, err)
		}
		if err := d.ResetUserPassword(ctx, name, "new"); err != nil {
			t.Errorf("reset %q: %v", name, err)
		}
	}
}

func TestMergeUsernameCasing(t *testing.T) {
	a, ctx := memory(t)
	b, _ := memory(t)
	newUser(t, a, "JuJoAr")
	// Created later, and with the greater hash to win a tie: its spelling wins.
	if _, err := b.CreateUser(ctx, "jujoar", "hash2", RoleUser); err != nil {
		t.Fatal(err)
	}

	for _, pair := range [][2]*DB{{a, b}, {b, a}, {a, b}} {
		cluster, err := pair[1].ExportCluster(ctx)
		if err == nil {
			err = pair[0].MergeCluster(ctx, cluster, nil)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	var syncIDs []string
	for _, d := range []*DB{a, b} {
		users, err := d.ListUsers(ctx)
		if err != nil || len(users) != 1 || users[0].Username != "jujoar" {
			t.Fatalf("users = %+v, %v", users, err)
		}
		syncIDs = append(syncIDs, users[0].SyncID)
	}
	if syncIDs[0] != syncIDs[1] {
		t.Errorf("sync IDs differ: %v", syncIDs)
	}
}
