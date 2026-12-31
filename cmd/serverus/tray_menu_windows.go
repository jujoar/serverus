package main

import (
	"log/slog"
	"os/exec"
	"syscall"
	"time"
	"unsafe"
)

var (
	createPopupMenu     = user32.NewProc("CreatePopupMenu")
	appendMenu          = user32.NewProc("AppendMenuW")
	setMenuDefaultItem  = user32.NewProc("SetMenuDefaultItem")
	trackPopupMenu      = user32.NewProc("TrackPopupMenu")
	destroyMenu         = user32.NewProc("DestroyMenu")
	getCursorPos        = user32.NewProc("GetCursorPos")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
	getDoubleClickTime  = user32.NewProc("GetDoubleClickTime")
	shellExecute        = shell32.NewProc("ShellExecuteW")
)

const (
	cmdOpen, cmdLog, cmdQuit = 1, 2, 3

	mfString, mfGrayed, mfSeparator = 0x0, 0x1, 0x800
)

// open shows the web app once for a click or a double click.
func (t *tray) open() {
	ms, _, _ := getDoubleClickTime.Call()
	if time.Since(t.lastOpen) > time.Duration(ms)*time.Millisecond {
		openBrowser(t.url)
	}
	t.lastOpen = time.Now()
}

func (t *tray) showMenu(hwnd uintptr) {
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)
	add := func(flags, id uintptr, label string) {
		text, err := syscall.UTF16PtrFromString(label)
		if err == nil {
			appendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(text)))
		}
	}
	logFlags := uintptr(mfString)
	if t.logPath == "" { // the config turns the log file off
		logFlags = mfGrayed
	}
	add(mfString, cmdOpen, "Open Serverus")
	add(logFlags, cmdLog, "Open Log File")
	add(mfSeparator, 0, "")
	add(mfString, cmdQuit, "Quit Serverus")
	setMenuDefaultItem.Call(menu, cmdOpen, 0)

	var at struct{ x, y int32 }
	getCursorPos.Call(uintptr(unsafe.Pointer(&at)))
	// Without the foreground, the menu would not close on a click elsewhere.
	setForegroundWindow.Call(hwnd)
	const rightButton, noNotify, returnCmd = 0x2, 0x80, 0x100
	choice, _, _ := trackPopupMenu.Call(menu, rightButton|noNotify|returnCmd,
		uintptr(at.x), uintptr(at.y), 0, hwnd, 0)
	postMessage.Call(hwnd, 0, 0, 0)

	switch choice {
	case cmdOpen:
		openBrowser(t.url)
	case cmdLog:
		openFile(t.logPath)
	case cmdQuit:
		t.quit()
	}
}

// openFile uses the program associated with path, or Notepad if there is none.
func openFile(path string) {
	verb, verbErr := syscall.UTF16PtrFromString("open")
	file, fileErr := syscall.UTF16PtrFromString(path)
	if verbErr != nil || fileErr != nil {
		return
	}
	const showNormal = 1
	r, _, _ := shellExecute.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)), 0, 0, showNormal)
	if r > 32 {
		return
	}
	cmd := exec.Command("notepad.exe", path)
	if err := cmd.Start(); err != nil {
		slog.Warn("could not open the log file", "path", path, "err", err)
		return
	}
	go func() { _ = cmd.Wait() }()
}
