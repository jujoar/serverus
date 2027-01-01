package window

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// The global shortcut belongs to the window's thread, whose messages bring its
// presses. It needs neither a window on screen nor WebView2.

const (
	wmHotkey = 0x0312
	hotkeyID = 1
)

// Replaced by tests, which take no shortcut from the computer running them.
var (
	registerHotKey = func(hwnd uintptr, id int, mods, key uint32) error {
		ok, _, err := registerHotKeyProc.Call(hwnd, uintptr(id), uintptr(mods), uintptr(key))
		if ok == 0 {
			return err
		}
		return nil
	}
	unregisterHotKey = func(hwnd uintptr, id int) { unregisterHotKeyProc.Call(hwnd, uintptr(id)) }

	registerHotKeyProc   = user32.NewProc("RegisterHotKey")
	unregisterHotKeyProc = user32.NewProc("UnregisterHotKey")
)

var errClosed = errors.New("the window is closed for good")

// SetHotkey takes the global shortcut named, one of Hotkeys, in place of the one
// it held; "" holds none. pressed is called on its own goroutine. Close releases
// the shortcut.
func (h *Host) SetHotkey(name string, pressed func()) error {
	var mods, key uint32
	if name != "" {
		var err error
		if mods, key, err = parseHotkey(name); err != nil {
			return err
		}
	}
	t, err := h.hotkeyThread(name != "")
	if err != nil || t == nil {
		return err
	}
	done := make(chan error, 1)
	t.post(func() {
		t.releaseHotkey()
		if name == "" {
			done <- nil
			return
		}
		err := registerHotKey(t.hwnd, hotkeyID, mods|modNoRepeat, key)
		const alreadyRegistered = syscall.Errno(1409)
		switch {
		case errors.Is(err, alreadyRegistered):
			err = ErrHotkeyTaken
		case err != nil:
			err = fmt.Errorf("register the shortcut: %w", err)
		default:
			t.pressed = pressed
		}
		done <- err
	})
	select {
	case err := <-done:
		return err
	case <-t.done:
		return errClosed
	}
}

// hotkeyThread is the window's thread, started if create is true. It is nil
// where there is nothing to do.
func (h *Host) hotkeyThread(create bool) (*uiThread, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		if create {
			return nil, errClosed
		}
		return nil, nil
	}
	if h.thread == nil && create {
		t, err := startThread()
		if err != nil {
			return nil, err
		}
		h.thread = t
	}
	return h.thread, nil
}

// releaseHotkey must run on the thread that took the shortcut.
func (t *uiThread) releaseHotkey() {
	if t.pressed != nil {
		unregisterHotKey(t.hwnd, hotkeyID)
		t.pressed = nil
	}
}

// Retreat hides the window if it is in front, and goes back to what was there
// before, such as a game. It is false if there was nothing in front to hide.
func (h *Host) Retreat() bool {
	t, _ := h.hotkeyThread(false)
	if t == nil {
		return false
	}
	done := make(chan bool, 1)
	t.post(func() { done <- t.win != nil && t.win.retreat() })
	select {
	case hidden := <-done:
		return hidden
	case <-t.done:
		return false
	}
}

func (s *session) retreat() bool {
	if front, _, _ := getForegroundWindow.Call(); front != s.hwnd {
		return false
	}
	if visible, _, _ := isWindowVisible.Call(s.previous); s.previous != 0 && visible != 0 {
		// A game in exclusive fullscreen was minimized by switching away from it.
		if iconic, _, _ := isIconic.Call(s.previous); iconic != 0 {
			showWindowAsync.Call(s.previous, swRestore)
		}
		if ok, _, _ := setForegroundWindow.Call(s.previous); ok != 0 {
			showWindow.Call(s.hwnd, swShowMinNoActive)
			return true
		}
	}
	showWindow.Call(s.hwnd, swMinimize) // which activates the next window
	return true
}

// comingFrom remembers the other program's window that is in front, which
// retreat goes back to.
func (s *session) comingFrom() {
	front, _, _ := getForegroundWindow.Call()
	if front == 0 || front == s.hwnd {
		return
	}
	var owner uint32
	getWindowProcessID.Call(front, uintptr(unsafe.Pointer(&owner)))
	if int(owner) != os.Getpid() { // not the tray's menu or a dialog of ours
		s.previous = front
	}
}
