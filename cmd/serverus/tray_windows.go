package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

type tray struct {
	url, logPath   string
	browse         func(string) // shows url the way this launch does
	quit           func()
	hwnd, icon     uintptr
	taskbarCreated uintptr
	lastOpen       time.Time
	released       chan struct{} // closed once the app has shut down
}

var (
	activeTray *tray // one per process, read only by the window's thread
	trayProc   = syscall.NewCallback(trayWindowProc)
)

// startTray shows the notification area icon. quit must make the app shut down,
// after which the returned function removes the icon.
func startTray(url, logPath string, browse func(string), quit func()) (stop func()) {
	t := &tray{url: url, logPath: logPath, browse: browse, quit: quit, released: make(chan struct{})}
	ready, done := make(chan error, 1), make(chan struct{})
	go func() {
		defer close(done)
		// Messages arrive on the thread that made the window. The thread is
		// never unlocked, so it ends with this goroutine.
		runtime.LockOSThread()
		err := t.create()
		ready <- err
		if err == nil {
			t.loop()
		}
	}()
	if err := <-ready; err != nil {
		slog.Warn("system tray unavailable", "err", err)
		return func() {}
	}
	return func() {
		close(t.released)
		postMessage.Call(t.hwnd, wmTrayStop, 0, 0)
		<-done
	}
}

// create makes the hidden top-level window that owns the icon. A message-only
// window would miss the end of the Windows session.
func (t *tray) create() error {
	setDPIAwareness.Call(^uintptr(3)) // per monitor v2, so the menu is not blurry
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	class, classErr := syscall.UTF16PtrFromString(trayClass)
	title, titleErr := syscall.UTF16PtrFromString(exe)
	created, createdErr := syscall.UTF16PtrFromString("TaskbarCreated")
	if err := errors.Join(classErr, titleErr, createdErr); err != nil {
		return err
	}
	instance, _, _ := getModuleHandle.Call(0)
	wc := wndClassEx{wndProc: trayProc, instance: instance, className: class}
	wc.size = uint32(unsafe.Sizeof(wc))
	atom, _, err := registerClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 && !errors.Is(err, syscall.Errno(1410)) { // already registered
		return fmt.Errorf("register window class: %w", err)
	}
	t.taskbarCreated, _, _ = registerMessage.Call(uintptr(unsafe.Pointer(created)))
	t.icon = appIcon(instance)

	activeTray = t
	hwnd, _, err := createWindowEx.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)),
		0, 0, 0, 0, 0, 0, 0, instance, 0)
	if hwnd == 0 {
		return fmt.Errorf("create window: %w", err)
	}
	t.hwnd = hwnd
	t.addIcon()
	return nil
}

// appIcon loads the exe's own icon, resource 1, at the tray's size.
func appIcon(instance uintptr) uintptr {
	const smCXSmIcon, smCYSmIcon, imageIcon, shared = 49, 50, 1, 0x8000
	cx, _, _ := getSystemMetrics.Call(smCXSmIcon)
	cy, _, _ := getSystemMetrics.Call(smCYSmIcon)
	icon, _, _ := loadImage.Call(instance, 1, imageIcon, cx, cy, shared)
	if icon == 0 { // a build without the resource object
		icon, _, _ = loadIcon.Call(0, 32512) // IDI_APPLICATION
	}
	return icon
}

func (t *tray) iconData() notifyIconData {
	d := notifyIconData{hwnd: t.hwnd, id: 1, flags: nifMessage | nifIcon | nifTip,
		callback: wmTrayIcon, icon: t.icon}
	d.size = uint32(unsafe.Sizeof(d))
	tip, _ := syscall.UTF16FromString("Serverus — " + t.url)
	copy(d.tip[:len(d.tip)-1], tip)
	return d
}

// addIcon retries on a timer: the taskbar may not be ready just after sign-in.
func (t *tray) addIcon() {
	d := t.iconData()
	ok, _, _ := shellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&d)))
	if ok == 0 { // it may be there already
		ok, _, _ = shellNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(&d)))
	}
	if ok == 0 {
		setTimer.Call(t.hwnd, retryTimer, retryMillis, 0)
		return
	}
	killTimer.Call(t.hwnd, retryTimer)
}

func (t *tray) removeIcon() {
	killTimer.Call(t.hwnd, retryTimer)
	d := t.iconData()
	shellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&d)))
}

func (t *tray) loop() {
	var m winMsg
	for {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 { // WM_QUIT or an error
			return
		}
		dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func trayWindowProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	t := activeTray
	switch msg {
	case wmTrayIcon:
		switch lParam {
		case wmLButtonUp:
			t.open()
		case wmRButtonUp:
			t.showMenu(hwnd)
		}
	case wmClose:
		t.quit()
	case wmQueryEndSession:
		return 1
	case wmEndSession:
		if wParam != 0 {
			// Windows may end the process once this returns, so wait here.
			t.removeIcon()
			t.quit()
			select {
			case <-t.released:
			case <-time.After(endSessionWait):
			}
		}
	case wmTimer:
		t.addIcon()
	case wmTrayStop:
		t.removeIcon()
		destroyWindow.Call(hwnd)
	case wmDestroy:
		postQuitMessage.Call(0)
	case t.taskbarCreated: // Explorer restarted and forgot the icon
		t.addIcon()
	default:
		r, _, _ := defWindowProc.Call(hwnd, msg, wParam, lParam)
		return r
	}
	return 0
}
