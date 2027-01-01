package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
)

// seedDownloads creates one pending download per id, each a minute newer than the last.
func seedDownloads(t *testing.T, ids ...string) *DB {
	t.Helper()
	d, err := Memory()
	if err != nil {
		t.Fatalf("Memory: %v", err)
	}
	t.Cleanup(func() { d.Close() })

	for i, id := range ids {
		err := d.CreateDownload(context.Background(), Download{
			ID: id, GameID: "clone-hero", ProviderID: "enchor", ProviderSongID: "p-" + id,
			Title: "Title " + id, Artist: "Artist", Charter: "Charter",
		})
		if err != nil {
			t.Fatalf("CreateDownload(%q): %v", id, err)
		}
		if _, err := d.db.Exec(`UPDATE downloads SET created_at = datetime('2020-01-01', ?) WHERE id = ?`,
			fmt.Sprintf("+%d minutes", i), id); err != nil {
			t.Fatalf("set created_at: %v", err)
		}
	}
	return d
}

func mustGet(t *testing.T, d *DB, id string) Download {
	t.Helper()
	dl, ok, err := d.GetDownload(context.Background(), id)
	if err != nil || !ok {
		t.Fatalf("GetDownload(%q): ok=%v err=%v", id, ok, err)
	}
	return dl
}

func TestCreateGetAndListDownloads(t *testing.T) {
	ctx := context.Background()
	// Ids are deliberately out of alphabetical order.
	d := seedDownloads(t, "b", "c", "a")

	got := mustGet(t, d, "b")
	if got.Status != StatusPending || got.Progress != 0 || got.ErrorMessage != "" ||
		got.ProviderSongID != "p-b" || got.Charter != "Charter" ||
		got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Errorf("unexpected download: %+v", got)
	}
	if _, ok, err := d.GetDownload(ctx, "missing"); ok || err != nil {
		t.Errorf("GetDownload(missing): ok=%v err=%v", ok, err)
	}

	list, err := d.ListDownloadsByGame(ctx, "clone-hero", 0)
	if err != nil {
		t.Fatalf("ListDownloadsByGame: %v", err)
	}
	if len(list) != 3 || list[0].ID != "a" || list[1].ID != "c" || list[2].ID != "b" {
		t.Errorf("want newest first a,c,b; got %+v", list)
	}
	if list, err = d.ListDownloadsByGame(ctx, "clone-hero", 2); err != nil || len(list) != 2 {
		t.Errorf("limit 2: len=%d err=%v", len(list), err)
	}
	if list, err = d.ListDownloadsByGame(ctx, "beat-saber", 0); err != nil || len(list) != 0 {
		t.Errorf("other game: len=%d err=%v", len(list), err)
	}
}

func TestClaimNextPendingDownloadIsFIFO(t *testing.T) {
	ctx := context.Background()
	d := seedDownloads(t, "b", "c", "a")

	for _, want := range []string{"b", "c", "a"} {
		dl, ok, err := d.ClaimNextPendingDownload(ctx)
		if err != nil || !ok {
			t.Fatalf("claim: ok=%v err=%v", ok, err)
		}
		if dl.ID != want || dl.Status != StatusDownloading || dl.Progress != 0 {
			t.Errorf("want %q downloading at 0, got %+v", want, dl)
		}
	}
	if _, ok, err := d.ClaimNextPendingDownload(ctx); ok || err != nil {
		t.Errorf("claim on empty queue: ok=%v err=%v", ok, err)
	}
}

