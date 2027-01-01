package window

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

// The Win32 declarations behind the window.

const (
	wmMove, wmSize, wmSetFocus        = 0x0003, 0x0005, 0x0007
	wmActivate                        = 0x0006
	wmClose, wmDisplayChange, wmTimer = 0x0010, 0x007E, 0x0113
	wmDpiChanged, wmRun               = 0x02E0, 0x8001 // WM_APP+1
	sizeMinimized                     = 1

	wsOverlappedWindow, wsClipChildren = 0x00CF0000, 0x02000000
	wsVisible                          = 0x10000000
	gwlStyle                           = ^uintptr(15) // -16

	swHide, swNormal, swShowMinimized = 0, 1, 2
	swMaximize, swShow, swRestore     = 3, 5, 9
	swMinimize, swShowMinNoActive     = 6, 7

	swpNoSize, swpNoMove, swpNoZOrder = 0x1, 0x2, 0x4
	swpNoActivate, swpFrameChanged    = 0x10, 0x20
	swpNoOwnerZOrder                  = 0x200

	monitorNearest = 2

	windowClass = "ServerusAppWindow"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	registerClassEx     = user32.NewProc("RegisterClassExW")
	createWindowEx      = user32.NewProc("CreateWindowExW")
	destroyWindow       = user32.NewProc("DestroyWindow")
	defWindowProc       = user32.NewProc("DefWindowProcW")
	getMessage          = user32.NewProc("GetMessageW")
	peekMessage         = user32.NewProc("PeekMessageW")
	translateMessage    = user32.NewProc("TranslateMessage")
	dispatchMessage     = user32.NewProc("DispatchMessageW")
	postMessage         = user32.NewProc("PostMessageW")
	postQuitMessage     = user32.NewProc("PostQuitMessage")
	msgWait             = user32.NewProc("MsgWaitForMultipleObjects")
	setTimer            = user32.NewProc("SetTimer")
	killTimer           = user32.NewProc("KillTimer")
	showWindow          = user32.NewProc("ShowWindow")
	isIconic            = user32.NewProc("IsIconic")
	isWindowVisible     = user32.NewProc("IsWindowVisible")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
	getForegroundWindow = user32.NewProc("GetForegroundWindow")
	getWindowProcessID  = user32.NewProc("GetWindowThreadProcessId")
	showWindowAsync     = user32.NewProc("ShowWindowAsync")
	getClientRect       = user32.NewProc("GetClientRect")
	setWindowPos        = user32.NewProc("SetWindowPos")
	getWindowLong       = user32.NewProc("GetWindowLongPtrW")
	setWindowLong       = user32.NewProc("SetWindowLongPtrW")
	getWindowPlacement  = user32.NewProc("GetWindowPlacement")
	setWindowPlacement  = user32.NewProc("SetWindowPlacement")
	monitorFromWindow   = user32.NewProc("MonitorFromWindow")
	monitorFromRect     = user32.NewProc("MonitorFromRect")
	getMonitorInfo      = user32.NewProc("GetMonitorInfoW")
	getDpiForWindow     = user32.NewProc("GetDpiForWindow")
	setThreadDPI        = user32.NewProc("SetThreadDpiAwarenessContext")
	getSystemMetrics    = user32.NewProc("GetSystemMetrics")
	loadImage           = user32.NewProc("LoadImageW")
	loadCursor          = user32.NewProc("LoadCursorW")
	createSolidBrush    = syscall.NewLazyDLL("gdi32.dll").NewProc("CreateSolidBrush")
	getModuleHandle     = kernel32.NewProc("GetModuleHandleW")
	openProcess         = kernel32.NewProc("OpenProcess")
	closeHandle         = kernel32.NewProc("CloseHandle")
	moveMemory          = kernel32.NewProc("RtlMoveMemory")
)

type wndClassEx struct {
	size, style                        uint32
	wndProc                            uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menuName, className                *uint16
	iconSm                             uintptr
}

type winMsg struct {
	hwnd           uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	x, y           int32
}

type windowPlacement struct {
	length, flags, show  uint32
	minimized, maximized [2]int32
	normal               rect
}

type monitorInfo struct {
	size         uint32
	screen, work rect
	flags        uint32
}

// registerClass gives the windows the exe's icon, resource 1, and the canvas
// color of the default theme.
func registerClass() error {
	name, err := syscall.UTF16PtrFromString(windowClass)
	if err != nil {
		return err
	}
	instance, _, _ := getModuleHandle.Call(0)
	icon := func(widthMetric, heightMetric uintptr) uintptr {
		const imageIcon, shared = 1, 0x8000
		cx, _, _ := getSystemMetrics.Call(widthMetric)
		cy, _, _ := getSystemMetrics.Call(heightMetric)
		h, _, _ := loadImage.Call(instance, 1, imageIcon, cx, cy, shared)
		return h
	}
	const arrow, canvas = 32512, 0x00100d0b // IDC_ARROW; #0b0d10 as 0x00BBGGRR
	cursor, _, _ := loadCursor.Call(0, arrow)
	brush, _, _ := createSolidBrush.Call(canvas)
	wc := wndClassEx{wndProc: windowProc, instance: instance, className: name,
		icon: icon(11, 12), iconSm: icon(49, 50), cursor: cursor, background: brush}
	wc.size = uint32(unsafe.Sizeof(wc))
	atom, _, err := registerClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 && !errors.Is(err, syscall.Errno(1410)) { // already registered
		return fmt.Errorf("register window class: %w", err)
	}
	return nil
}

func createWindow(title string, style, parent uintptr) (uintptr, error) {
	class, err := syscall.UTF16PtrFromString(windowClass)
	if err != nil {
		return 0, err
	}
	text, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return 0, err
	}
	const useDefault = 0x80000000
	instance, _, _ := getModuleHandle.Call(0)
	hwnd, _, err := createWindowEx.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(text)),
		style, useDefault, useDefault, useDefault, useDefault, parent, 0, instance, 0)
	if hwnd == 0 {
		return 0, fmt.Errorf("create window: %w", err)
	}
	return hwnd, nil
}
