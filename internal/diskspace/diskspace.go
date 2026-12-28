// Package diskspace guards against filling up the drive that holds the songs.
package diskspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// SafetyMarginBytes is the free space that must remain after a write.
const SafetyMarginBytes uint64 = 256 * 1024 * 1024

// ErrInsufficientSpace means a write does not fit, or did not fit, on the drive.
var ErrInsufficientSpace = errors.New("insufficient disk space")

// free is replaced in tests.
var free = freeBytes

// CheckSpace returns an error wrapping ErrInsufficientSpace unless requiredBytes
// plus SafetyMarginBytes are free on the drive of path. The path does not have to
// exist yet. Any other error means the free space could not be determined.
func CheckSpace(path string, requiredBytes uint64) error {
	dir, err := existingDir(path)
	if err != nil {
		return fmt.Errorf("check disk space of %s: %w", path, err)
	}
	available, err := free(dir)
	if err != nil {
		return fmt.Errorf("check disk space of %s: %w", dir, err)
	}
	// Written as a subtraction so that a huge requiredBytes cannot overflow.
	if available < SafetyMarginBytes || available-SafetyMarginBytes < requiredBytes {
		const mib = 1 << 20
		return fmt.Errorf("%w for %s: %d MiB free, need %d MiB plus a %d MiB safety margin",
			ErrInsufficientSpace, path, available/mib, requiredBytes/mib, SafetyMarginBytes/mib)
	}
	return nil
}

// existingDir returns path, or its nearest parent that is an existing directory.
func existingDir(path string) (string, error) {
	dir, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	for {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return dir, nil // the query on it reports what is wrong
		}
		dir = parent
	}
}

// IsDiskFull reports whether err was caused by a full drive.
func IsDiskFull(err error) bool {
	return errors.Is(err, ErrInsufficientSpace) || errors.Is(err, syscall.ENOSPC) || isPlatformDiskFull(err)
}
