package launcher

import (
	"syscall"
	"unsafe"
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	getLogicalDrives = kernel32.NewProc("GetLogicalDrives")
	getDriveType     = kernel32.NewProc("GetDriveTypeW")
)

// fixedDrives lists the roots of the drives built into this computer. Network
// and removable ones, which may take long to answer, are left out.
func fixedDrives() (roots []string) {
	const fixed = 3
	mask, _, _ := getLogicalDrives.Call()
	for i := range 26 {
		if mask&(1<<i) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		name, err := syscall.UTF16PtrFromString(root)
		if err != nil {
			continue
		}
		if kind, _, _ := getDriveType.Call(uintptr(unsafe.Pointer(name))); kind == fixed {
			roots = append(roots, root)
		}
	}
	return roots
}
