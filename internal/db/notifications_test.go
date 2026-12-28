package db

import (
	"database/sql"
	"errors"
	"testing"
)

func TestNotifications(t *testing.T) {
	d, ctx := memory(t)
	for _, n := range []Notification{
		{SyncID: "all", Kind: "k", Title: "all"},
		{SyncID: "admins", TargetRole: RoleAdmin, Kind: "k", Title: "admins"},
		{SyncID: "ana", TargetUserSyncID: "u-ana", Kind: "k", Title: "ana"},
		{SyncID: "ana", Kind: "k", Title: "duplicate"},
	} {
		if err := d.CreateNotification(ctx, n); err != nil {
			t.Fatal(err)
		}
	}
	list := func(role, user string) []Notification {
		t.Helper()
		l, err := d.ListNotifications(ctx, role, user, 0)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	ana := list(RoleUser, "u-ana")
	if len(ana) != 2 || ana[0].Title != "ana" || ana[0].CreatedAt.IsZero() || !ana[0].ReadAt.IsZero() {
		t.Fatalf("ana = %+v", ana)
	}
	if got := list(RoleAdmin, ""); len(got) != 2 {
		t.Errorf("admin = %+v", got)
	}

	// Nobody can mark another user's alert.
	if err := d.MarkNotificationRead(ctx, ana[0].ID, RoleAdmin, "u-bob"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("foreign mark: %v", err)
	}
	if err := d.MarkNotificationRead(ctx, ana[0].ID, RoleUser, "u-ana"); err != nil {
		t.Fatal(err)
	}
	if got := list(RoleUser, "u-ana"); got[0].ReadAt.IsZero() || !got[1].ReadAt.IsZero() {
		t.Errorf("after one = %+v", got)
	}
	if err := d.MarkAllNotificationsRead(ctx, RoleUser, "u-ana"); err != nil {
		t.Fatal(err)
	}
	for _, n := range list(RoleAdmin, "") {
		if (n.SyncID == "admins") != n.ReadAt.IsZero() {
			t.Errorf("after all = %+v", n)
		}
	}
}
