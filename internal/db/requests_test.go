package db

import (
	"database/sql"
	"errors"
	"testing"
)

func TestSongRequests(t *testing.T) {
	d, ctx := memory(t)
	user, admin := newUser(t, d, "ana"), newUser(t, d, "boss")
	for _, id := range []string{"r1", "r2", "r3"} {
		err := d.CreateSongRequest(ctx, SongRequest{ID: id, GameID: "clone-hero", ProviderID: "enchor",
			ProviderSongID: "p-" + id, Title: id, RequestedBy: user.ID, Status: RequestApproved})
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := d.ReviewSongRequest(ctx, "r1", RequestApproved, admin.ID, "dl1"); err != nil {
		t.Fatal(err)
	}
	if err := d.ReviewSongRequest(ctx, "r2", RequestDenied, admin.ID, ""); err != nil {
		t.Fatal(err)
	}

	got, ok, err := d.GetSongRequest(ctx, "r1")
	if err != nil || !ok || got.Status != RequestApproved || got.ReviewedBy != admin.ID || got.DownloadID != "dl1" {
		t.Errorf("r1 = %+v, %v, %v", got, ok, err)
	}
	if err := d.ReviewSongRequest(ctx, "r1", RequestDenied, admin.ID, ""); !errors.Is(err, ErrAlreadyReviewed) {
		t.Errorf("double review: %v", err)
	}
	if got, _, _ := d.GetSongRequest(ctx, "r1"); got.Status != RequestApproved {
		t.Errorf("double review changed status to %q", got.Status)
	}
	if err := d.ReviewSongRequest(ctx, "nope", RequestDenied, admin.ID, ""); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("missing: %v", err)
	}
	if err := d.ReviewSongRequest(ctx, "r3", RequestPending, admin.ID, ""); err == nil {
		t.Error("review back to pending accepted")
	}

	all, err := d.ListSongRequestsByGame(ctx, "clone-hero", "", 0)
	if err != nil || len(all) != 3 || all[0].ID != "r3" {
		t.Errorf("all = %+v, %v", all, err)
	}
	pending, err := d.ListSongRequestsByGame(ctx, "clone-hero", RequestPending, 0)
	if err != nil || len(pending) != 1 || pending[0].ID != "r3" || pending[0].ReviewedBy != 0 {
		t.Errorf("pending = %+v, %v", pending, err)
	}
	if other, _ := d.ListSongRequestsByGame(ctx, "beat-saber", "", 0); len(other) != 0 {
		t.Errorf("other game = %+v", other)
	}
	if limited, _ := d.ListSongRequestsByGame(ctx, "clone-hero", "", 2); len(limited) != 2 {
		t.Errorf("limit: %d", len(limited))
	}
}
