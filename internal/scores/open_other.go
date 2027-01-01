//go:build !windows

package scores

import "os"

// openShared opens path for reading only; other systems let it change meanwhile.
func openShared(path string) (*os.File, error) { return os.Open(path) }
