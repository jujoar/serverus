package mediasync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"serverus/internal/config"
	"serverus/internal/db"
)

var ctx = context.Background()

func sha(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func memory(t *testing.T) *db.DB {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func write(t *testing.T, path, content string) os.FileInfo {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestSumReadsAFileOnlyWhenItChanged(t *testing.T) {
	store := memory(t)
	path := filepath.Join(t.TempDir(), "video.mp4")
	info := write(t, path, "first")
	if got, err := Sum(ctx, store, path, info); err != nil || got != sha("first") {
		t.Fatal(got, err)
	}
	// Same size and mtime: the file is not read again.
	write(t, path, "other")
	if err := os.Chtimes(path, time.Time{}, info.ModTime()); err != nil {
		t.Fatal(err)
	}
	same, _ := os.Stat(path)
	if got, err := Sum(ctx, store, path, same); err != nil || got != sha("first") {
		t.Errorf("read again: %s %v", got, err)
	}
	if err := os.Chtimes(path, time.Time{}, info.ModTime().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	touched, _ := os.Stat(path)
	if got, err := Sum(ctx, store, path, touched); err != nil || got != sha("other") {
		t.Errorf("not read again: %s %v", got, err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := Sum(canceled, store, path, write(t, path, "a third one")); err == nil {
		t.Error("hashed after cancellation")
	}
}

func TestInventoryLeavesUnhashedFilesForLater(t *testing.T) {
	store := memory(t)
	root := t.TempDir()
	write(t, filepath.Join(root, "Highways", "a.png"), "image")
	write(t, filepath.Join(root, "Video Backgrounds", "b.mp4"), "video")
	lib := Library{Store: store, CustomDir: root}
	want := config.MediaSync{VisualImages: true, VisualVideos: true}

	inv, err := lib.Inventory(ctx, want, time.Now().Add(-time.Second))
	if err != nil || inv.Pending != 2 || len(inv.Visuals) != 0 {
		t.Fatalf("%+v %v", inv, err)
	}
	inv, err = lib.Inventory(ctx, want, time.Now().Add(time.Minute))
	if err != nil || inv.Pending != 0 || len(inv.Visuals) != 2 {
		t.Fatalf("%+v %v", inv, err)
	}
	// Known now, so no time is needed.
	inv, err = lib.Inventory(ctx, config.MediaSync{VisualImages: true}, time.Now().Add(-time.Second))
	if err != nil || len(inv.Visuals) != 1 || inv.Visuals[0].SHA256 != sha("image") {
		t.Fatalf("%+v %v", inv, err)
	}
}

func TestQueryRoundTripAndValidFile(t *testing.T) {
	for _, want := range []config.MediaSync{{}, {VisualImages: true}, {VisualVideos: true, SongVideos: true}} {
		if got := FromQuery(Query(want)); got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
	good := sha("x")
	if !ValidFile(good, 1) {
		t.Error("a good file refused")
	}
	for _, bad := range []struct {
		sha  string
		size int64
	}{{"", 1}, {"abc", 1}, {good[:62] + "zz", 1}, {good, 0}, {good, MaxFileBytes + 1}} {
		if ValidFile(bad.sha, bad.size) {
			t.Errorf("accepted %+v", bad)
		}
	}
}
