package diskspace

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
)

func mockFree(t *testing.T, available uint64, err error) *string {
	t.Helper()
	queried := new(string)
	old := free
	free = func(dir string) (uint64, error) { *queried = dir; return available, err }
	t.Cleanup(func() { free = old })
	return queried
}

func TestCheckSpace(t *testing.T) {
	for _, c := range []struct {
		available, required uint64
		ok                  bool
	}{
		{SafetyMarginBytes, 0, true},
		{SafetyMarginBytes - 1, 0, false},
		{SafetyMarginBytes + 100, 100, true},
		{SafetyMarginBytes + 100, 101, false},
		{SafetyMarginBytes + 100, math.MaxUint64, false},
	} {
		mockFree(t, c.available, nil)
		err := CheckSpace(t.TempDir(), c.required)
		if (err == nil) != c.ok || (!c.ok && !errors.Is(err, ErrInsufficientSpace)) {
			t.Errorf("free %d, required %d: %v", c.available, c.required, err)
		}
	}
}

func TestCheckSpaceUsesNearestExistingParent(t *testing.T) {
	queried := mockFree(t, math.MaxUint64, nil)
	root := t.TempDir()
	if err := CheckSpace(filepath.Join(root, "missing", "songs"), 1); err != nil || *queried != root {
		t.Fatalf("queried %q, want %q (%v)", *queried, root, err)
	}
}

func TestCheckSpaceQueryFailureIsNotDiskFull(t *testing.T) {
	mockFree(t, 0, fs.ErrPermission)
	if err := CheckSpace(t.TempDir(), 0); !errors.Is(err, fs.ErrPermission) || IsDiskFull(err) {
		t.Fatalf("got %v", err)
	}
}

func TestFreeBytesOnRealDrive(t *testing.T) {
	if n, err := freeBytes(t.TempDir()); err != nil || n == 0 {
		t.Fatalf("got %d, %v", n, err)
	}
}

func TestIsDiskFull(t *testing.T) {
	full := []error{ErrInsufficientSpace, syscall.ENOSPC}
	if runtime.GOOS == "windows" {
		full = append(full, syscall.Errno(112), syscall.Errno(39))
	}
	for _, err := range full {
		wrapped := fmt.Errorf("write: %w", &fs.PathError{Op: "write", Path: "a", Err: err})
		if !IsDiskFull(wrapped) {
			t.Errorf("%v: not detected", err)
		}
	}
	for _, err := range []error{nil, fs.ErrNotExist, errors.New("disk")} {
		if IsDiskFull(err) {
			t.Errorf("%v: false positive", err)
		}
	}
}
