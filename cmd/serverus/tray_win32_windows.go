package main

import (
	"syscall"
	"time"
)

// The Win32 declarations behind the tray icon.

const (
	trayClass = "ServerusTrayWindow" // scripts/installer.iss closes it by window name

	wmDestroy, wmClose, wmTimer     = 0x0002, 0x0010, 0x0113
	wmQueryEndSession, wmEndSession = 0x0011, 0x0016
	wmLButtonUp, wmRButtonUp        = 0x0202, 0x0205
	wmTrayIcon, wmTrayStop          = 0x8001, 0x8002 // WM_APP+1, +2
	nimAdd, nimModify, nimDelete    = 0, 1, 2
	nifMessage, nifIcon, nifTip     = 1, 2, 4
	retryTimer, retryMillis         = 1, 2000
	endSessionWait                  = 8 * time.Second
)

var (
	user32  = syscall.NewLazyDLL("user32.dll")
	shell32 = syscall.NewLazyDLL("shell32.dll")

	getModuleHandle  = syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW")
	setDPIAwareness  = user32.NewProc("SetProcessDpiAwarenessContext")
	registerClassEx  = user32.NewProc("RegisterClassExW")
	registerMessage  = user32.NewProc("RegisterWindowMessageW")
	createWindowEx   = user32.NewProc("CreateWindowExW")
	destroyWindow    = user32.NewProc("DestroyWindow")
	defWindowProc    = user32.NewProc("DefWindowProcW")
	getMessage       = user32.NewProc("GetMessageW")
	dispatchMessage  = user32.NewProc("DispatchMessageW")
	postMessage      = user32.NewProc("PostMessageW")
	postQuitMessage  = user32.NewProc("PostQuitMessage")
	setTimer         = user32.NewProc("SetTimer")
	killTimer        = user32.NewProc("KillTimer")
	getSystemMetrics = user32.NewProc("GetSystemMetrics")
	loadImage        = user32.NewProc("LoadImageW")
	loadIcon         = user32.NewProc("LoadIconW")
	shellNotifyIcon  = shell32.NewProc("Shell_NotifyIconW")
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

type notifyIconData struct {
	size                uint32
	hwnd                uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, stateMask    uint32
	info                [256]uint16
	version             uint32
	infoTitle           [64]uint16
	infoFlags           uint32
	guid                [16]byte
	balloonIcon         uintptr
}
