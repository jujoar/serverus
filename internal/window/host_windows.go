package window

import (
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// Host owns the one window of this process. Its methods may be called from any
// goroutine; the window itself lives on a thread of its own.
type Host struct {
	opts                Options
	showing, fullscreen atomic.Bool

	mu     sync.Mutex // guards thread and closed
	thread *uiThread
	closed bool
}

// uiThread is the thread that owns the window and WebView2, which both must be
// used from there only.
type uiThread struct {
	hwnd uintptr // takes the posts; owned windows come and go
	done chan struct{}
	// Used by this thread only.
	win     *session // nil without a window
	browser uint32   // the process ID of the last window's WebView2 browser
	pressed func()   // what the global shortcut does; nil while none is held

	mu    sync.Mutex
	queue []func()
}

// New returns a Host; nothing is created before Open.
func New(opts Options) *Host { return &Host{opts: opts} }

// Open shows url in the window, creating it if need be, and brings it to the
// front; fullscreen makes it so, and false leaves an open window as it is. It
// returns an error at once if WebView2 cannot work here, and calls failed later
// if the window could not be made.
func (h *Host) Open(url string, fullscreen bool, failed func(error)) error {
	found, err := findRuntime()
	if err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil // shutting down: nothing to show it in, and no need to
	}
	if h.thread == nil {
		t, err := startThread()
		if err != nil {
			return err
		}
		h.thread = t
	}
	t, url := h.thread, LocalURL(url)
	t.post(func() {
		if t.win != nil {
			t.win.show(url, fullscreen)
			return
		}
		h.newSession(t, found, url, fullscreen, failed)
	})
	return nil
}

// Showing reports whether the window is open, and whether it is fullscreen.
func (h *Host) Showing() (open, fullscreen bool) {
	return h.showing.Load(), h.fullscreen.Load()
}

// Close closes the window for good and waits for the browser behind it to end.
func (h *Host) Close() {
	h.mu.Lock()
	first, t := !h.closed, h.thread
	h.closed = true
	h.mu.Unlock()
	if t == nil {
		return
	}
	if first { // posted once: a second quit could be lost while the first waits
		t.post(func() {
			t.releaseHotkey()
			if t.win != nil {
				t.win.close()
			}
			waitForProcess(t.browser)
			destroyWindow.Call(t.hwnd)
			postQuitMessage.Call(0)
		})
	}
	select {
	case <-t.done:
	case <-time.After(15 * time.Second):
	}
}

func startThread() (*uiThread, error) {
	t := &uiThread{done: make(chan struct{})}
	ready := make(chan error, 1)
	go func() {
		defer close(t.done)
		// Never unlocked, so the thread ends with this goroutine.
		runtime.LockOSThread()
		setThreadDPI.Call(^uintptr(3)) // per monitor v2
		const apartmentThreaded = 2
		r, _, _ := coInitialize.Call(0, apartmentThreaded)
		if err := hresult(r); err != nil {
			ready <- err
			return
		}
		defer coUninit.Call()
		err := registerClass()
		if err == nil {
			const messageOnly = ^uintptr(2) // HWND_MESSAGE
			t.hwnd, err = createWindow("", 0, messageOnly)
		}
		if err == nil {
			windows.Store(t.hwnd, messageTarget(t))
		}
		ready <- err
		if err == nil {
			loop()
			windows.Delete(t.hwnd)
		}
	}()
	if err := <-ready; err != nil {
		return nil, err
	}
	return t, nil
}

// post runs f on the window's thread.
func (t *uiThread) post(f func()) {
	t.mu.Lock()
	t.queue = append(t.queue, f)
	t.mu.Unlock()
	postMessage.Call(t.hwnd, wmRun, 0, 0)
}

func (t *uiThread) message(msg uint32, _, _ uintptr) (handled bool) {
	if msg == wmHotkey && t.pressed != nil {
		go t.pressed() // it posts back to this thread
		return true
	}
	if msg != wmRun {
		return false
	}
	for {
		t.mu.Lock()
		if len(t.queue) == 0 {
			t.mu.Unlock()
			return true
		}
		next := t.queue[0]
		t.queue = t.queue[1:]
		t.mu.Unlock()
		next()
	}
}

func loop() {
	var m winMsg
	for {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 { // WM_QUIT or an error
			return
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// messageTarget handles the messages of one window.
type messageTarget interface {
	message(msg uint32, wParam, lParam uintptr) (handled bool)
}

// windows maps handles to targets; each is used by its own window's thread.
var windows sync.Map

var windowProc = syscall.NewCallback(func(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if target, ok := windows.Load(hwnd); ok && target.(messageTarget).message(msg, wParam, lParam) {
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
})
