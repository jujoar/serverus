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

// The right that reads a program's path, also of an elevated one of this user.
const queryLimitedInformation = 0x1000

var queryImageName = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryFullProcessImageNameW")

// Path returns the full path of the program a process runs.
func Path(id uint32) (string, error) {
	handle, err := syscall.OpenProcess(queryLimitedInformation, false, id)
	if err != nil {
		return "", fmt.Errorf("open process %d: %w", id, err)
	}
	defer syscall.CloseHandle(handle)
	buf := make([]uint16, 32*1024) // the longest a Windows path can be
	size := uint32(len(buf))
	ok, _, err := queryImageName.Call(uintptr(handle), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return "", fmt.Errorf("read the path of process %d: %w", id, err)
	}
	return syscall.UTF16ToString(buf[:size]), nil
}
