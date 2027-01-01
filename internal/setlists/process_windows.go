package setlists

import (
	"strings"
	"syscall"
	"unsafe"
)

// gameProcess is the program that loads setlists as it starts.
const gameProcess = "Clone Hero.exe"

// GameRunning reports whether Clone Hero is running on this computer.
func GameRunning() bool { return processRunning(gameProcess) }

func processRunning(name string) bool {
	snapshot, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(snapshot)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = syscall.Process32First(snapshot, &entry); err == nil; err = syscall.Process32Next(snapshot, &entry) {
		if strings.EqualFold(syscall.UTF16ToString(entry.ExeFile[:]), name) {
			return true
		}
	}
	return false
}

// YargRunning reports whether YARG is running on this computer. It loads its
// playlists only as it starts.
func YargRunning() bool { return processRunning("YARG.exe") }
