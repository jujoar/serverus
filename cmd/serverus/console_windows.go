package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"syscall"
	"unsafe"
)

// Serverus is built as a GUI program, so it has a console only when it asks.
var (
	attachConsole = syscall.NewLazyDLL("kernel32.dll").NewProc("AttachConsole")
	allocConsole  = syscall.NewLazyDLL("kernel32.dll").NewProc("AllocConsole")
	messageBox    = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
)

// redirected reports whether f goes to a pipe or a file, which works without a console.
func redirected(f *os.File) bool {
	t, err := syscall.GetFileType(syscall.Handle(f.Fd()))
	return err == nil && (t == syscall.FILE_TYPE_DISK || t == syscall.FILE_TYPE_PIPE)
}

// useParentConsole points f at the terminal Serverus was started from, if any.
func useParentConsole(f **os.File) {
	if redirected(*f) {
		return
	}
	if ok, _, _ := attachConsole.Call(^uintptr(0)); ok == 0 {
		return
	}
	if out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
		*f = out
	}
}

// recoveryConsole is where -reset-password talks to the user. A terminal does
// not wait for a GUI program and would compete for the typing, so an interactive
// run gets its own window, which done holds open.
func recoveryConsole() (in io.Reader, out io.Writer, done func()) {
	if redirected(os.Stdin) {
		useParentConsole(&os.Stdout)
		return os.Stdin, os.Stdout, func() {}
	}
	if ok, _, _ := allocConsole.Call(); ok == 0 {
		return os.Stdin, os.Stdout, func() {} // it already has a console
	}
	conin, inErr := os.OpenFile("CONIN$", os.O_RDWR, 0)
	conout, outErr := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if inErr != nil || outErr != nil {
		return os.Stdin, os.Stdout, func() {}
	}
	return conin, conout, func() {
		fmt.Fprint(conout, "Press Enter to close this window.")
		bufio.NewScanner(conin).Scan()
	}
}

// showError reports a failure that no terminal would show.
func showError(msg string) {
	text, textErr := syscall.UTF16PtrFromString(msg)
	title, titleErr := syscall.UTF16PtrFromString("Serverus")
	if textErr != nil || titleErr != nil {
		return
	}
	const iconError = 0x10
	messageBox.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), iconError)
}
