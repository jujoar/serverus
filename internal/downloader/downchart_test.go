package downloader

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"serverus/internal/db"
	"serverus/internal/downcharter"
	"serverus/internal/providers"
)

// chartSng packs an Expert-only notes.chart into a .sng with a zero mask.
func chartSng(section string) []byte {
	var chart strings.Builder
	chart.WriteString("[Song]\n{\n  Resolution = 192\n}\n[" + section + "]\n{\n")
	for i := range 64 {
		fmt.Fprintf(&chart, "  %d = N %d 0\n", i*96, i%5)
	}
	chart.WriteString("}\n")
	data := []byte(chart.String())
	for i := range data {
		data[i] ^= byte(i)
	}
	le, name := binary.LittleEndian, "notes.chart"
	out := le.AppendUint32([]byte("SNGPKG"), 1)
	out = append(out, make([]byte, 16)...)            // mask
	out = le.AppendUint64(le.AppendUint64(out, 8), 0) // no metadata
	index := 8 + 1 + len(name) + 16                   // count and one entry
	out = le.AppendUint64(le.AppendUint64(out, uint64(index)), 1)
	offset := len(out) + index - 8 + 8 // past the entry and the data length
	out = append(append(out, byte(len(name))), name...)
	out = le.AppendUint64(le.AppendUint64(out, uint64(len(data))), uint64(offset))
	return append(le.AppendUint64(out, uint64(len(data))), data...)
}

func TestDownloadWithDownchart(t *testing.T) {
	for _, tc := range []struct {
		name, section, note string
		downchart, readOnly bool
		changed             bool
	}{
		{name: "asked", section: "ExpertSingle", downchart: true, changed: true,
			note: "Added difficulties: guitar Hard, Medium, Easy."},
		{name: "not asked", section: "ExpertSingle"},
		{name: "no 5-fret chart", section: "ExpertDrums", downchart: true,
			note: "No difficulties to generate."},
		{name: "read-only", section: "ExpertSingle", downchart: true, readOnly: true,
			note: "Kept the original chart: this node is read-only."},
		{name: "unreadable chart", section: "ExpertSingle]\n{\n}\n[ExpertSingle", downchart: true,
			note: "Kept the original chart: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := chartSng(tc.section)
			w, store, dir := setup(t, fakeProvider{download: func(_ context.Context, id, dir string, _ providers.ProgressFunc) (string, error) {
				path := filepath.Join(dir, id+".sng")
				return path, os.WriteFile(path, original, 0o644)
			}})
			w.Writable = func() bool { return !tc.readOnly }
			start(t, w)
			queued, err := w.Enqueue(context.Background(), db.Download{
				GameID: game, ProviderID: "fake", ProviderSongID: "s", Downchart: tc.downchart})
			if err != nil {
				t.Fatal(err)
			}
			got := get(t, store, queued.ID)
			for deadline := time.Now().Add(5 * time.Second); got.Status != db.StatusCompleted; got = get(t, store, queued.ID) {
				if got.Status == db.StatusFailed || time.Now().After(deadline) {
					t.Fatalf("download: %+v", got)
				}
				time.Sleep(5 * time.Millisecond)
			}
			if !strings.HasPrefix(got.Note, tc.note) || (tc.note == "") != (got.Note == "") {
				t.Errorf("note %q, want %q", got.Note, tc.note)
			}
			path := filepath.Join(dir, "s.sng")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(data, original) == tc.changed {
				t.Errorf("song changed = %v, want %v", !tc.changed, tc.changed)
			}
			if tc.changed {
				report, err := downcharter.Inspect(path)
				if err != nil || len(report.Files[0].Instruments[0].Missing) != 0 {
					t.Errorf("inspect: %+v, %v", report, err)
				}
			}
			// The catalog holds the final file, and nothing is left behind.
			songs, err := store.ListSongsByGame(context.Background(), game)
			if err != nil || len(songs) != 1 || songs[0].FileSize != int64(len(data)) {
				t.Errorf("songs %+v, %v", songs, err)
			}
			if left, _ := filepath.Glob(filepath.Join(dir, ".serverus-*")); len(left) != 0 {
				t.Errorf("temp files left: %v", left)
			}
		})
	}
}