func TestDownloadProgressCompleteAndFail(t *testing.T) {
	ctx := context.Background()
	d := seedDownloads(t, "a")

	for _, tc := range []struct{ in, want int }{{42, 42}, {-5, 0}, {250, 100}} {
		if err := d.UpdateDownloadProgress(ctx, "a", tc.in); err != nil {
			t.Fatalf("UpdateDownloadProgress(%d): %v", tc.in, err)
		}
		if got := mustGet(t, d, "a").Progress; got != tc.want {
			t.Errorf("progress %d: got %d, want %d", tc.in, got, tc.want)
		}
	}

	if err := d.FailDownload(ctx, "a", "network down"); err != nil {
		t.Fatalf("FailDownload: %v", err)
	}
	if got := mustGet(t, d, "a"); got.Status != StatusFailed || got.ErrorMessage != "network down" {
		t.Errorf("after fail: %+v", got)
	}

	if err := d.CompleteDownload(ctx, "a"); err != nil {
		t.Fatalf("CompleteDownload: %v", err)
	}
	got := mustGet(t, d, "a")
	if got.Status != StatusCompleted || got.Progress != 100 || got.ErrorMessage != "" {
		t.Errorf("after complete: %+v", got)
	}

	if err := d.CompleteDownload(ctx, "missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("complete missing: want sql.ErrNoRows, got %v", err)
	}
}

func TestResetStaleDownloads(t *testing.T) {
	ctx := context.Background()
	d := seedDownloads(t, "a", "b", "c")

	// a completes, b is left downloading, c stays pending.
	for range 2 {
		if _, ok, err := d.ClaimNextPendingDownload(ctx); !ok || err != nil {
			t.Fatalf("claim: ok=%v err=%v", ok, err)
		}
	}
	if err := d.CompleteDownload(ctx, "a"); err != nil {
		t.Fatalf("CompleteDownload: %v", err)
	}
	if err := d.UpdateDownloadProgress(ctx, "b", 50); err != nil {
		t.Fatalf("UpdateDownloadProgress: %v", err)
	}

	n, err := d.ResetStaleDownloads(ctx)
	if err != nil || n != 1 {
		t.Fatalf("ResetStaleDownloads: n=%d err=%v", n, err)
	}
	if got := mustGet(t, d, "b"); got.Status != StatusPending || got.Progress != 0 {
		t.Errorf("stale row not requeued: %+v", got)
	}
	if got := mustGet(t, d, "a").Status; got != StatusCompleted {
		t.Errorf("completed row changed to %q", got)
	}
}

func TestDefaultListKeepsEveryActiveDownload(t *testing.T) {
	ctx := context.Background()
	d := seedDownloads(t, "oldest-queued", "old-done")
	if err := d.CompleteDownload(ctx, "old-done"); err != nil {
		t.Fatal(err)
	}
	for i := range defaultDownloadLimit {
		id := fmt.Sprintf("done-%d", i)
		if err := d.CreateDownload(ctx, Download{ID: id, GameID: "clone-hero", ProviderID: "p", ProviderSongID: id, Status: StatusCompleted}); err != nil {
			t.Fatal(err)
		}
	}
	// The seeded rows are dated after the new ones; put them first in time.
	if _, err := d.db.ExecContext(ctx, `UPDATE downloads SET created_at = '2000-01-01 00:00:00' WHERE id IN ('oldest-queued', 'old-done')`); err != nil {
		t.Fatal(err)
	}
	list, err := d.ListDownloadsByGame(ctx, "clone-hero", 0)
	if err != nil || len(list) != defaultDownloadLimit+1 || list[len(list)-1].ID != "oldest-queued" {
		t.Errorf("got %d, %v", len(list), err)
	}
}

func TestDownloadMetaCarriesToARetry(t *testing.T) {
	d, ctx := memory(t)
	for _, dl := range []Download{
		{ID: "first", GameID: "clone-hero", ProviderID: "p", ProviderSongID: "s", Meta: `{"album":"A"}`},
		{ID: "retry", GameID: "clone-hero", ProviderID: "p", ProviderSongID: "s"},
		{ID: "other", GameID: "clone-hero", ProviderID: "p", ProviderSongID: "t"},
	} {
		if err := d.CreateDownload(ctx, dl); err != nil {
			t.Fatal(err)
		}
	}
	for id, want := range map[string]string{"retry": `{"album":"A"}`, "other": ""} {
		got, found, err := d.GetDownload(ctx, id)
		if err != nil || !found || got.Meta != want || got.FilePath != "" {
			t.Errorf("%s: %+v, %v", id, got, err)
		}
	}
}
