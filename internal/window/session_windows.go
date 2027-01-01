package window

import (
	"log/slog"
	"time"
	"unsafe"
)

// session is one window and its WebView2, from opening to closing. All of it is
// used on the window's thread.
type session struct {
	host      *Host
	thread    *uiThread
	url, app  string // what to load, and the app's address, whose origin is kept
	version   string
	hwnd      uintptr
	failed    func(error)
	options   *envOptions
	env       *comObject // nil until WebView2 has started
	ctl, view *comObject

	fullscreen bool
	style      uintptr         // the window's, before fullscreen
	before     windowPlacement // where it was, before fullscreen
	gone       bool            // closed; late callbacks do nothing
	previous   uintptr         // what was in front before this window was shown
}

// How long WebView2 may take to start before the browser is used instead.
const startLimit = 30 * time.Second

func (h *Host) newSession(t *uiThread, found installation, url string, fullscreen bool, failed func(error)) {
	s := &session{host: h, thread: t, url: url, app: url, version: found.version, failed: failed}
	hwnd, err := createWindow("Serverus", wsOverlappedWindow|wsClipChildren, 0)
	if err != nil {
		go failed(err)
		return
	}
	s.hwnd = hwnd
	s.comingFrom() // before going fullscreen, which activates the window
	t.win = s
	windows.Store(hwnd, messageTarget(s))
	h.showing.Store(true)
	s.place()
	if fullscreen {
		s.setFullscreen(true)
	}
	s.front()
	setTimer.Call(hwnd, startTimer, uintptr(startLimit/time.Millisecond), 0)
	if err := s.start(found); err != nil {
		s.fail(err)
	}
}

// show brings the open window to the front.
func (s *session) show(url string, fullscreen bool) {
	if url != s.app { // the port or address changed
		s.url, s.app = url, url
		s.navigate()
	}
	s.front()
	if fullscreen {
		s.setFullscreen(true)
	}
}

func (s *session) front() {
	s.comingFrom()
	command := uintptr(swShow)
	if iconic, _, _ := isIconic.Call(s.hwnd); iconic != 0 {
		command = swRestore
	}
	showWindow.Call(s.hwnd, command)
	setForegroundWindow.Call(s.hwnd)
	s.focus()
}

// fail gives up on the window and lets the caller open the UI another way.
func (s *session) fail(err error) {
	if s.gone {
		return
	}
	failed := s.failed
	s.destroy()
	go failed(err)
}

// close is the user's, or Serverus shutting down: where it was is remembered.
func (s *session) close() {
	if s.gone {
		return
	}
	s.remember()
	s.destroy()
}

func (s *session) destroy() {
	s.gone = true
	killTimer.Call(s.hwnd, startTimer)
	if s.ctl != nil {
		_ = s.ctl.call(ctlClose)
	}
	for _, o := range []*comObject{s.view, s.ctl, s.env} {
		if o != nil {
			o.release()
		}
	}
	s.view, s.ctl, s.env = nil, nil, nil
	windows.Delete(s.hwnd)
	destroyWindow.Call(s.hwnd)
	if s.thread.win == s {
		s.thread.win = nil
		s.host.showing.Store(false)
		s.host.fullscreen.Store(false)
	}
}

// waitForProcess returns once WebView2's browser has ended, so that an update or
// an uninstall finds its folder free. Messages still flow meanwhile.
func waitForProcess(id uint32) {
	if id == 0 {
		return
	}
	const synchronize = 0x00100000
	process, _, _ := openProcess.Call(synchronize, 0, uintptr(id))
	if process == 0 {
		return // already gone
	}
	defer closeHandle.Call(process)
	handles := [1]uintptr{process}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		const allInput = 0x04FF
		r, _, _ := msgWait.Call(1, uintptr(unsafe.Pointer(&handles[0])), 0, 100, allInput)
		if r == 0 { // the process ended
			return
		}
		var m winMsg
		for {
			const remove = 1
			if ok, _, _ := peekMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, remove); ok == 0 {
				break
			}
			translateMessage.Call(uintptr(unsafe.Pointer(&m)))
			dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		}
	}
	slog.Warn("the window's browser process did not end in time", "pid", id)
}
