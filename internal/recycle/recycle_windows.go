//go:build windows && (amd64 || arm64)

package recycle

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	shFileOperation = syscall.NewLazyDLL("shell32.dll").NewProc("SHFileOperationW")
	coInitializeEx  = syscall.NewLazyDLL("ole32.dll").NewProc("CoInitializeEx")
	coUninitialize  = syscall.NewLazyDLL("ole32.dll").NewProc("CoUninitialize")
)

const (
	foDelete          = 3
	fofSilent         = 0x0004
	fofNoConfirmation = 0x0010
	fofAllowUndo      = 0x0040
	fofNoErrorUI      = 0x0400
	// Should a check here ever miss, Windows asks before it destroys anything.
	fofWantNukeWarning = 0x4000
)

// shFileOpStruct is SHFILEOPSTRUCTW as laid out on 64-bit Windows; on 32-bit it
// is packed, hence the build constraint.
type shFileOpStruct struct {
	hwnd                 uintptr
	wFunc                uint32
	from, to             *uint16
	flags                uint16
	anyOperationsAborted int32
	nameMappings         uintptr
	progressTitle        *uint16
}

func moveToBin(path string) error {
	path, err := filepath.Abs(path) // a relative path is destroyed, not recycled
	if err != nil {
		return err
	}
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err := check(path); err != nil {
		return err
	}
	from, err := syscall.UTF16FromString(path)
	if err != nil {
		return err
	}
	from = append(from, 0) // the list of paths ends with a second NUL

	// The shell wants COM on the thread that calls it.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const apartmentThreaded, disableOLE1 = 0x2, 0x4
	if hr, _, _ := coInitializeEx.Call(0, apartmentThreaded|disableOLE1); int32(hr) >= 0 {
		defer coUninitialize.Call()
	}
	op := shFileOpStruct{wFunc: foDelete, from: &from[0],
		flags: fofAllowUndo | fofNoConfirmation | fofSilent | fofNoErrorUI | fofWantNukeWarning}
	code, _, _ := shFileOperation.Call(uintptr(unsafe.Pointer(&op)))
	runtime.KeepAlive(from)
	if code != 0 || op.anyOperationsAborted != 0 {
		return fmt.Errorf("%w: code %#x", ErrFailed, code)
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: it is still there", ErrFailed)
	}
	return nil
}

// check refuses whatever Windows would destroy instead of keeping.
func check(path string) error {
	switch {
	case isUNC(path):
		return fmt.Errorf("%w: it is on a network share", ErrUnavailable)
	case len(path) >= maxPath:
		return fmt.Errorf("%w: its path is too long", ErrUnavailable)
	case strings.ContainsAny(path, "*?"): // the shell would expand them
		return fmt.Errorf("%w: unsafe path", ErrFailed)
	}
	v, err := volumeOf(path)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	var size int64
	err = filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err == nil {
			size += info.Size()
		}
		return err
	})
	if err != nil {
		return fmt.Errorf("%w: %w", ErrFailed, err)
	}
	return v.accepts(size)
}
