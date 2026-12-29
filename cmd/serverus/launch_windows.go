package main

import (
	"errors"
	"log/slog"
	"os/exec"
	"syscall"
	"unsafe"
)

var createMutex = syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW")

// claimInstance takes a named mutex, which Windows frees when the process ends,
// however it ends. running is true if someone else already holds the name.
func claimInstance(name string) (release func(), running bool, err error) {
	// Global covers other logon sessions, which share the same TCP ports.
	p, err := syscall.UTF16PtrFromString(`Global\` + name)
	if err != nil {
		return nil, false, err
	}
	handle, _, callErr := createMutex.Call(0, 0, uintptr(unsafe.Pointer(p)))
	if handle == 0 {
		// Another user's instance owns a mutex that this one may not open.
		if errors.Is(callErr, syscall.ERROR_ACCESS_DENIED) {
			return nil, true, nil
		}
		return nil, false, callErr
	}
	release = func() { _ = syscall.CloseHandle(syscall.Handle(handle)) }
	if errors.Is(callErr, syscall.ERROR_ALREADY_EXISTS) {
		release()
		return nil, true, nil
	}
	return release, false, nil
}

// openBrowser shows url in the default browser.
func openBrowser(url string) {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	if err := cmd.Start(); err != nil {
		slog.Warn("could not open the browser", "url", url, "err", err)
		return
	}
	go func() { _ = cmd.Wait() }()
}
