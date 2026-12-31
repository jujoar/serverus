//go:build !windows || (!amd64 && !arm64)

package recycle

// moveToBin: there is no Recycle Bin to move to here.
func moveToBin(string) error { return ErrUnavailable }
