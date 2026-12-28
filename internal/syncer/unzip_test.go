package syncer

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestSafePathRejectsEscapes(t *testing.T) {
	root := t.TempDir()
	for _, rel := range []string{".", "..", "../x", "a/../../x", "/abs", `a\b`, "C:/x", "a:stream", ".serverus-1/x"} {
		if _, err := safePath(root, rel); err == nil {
			t.Errorf("%q accepted", rel)
		}
	}
	if _, err := safePath(root, "Artist - Song/notes.chart"); err != nil {
		t.Error(err)
	}
}

func TestUnzipRejectsHostileArchives(t *testing.T) {
	for name, entry := range map[string]string{"escape": "../evil", "too large": "big"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			archive := filepath.Join(dir, "a.zip")
			f, err := os.Create(archive)
			if err != nil {
				t.Fatal(err)
			}
			w := zip.NewWriter(f)
			out, err := w.Create(entry)
			if err == nil {
				_, err = out.Write([]byte("0123456789"))
			}
			if err != nil || w.Close() != nil || f.Close() != nil {
				t.Fatal("cannot build archive", err)
			}
			if err := unzip(archive, filepath.Join(dir, "out"), 5); err == nil {
				t.Error("accepted")
			}
			if _, err := os.Stat(filepath.Join(dir, "evil")); err == nil {
				t.Error("wrote outside the destination")
			}
		})
	}
}
