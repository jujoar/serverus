// Package process finds the programs running on this computer.
package process

import (
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

// IDs returns the process IDs of the programs called name, such as "YARG.exe".
func IDs(name string) ([]uint32, error) {
	snapshot, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	defer syscall.CloseHandle(snapshot)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	var found []uint32
	for err = syscall.Process32First(snapshot, &entry); err == nil; err = syscall.Process32Next(snapshot, &entry) {
		if strings.EqualFold(syscall.UTF16ToString(entry.ExeFile[:]), name) {
			found = append(found, entry.ProcessID)
		}
	}
	return found, nil
}
