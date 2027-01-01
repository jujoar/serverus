package main

import (
	"log/slog"
	"strconv"
	"syscall"
	"unsafe"
)

var (
	createEvent     = syscall.NewLazyDLL("kernel32.dll").NewProc("CreateEventW")
	openEvent       = syscall.NewLazyDLL("kernel32.dll").NewProc("OpenEventW")
	setEvent        = syscall.NewLazyDLL("kernel32.dll").NewProc("SetEvent")
	waitForMultiple = syscall.NewLazyDLL("kernel32.dll").NewProc("WaitForMultipleObjects")
	allowForeground = syscall.NewLazyDLL("user32.dll").NewProc("AllowSetForegroundWindow")
)

// openEventName is an event of this logon session: a window of another one
// could not be seen anyway.
func openEventName(port int, mode string) (*uint16, error) {
	if mode != "" {
		mode = "-" + mode
	}
	return syscall.UTF16PtrFromString(`Local\Serverus-open` + mode + "-" + strconv.Itoa(port))
}

// signalRunning asks the instance serving port to show itself. It is false if
// that one cannot be reached, as when it is older or another user's.
func signalRunning(port int, mode string) bool {
	name, err := openEventName(port, mode)
	if err != nil {
		return false
	}
	const modifyState = 0x0002
	event, _, _ := openEvent.Call(modifyState, 0, uintptr(unsafe.Pointer(name)))
	if event == 0 {
		return false
	}
	defer syscall.CloseHandle(syscall.Handle(event))
	// This process may take the foreground, being the one just started; the
	// running one may only if allowed.
	allowForeground.Call(^uintptr(0)) // ASFW_ANY
	ok, _, _ := setEvent.Call(event)
	return ok != 0
}

// listenForOpen calls open with the mode each second launch asks for, until the
// returned function is called.
func listenForOpen(port int, open func(mode string)) (stop func()) {
	var events []syscall.Handle
	closeAll := func() {
		for _, h := range events {
			_ = syscall.CloseHandle(h)
		}
	}
	// The events reset themselves; the last one stops the loop.
	create := func(name *uint16) bool {
		h, _, err := createEvent.Call(0, 0, 0, uintptr(unsafe.Pointer(name)))
		if h == 0 {
			slog.Warn("a second launch cannot reach this window", "err", err)
			return false
		}
		events = append(events, syscall.Handle(h))
		return true
	}
	for _, mode := range handOverModes {
		name, err := openEventName(port, mode)
		if err != nil || !create(name) {
			closeAll()
			return func() {}
		}
	}
	if !create(nil) {
		closeAll()
		return func() {}
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			const forever = 0xFFFFFFFF
			r, _, _ := waitForMultiple.Call(uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), 0, forever)
			if int(r) >= len(handOverModes) { // the stop event, or a failure
				return
			}
			open(handOverModes[r])
		}
	}()
	return func() {
		setEvent.Call(uintptr(events[len(events)-1]))
		<-done
		closeAll()
	}
}

// allowNextForeground lets the process started next bring its window to the
// front, which Windows allows only while this one may take it.
func allowNextForeground() { allowForeground.Call(^uintptr(0)) } // ASFW_ANY
