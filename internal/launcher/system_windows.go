package launcher

import (
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"unsafe"
)

const (
	detachedProcess  = 0x00000008
	newProcessGroup  = 0x00000200
	breakawayFromJob = 0x01000000
)

// start runs the program at path on its own, so that closing or updating
// Serverus leaves it running. No shell is involved.
func start(path string, args []string) (err error) {
	// A job that Serverus belongs to may not allow leaving it.
	for _, flags := range []uint32{detachedProcess | newProcessGroup | breakawayFromJob,
		detachedProcess | newProcessGroup} {
		cmd := exec.Command(path, args...)
		cmd.Dir = filepath.Dir(path)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags}
		if err = cmd.Start(); err == nil {
			return cmd.Process.Release()
		}
		if !errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
			break
		}
	}
	return err
}

var (
	user32              = syscall.NewLazyDLL("user32.dll")
	findWindowEx        = user32.NewProc("FindWindowExW")
	getWindow           = user32.NewProc("GetWindow")
	getWindowProcessID  = user32.NewProc("GetWindowThreadProcessId")
	isWindowVisible     = user32.NewProc("IsWindowVisible")
	isIconic            = user32.NewProc("IsIconic")
	showWindowAsync     = user32.NewProc("ShowWindowAsync")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
)

// focus brings a window of one of these processes to the front. Windows allows
// that only to the program in front, so a click in another one, or on another
// device, is refused: it is then false.
func focus(processIDs []uint32) bool {
	const owner, restore = 4, 9
	var after uintptr
	for {
		hwnd, _, _ := findWindowEx.Call(0, after, 0, 0)
		if hwnd == 0 {
			return false
		}
		after = hwnd
		if visible, _, _ := isWindowVisible.Call(hwnd); visible == 0 {
			continue
		}
		if owned, _, _ := getWindow.Call(hwnd, owner); owned != 0 {
			continue
		}
		var id uint32
		getWindowProcessID.Call(hwnd, uintptr(unsafe.Pointer(&id)))
		if !slices.Contains(processIDs, id) {
			continue
		}
		if iconic, _, _ := isIconic.Call(hwnd); iconic != 0 {
			showWindowAsync.Call(hwnd, restore) // never waits for a hung game
		}
		ok, _, _ := setForegroundWindow.Call(hwnd)
		return ok != 0
	}
}
