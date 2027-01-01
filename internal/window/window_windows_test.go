package window

// None of these shows a window.

import (
	"errors"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

func TestWithoutTheRuntime(t *testing.T) {
	t.Setenv(folderVariable, t.TempDir()) // a folder with no runtime in it
	if Available() {
		t.Fatal("available")
	}
	h := New(Options{DataDir: t.TempDir()})
	err := h.Open("http://localhost:1", true, func(error) { t.Error("called later too") })
	if !errors.Is(err, ErrNoRuntime) {
		t.Errorf("Open: %v", err)
	}
	if open, full := h.Showing(); open || full {
		t.Error("showing")
	}
	h.Close()
	t.Setenv(folderVariable, "relative")
	if Available() {
		t.Error("a runtime from the current folder")
	}
}

func TestHandlerReferences(t *testing.T) {
	h := newHandler(iidMessage, func(uintptr, *comObject) {})
	obj := (*comObject)(unsafe.Pointer(h))
	live := func() bool {
		handlers.Lock()
		defer handlers.Unlock()
		_, ok := handlers.live[h]
		return ok
	}
	for _, iid := range []syscall.GUID{iidUnknown, iidMessage} {
		got := obj.query(&iid)
		if got != obj {
			t.Fatalf("query %v: %p", iid, got)
		}
		got.release()
	}
	other := iidNavigation
	if obj.query(&other) != nil {
		t.Error("answered for another interface")
	}
	if !live() {
		t.Fatal("collectable while referenced")
	}
	h.release()
	if live() {
		t.Error("kept after the last release")
	}
}

func TestEnvironmentOptions(t *testing.T) {
	t.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", "--extra")
	o, err := newEnvOptions("1.2.3.4")
	if err != nil {
		t.Fatal(err)
	}
	obj := (*comObject)(unsafe.Pointer(o))
	const getArguments, getVersion = 3, 7
	if got := obj.text(getArguments); !strings.Contains(got, autoplay) || !strings.HasSuffix(got, "--extra") {
		t.Errorf("arguments %q", got)
	}
	if got := obj.text(getVersion); got != "1.2.3.4" {
		t.Errorf("version %q", got)
	}
}
