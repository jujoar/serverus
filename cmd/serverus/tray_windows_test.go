package main

import (
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// The sizes Windows expects on amd64 and arm64.
func TestTrayStructSizes(t *testing.T) {
	if n := unsafe.Sizeof(wndClassEx{}); n != 80 {
		t.Errorf("WNDCLASSEXW = %d", n)
	}
	if n := unsafe.Sizeof(winMsg{}); n != 48 {
		t.Errorf("MSG = %d", n)
	}
	if n := unsafe.Sizeof(notifyIconData{}); n != 976 {
		t.Errorf("NOTIFYICONDATAW = %d", n)
	}
}

// Briefly shows a real tray icon.
func TestTrayClosesAndEndsWithTheSession(t *testing.T) {
	sendMessage := user32.NewProc("SendMessageW")
	quit := make(chan struct{}, 2)
	stop := startTray("http://localhost:1", "", func(string) {}, func() { quit <- struct{}{} })
	hwnd := activeTray.hwnd

	if r, _, _ := sendMessage.Call(hwnd, wmQueryEndSession, 0, 0); r != 1 {
		t.Errorf("WM_QUERYENDSESSION = %d, want 1", r)
	}
	sendMessage.Call(hwnd, wmClose, 0, 0)
	select {
	case <-quit:
	case <-time.After(5 * time.Second):
		t.Fatal("WM_CLOSE did not ask to quit")
	}

	// The end of the session must wait until the app has shut down.
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		sendMessage.Call(hwnd, wmEndSession, 1, 0)
	}()
	<-quit
	select {
	case <-ended:
		t.Fatal("WM_ENDSESSION returned before shutdown")
	case <-time.After(100 * time.Millisecond):
	}
	stop()
	<-ended
	isWindow := syscall.NewLazyDLL("user32.dll").NewProc("IsWindow")
	if r, _, _ := isWindow.Call(hwnd); r != 0 {
		t.Error("the window is still there")
	}
}
