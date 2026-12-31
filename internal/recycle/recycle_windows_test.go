//go:build windows && (amd64 || arm64)

package recycle

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

func TestStructLayout(t *testing.T) {
	var op shFileOpStruct
	got := []uintptr{unsafe.Offsetof(op.from), unsafe.Offsetof(op.flags),
		unsafe.Offsetof(op.anyOperationsAborted), unsafe.Sizeof(op)}
	for i, want := range []uintptr{16, 32, 36, 56} {
		if got[i] != want {
			t.Fatalf("layout = %v", got)
		}
	}
}

// The guards refuse before anything is touched.
func TestRefusesWhatWindowsWouldDestroy(t *testing.T) {
	for _, path := range []string{`\\server\share\Songs\x`, `C:\` + strings.Repeat("a", maxPath)} {
		if err := check(path); !errors.Is(err, ErrUnavailable) {
			t.Errorf("check(%.40q) = %v", path, err)
		}
	}
	if err := check(`C:\Songs\*`); err == nil {
		t.Error("a wildcard was accepted")
	}
}

func TestTempDirHasABin(t *testing.T) {
	v, err := volumeOf(filepath.Join(t.TempDir(), "song"))
	if err != nil {
		t.Fatal(err)
	}
	if v.driveType != driveFixed {
		t.Skip("the temp folder is not on a fixed drive")
	}
	if !v.disabled && v.accepts(1) != nil {
		t.Errorf("volume %+v", v)
	}
}

// Moves a real folder to the real Recycle Bin, so it only runs when asked to.
// The folder is left there, under SERVERUS_RECYCLE_DIR, for restoring by hand.
func TestRealRecycleBin(t *testing.T) {
	base := os.Getenv("SERVERUS_RECYCLE_DIR")
	if base == "" {
		t.Skip("set SERVERUS_RECYCLE_DIR to run")
	}
	dir := filepath.Join(base, "Serverus recycle test ü曲")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "song.ini"), []byte("[song]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Remove(dir, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("still there:", err)
	}
}
