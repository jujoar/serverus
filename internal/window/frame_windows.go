package window

import (
	"fmt"
	"log/slog"
	"runtime"
	"unsafe"
)

// The window around WebView2: its messages, size, focus and fullscreen.

const startTimer = 1

func (s *session) message(msg uint32, wParam, lParam uintptr) (handled bool) {
	switch msg {
	case wmSize:
		s.sized(wParam == sizeMinimized)
	case wmMove:
		if s.ctl != nil {
			_ = s.ctl.call(ctlMoved)
		}
	case wmSetFocus:
		s.focus()
	case wmActivate:
		// Left by other means: there is no longer anything to go back to.
		if wParam&0xFFFF == 0 {
			s.previous = 0
		}
		return false
	case wmDpiChanged: // moved to a screen of another scaling
		var to rect
		moveMemory.Call(uintptr(unsafe.Pointer(&to)), lParam, unsafe.Sizeof(to))
		if !s.fullscreen {
			s.moveTo(to, swpNoZOrder|swpNoActivate)
		}
	case wmDisplayChange: // a handheld was docked or undocked
		if s.fullscreen {
			s.cover()
		}
		return false
	case wmTimer:
		s.fail(fmt.Errorf("WebView2 did not start within %s", startLimit))
	case wmClose:
		s.close()
	default:
		return false
	}
	return true
}

// focus puts the keyboard in the page, which is also what lets it read a
// gamepad: it ignores one while it does not have the focus. Only the window in
// front gets it, so that a game's button presses never drive the page behind.
func (s *session) focus() {
	if front, _, _ := getForegroundWindow.Call(); s.ctl == nil || front != s.hwnd {
		return
	}
	const programmatic = 0
	_ = s.ctl.call(ctlMoveFocus, programmatic)
}

func (s *session) sized(minimized bool) {
	if s.ctl == nil {
		return
	}
	if minimized { // stops drawing, and with it the gamepad polling
		_ = s.ctl.call(ctlPutVisible, 0)
		return
	}
	s.resize()
}

func (s *session) resize() {
	var r rect
	getClientRect.Call(s.hwnd, uintptr(unsafe.Pointer(&r)))
	_ = s.ctl.call(ctlPutVisible, 1)
	if runtime.GOARCH == "arm64" { // there a RECT travels in two registers
		words := *(*[2]uint64)(unsafe.Pointer(&r))
		_ = s.ctl.call(ctlPutBounds, uintptr(words[0]), uintptr(words[1]))
		return
	}
	_ = s.ctl.call(ctlPutBounds, uintptr(unsafe.Pointer(&r)))
}

func (s *session) moveTo(r rect, flags uintptr) {
	setWindowPos.Call(s.hwnd, 0, uintptr(r.Left), uintptr(r.Top),
		uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), flags)
}

func monitor(handle uintptr) monitorInfo {
	info := monitorInfo{}
	info.size = uint32(unsafe.Sizeof(info))
	getMonitorInfo.Call(handle, uintptr(unsafe.Pointer(&info)))
	return info
}

func (s *session) monitor() monitorInfo {
	handle, _, _ := monitorFromWindow.Call(s.hwnd, monitorNearest)
	return monitor(handle)
}

// place puts the new window where the last one was, or in the middle.
func (s *session) place() {
	saved, ok := loadPlacement(s.host.opts.DataDir)
	if !ok {
		dpi, _, _ := getDpiForWindow.Call(s.hwnd)
		s.moveTo(centered(s.monitor().work, int32(dpi)), swpNoZOrder|swpNoActivate)
		return
	}
	handle, _, _ := monitorFromRect.Call(uintptr(unsafe.Pointer(&saved.Rect)), monitorNearest)
	at := monitor(handle)
	// A placement is relative to the work area rather than to the screen.
	work := rect{at.screen.Left, at.screen.Top,
		at.screen.Left + at.work.Right - at.work.Left, at.screen.Top + at.work.Bottom - at.work.Top}
	w := windowPlacement{show: swHide, normal: fit(saved.Rect, work)}
	if saved.Maximized {
		w.show = swMaximize
	}
	s.setPlacement(&w)
}

func (s *session) placement() (w windowPlacement) {
	w.length = uint32(unsafe.Sizeof(w))
	getWindowPlacement.Call(s.hwnd, uintptr(unsafe.Pointer(&w)))
	return w
}

func (s *session) setPlacement(w *windowPlacement) {
	w.length = uint32(unsafe.Sizeof(*w))
	setWindowPlacement.Call(s.hwnd, uintptr(unsafe.Pointer(w)))
}

// remember saves where the window is, or was before fullscreen.
func (s *session) remember() {
	w := s.before
	if !s.fullscreen {
		w = s.placement()
	}
	const restoreToMaximized = 2
	maximized := w.show == swMaximize || (w.show == swShowMinimized && w.flags&restoreToMaximized != 0)
	if err := savePlacement(s.host.opts.DataDir, placement{Rect: w.normal, Maximized: maximized}); err != nil {
		slog.Warn("could not save the window's position", "err", err)
	}
}

// setFullscreen switches between a borderless window over the whole screen and
// the window as it was.
func (s *session) setFullscreen(on bool) {
	if on == s.fullscreen {
		return
	}
	if on {
		if iconic, _, _ := isIconic.Call(s.hwnd); iconic != 0 {
			showWindow.Call(s.hwnd, swRestore)
		}
		s.before = s.placement()
		if s.before.show != swMaximize {
			s.before.show = swNormal // not hidden, as at startup
		}
		s.style, _, _ = getWindowLong.Call(s.hwnd, gwlStyle)
		setWindowLong.Call(s.hwnd, gwlStyle, s.style&^wsOverlappedWindow)
		s.fullscreen = true
		s.cover()
	} else {
		s.fullscreen = false
		visible, _, _ := isWindowVisible.Call(s.hwnd)
		style := s.style &^ wsVisible
		if visible != 0 {
			style |= wsVisible
		}
		setWindowLong.Call(s.hwnd, gwlStyle, style)
		s.setPlacement(&s.before)
		setWindowPos.Call(s.hwnd, 0, 0, 0, 0, 0,
			swpNoMove|swpNoSize|swpNoZOrder|swpNoOwnerZOrder|swpFrameChanged)
	}
	s.host.fullscreen.Store(on)
	s.tellFullscreen()
}

func (s *session) cover() {
	s.moveTo(s.monitor().screen, swpNoOwnerZOrder|swpFrameChanged)
}
