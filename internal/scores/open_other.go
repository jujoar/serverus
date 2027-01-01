//go:build !windows

package scores

import "os"

// OpenShared opens a game's file for reading only; other systems let it change
// meanwhile.
func OpenShared(path string) (*os.File, error) { return os.Open(path) }
