package process

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestIDs(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ids, err := IDs(filepath.Base(self))
	if err != nil || !slices.Contains(ids, uint32(os.Getpid())) {
		t.Errorf("did not find the test itself: %v, %v", ids, err)
	}
	if ids, err := IDs("no such program.exe"); err != nil || len(ids) != 0 {
		t.Errorf("found a program that does not run: %v, %v", ids, err)
	}
}

func TestPath(t *testing.T) {
	want, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	got, err := Path(uint32(os.Getpid()))
	if err != nil {
		t.Fatal(err)
	}
	// Compared as files: either name may be in its short (8.3) form.
	gotFile, gotErr := os.Stat(got)
	wantFile, wantErr := os.Stat(want)
	if gotErr != nil || wantErr != nil || !os.SameFile(gotFile, wantFile) {
		t.Errorf("this process: %q (%v), want %q (%v)", got, gotErr, want, wantErr)
	}
	if got, err := Path(0); err == nil {
		t.Errorf("the idle process: %q", got)
	}
}
