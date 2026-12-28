package db

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

func TestResetUserPassword(t *testing.T) {
	ctx := context.Background()
	d, err := Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	u, other := newUser(t, d, "Ana"), newUser(t, d, "Bob")
	for token, id := range map[string]int64{"a1": u.ID, "a2": u.ID, "b": other.ID} {
		if err := d.CreateSession(ctx, Session{TokenHash: token, UserID: id, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.SetUserActive(ctx, other.ID, false); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"ana", "bob"} { // case is ignored, disabled users revive
		if err := d.ResetUserPassword(ctx, name, "new "+name); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []int64{u.ID, other.ID} {
		got, _, err := d.GetUserByID(ctx, id)
		if err != nil || !got.Active || got.PasswordHash == "hash" {
			t.Errorf("user %d: %+v %v", id, got, err)
		}
	}
	for _, token := range []string{"a1", "a2", "b"} {
		if _, found, err := d.GetSessionByTokenHash(ctx, token); found || err != nil {
			t.Errorf("session %s survived: %v", token, err)
		}
	}
	if err := d.ResetUserPassword(ctx, "nobody", "x"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown user: %v", err)
	}
}
