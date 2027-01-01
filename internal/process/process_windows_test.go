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
