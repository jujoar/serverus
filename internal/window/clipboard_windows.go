package window

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	openClipboard    = user32.NewProc("OpenClipboard")
	emptyClipboard   = user32.NewProc("EmptyClipboard")
	setClipboardData = user32.NewProc("SetClipboardData")
	closeClipboard   = user32.NewProc("CloseClipboard")
	globalAlloc      = kernel32.NewProc("GlobalAlloc")
	globalLock       = kernel32.NewProc("GlobalLock")
	globalUnlock     = kernel32.NewProc("GlobalUnlock")
	globalFree       = kernel32.NewProc("GlobalFree")
)

// setClipboard replaces the clipboard with text, for the window owner.
func setClipboard(owner uintptr, text string) error {
	const moveable, unicodeText = 0x2, 13
	chars, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}
	size := uintptr(len(chars)) * unsafe.Sizeof(chars[0])
	memory, _, err := globalAlloc.Call(moveable, size)
	if memory == 0 {
		return fmt.Errorf("allocate: %w", err)
	}
	// The clipboard owns the memory once it takes it.
	taken := false
	defer func() {
		if !taken {
			globalFree.Call(memory)
		}
	}()
	at, _, err := globalLock.Call(memory)
	if at == 0 {
		return fmt.Errorf("lock: %w", err)
	}
	moveMemory.Call(at, uintptr(unsafe.Pointer(&chars[0])), size)
	globalUnlock.Call(memory)

	if ok, _, err := openClipboard.Call(owner); ok == 0 {
		return fmt.Errorf("open the clipboard: %w", err)
	}
	defer closeClipboard.Call()
	if ok, _, err := emptyClipboard.Call(); ok == 0 {
		return fmt.Errorf("empty the clipboard: %w", err)
	}
	if ok, _, err := setClipboardData.Call(unicodeText, memory); ok == 0 {
		return fmt.Errorf("set the clipboard: %w", err)
	}
	taken = true
	return nil
}
