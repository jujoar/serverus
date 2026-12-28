//go:build linux || darwin

package diskspace

import "syscall"

// freeBytes returns the space available to unprivileged users.
func freeBytes(dir string) (uint64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, err
	}
	return uint64(st.Bavail) * uint64(st.Bsize), nil
}

// ENOSPC, the only disk-full error here, is already covered by IsDiskFull.
func isPlatformDiskFull(error) bool { return false }
