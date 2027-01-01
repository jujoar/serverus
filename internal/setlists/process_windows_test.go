package setlists

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProcessRunning(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if !processRunning(filepath.Base(self)) {
		t.Errorf("did not find the test itself, %s", filepath.Base(self))
	}
	if processRunning("no such program.exe") {
		t.Error("found a program that does not run")
	}
}
