package window

// None of these shows a window or takes a shortcut from this computer.

import (
	"errors"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestHotkeyRegistration(t *testing.T) {
	register, unregister := registerHotKey, unregisterHotKey
	t.Cleanup(func() { registerHotKey, unregisterHotKey = register, unregister })
	var calls []string // made on the window's thread, read after SetHotkey returns
	var window uintptr
	var refuse error
	registerHotKey = func(hwnd uintptr, _ int, mods, key uint32) error {
		window = hwnd
		calls = append(calls, "take "+string(rune(key)))
		if mods&modNoRepeat == 0 {
			t.Error("repeats while held")
		}
		return refuse
	}
	unregisterHotKey = func(uintptr, int) { calls = append(calls, "release") }

	h := New(Options{DataDir: t.TempDir()})
	if err := h.SetHotkey("", nil); err != nil || h.thread != nil {
		t.Errorf("releasing nothing: %v, thread %v", err, h.thread)
	}
	if err := h.SetHotkey("F5", nil); err == nil {
		t.Error("took a single key")
	}
	pressed := make(chan struct{}, 1)
	press := func() { pressed <- struct{}{} }
	if err := h.SetHotkey("Ctrl+Alt+S", press); err != nil {
		t.Fatal(err)
	}
	postMessage.Call(window, wmHotkey, hotkeyID, 0)
	select {
	case <-pressed:
	case <-time.After(5 * time.Second):
		t.Error("a press did nothing")
	}
	if h.Retreat() {
		t.Error("hid a window there is not")
	}
	refuse = syscall.Errno(1409)
	if err := h.SetHotkey("Ctrl+Alt+G", press); !errors.Is(err, ErrHotkeyTaken) {
		t.Errorf("conflict: %v", err)
	}
	refuse = nil
	if err := h.SetHotkey("Ctrl+Alt+G", press); err != nil {
		t.Fatal(err)
	}
	h.Close()
	h.Close()
	want := []string{"take S", "release", "take G", "take G", "release"}
	if !slices.Equal(calls, want) {
		t.Errorf("calls %q, want %q", calls, want)
	}
	if err := h.SetHotkey("Ctrl+Alt+S", press); err == nil {
		t.Error("took a shortcut after closing")
	}
	if err := h.SetHotkey("", nil); err != nil {
		t.Errorf("releasing after closing: %v", err)
	}
}
