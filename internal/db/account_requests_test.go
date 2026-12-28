package db

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"
)

func TestAccountRequestLifecycle(t *testing.T) {
	store, ctx := memory(t)
	admin, err := store.CreateUser(ctx, "boss", "h", RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	ann, err := store.CreateAccountRequest(ctx, "Ann", "hash-ann", RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ann", "BOSS"} {
		if _, err := store.CreateAccountRequest(ctx, name, "h", RoleUser); !errors.Is(err, ErrUsernameTaken) {
			t.Errorf("request %q: got %v, want ErrUsernameTaken", name, err)
		}
	}

	req, u, err := store.ApproveAccountRequest(ctx, ann.ID, RoleUser, admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if u.Role != RoleUser || !u.Active || u.PasswordHash != "hash-ann" {
		t.Errorf("unexpected user %+v", u)
	}
	if req.Status != AccountApproved || req.AssignedRole != RoleUser || req.PasswordHash != "" ||
		req.ReviewedBy == nil || *req.ReviewedBy != admin.ID {
		t.Errorf("unexpected request %+v", req)
	}
	if _, err := store.DenyAccountRequest(ctx, ann.ID, admin.ID); !errors.Is(err, ErrAccountReviewed) {
		t.Errorf("second review: %v", err)
	}
	if _, err := store.DenyAccountRequest(ctx, "nope", admin.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown request: %v", err)
	}

	bob, err := store.CreateAccountRequest(ctx, "bob", "hash-bob", RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	// A user created meanwhile blocks approval and leaves the request pending.
	if _, err := store.CreateUser(ctx, "Bob", "h", RoleUser); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApproveAccountRequest(ctx, bob.ID, RoleUser, admin.ID); !errors.Is(err, ErrUsernameTaken) {
		t.Errorf("approve taken name: %v", err)
	}
	if n, err := store.CountPendingAccountRequests(ctx); err != nil || n != 1 {
		t.Errorf("pending = %d, %v", n, err)
	}
	if _, err := store.DenyAccountRequest(ctx, bob.ID, admin.ID); err != nil {
		t.Fatal(err)
	}
	got, found, err := store.GetAccountRequest(ctx, bob.ID)
	if err != nil || !found || got.Status != AccountDenied || got.PasswordHash != "hash-bob" || got.AssignedRole != "" {
		t.Errorf("denied request %+v, %v, %v", got, found, err)
	}
	denied, err := store.ListAccountRequests(ctx, AccountDenied, 0)
	all, err2 := store.ListAccountRequests(ctx, "", 0)
	if err != nil || err2 != nil || len(denied) != 1 || len(all) != 2 {
		t.Errorf("list: %d denied, %d total, %v %v", len(denied), len(all), err, err2)
	}
}

func TestAccountRequestCap(t *testing.T) {
	store, ctx := memory(t)
	for i := range MaxPendingAccountRequests {
		if _, err := store.CreateAccountRequest(ctx, fmt.Sprint("u", i), "h", RoleUser); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.CreateAccountRequest(ctx, "extra", "h", RoleUser); !errors.Is(err, ErrTooManyRequests) {
		t.Errorf("got %v, want ErrTooManyRequests", err)
	}
}

func TestLastActiveAdmin(t *testing.T) {
	store, ctx := memory(t)
	admin, err := store.CreateUser(ctx, "boss", "h", RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func() error{
		"demote":     func() error { return store.UpdateUserRole(ctx, admin.ID, RoleUser) },
		"deactivate": func() error { return store.SetUserActive(ctx, admin.ID, false) },
		"delete":     func() error { return store.DeleteUser(ctx, admin.ID) },
	} {
		if err := change(); !errors.Is(err, ErrLastAdmin) {
			t.Errorf("%s: got %v, want ErrLastAdmin", name, err)
		}
	}
	if n, err := store.CountActiveAdmins(ctx); err != nil || n != 1 {
		t.Errorf("active admins = %d, %v", n, err)
	}
	if err := store.DeleteUser(ctx, 999); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("delete unknown: %v", err)
	}
}
