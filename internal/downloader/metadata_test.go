package downloader

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"serverus/internal/db"
	"serverus/internal/providers"
)

func taggedSNG(pairs ...string) []byte {
	b := bytes.NewBufferString("SNGPKG")
	le := binary.LittleEndian
	binary.Write(b, le, uint32(1))
	b.Write(make([]byte, 16))
	binary.Write(b, le, [2]uint64{0, uint64(len(pairs) / 2)})
	for _, s := range pairs {
		binary.Write(b, le, uint32(len(s)))
		b.WriteString(s)
	}
	return b.Bytes()
}

func TestMetadataFromDownloadedSng(t *testing.T) {
	w, store, _ := setup(t, fakeProvider{download: func(_ context.Context, id, dir string, _ providers.ProgressFunc) (string, error) {
		path := filepath.Join(dir, id+".sng")
		return path, os.WriteFile(path, taggedSNG("name", "<b>Song</b>", "artist", "Band", "charter", "Me"), 0o600)
	}})
	blank := enqueue(t, w, "blank")
	named, err := w.Enqueue(context.Background(), db.Download{GameID: game, ProviderID: "fake", ProviderSongID: "named", Title: "Kept"})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		job, ok, err := store.ClaimNextPendingDownload(context.Background())
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		w.processOne(context.Background(), job)
	}
	for id, want := range map[string][3]string{blank.ID: {"Song", "Band", "Me"}, named.ID: {"Kept", "", ""}} {
		d, _, err := store.GetDownload(context.Background(), id)
		if got := [3]string{d.Title, d.Artist, d.Charter}; err != nil || got != want || d.Status != db.StatusCompleted {
			t.Errorf("got %v %s (%v), want %v", got, d.Status, err, want)
		}
	}
}
