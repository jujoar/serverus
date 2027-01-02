package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"serverus/internal/config"
	"serverus/internal/db"
	"serverus/internal/osk"
)

// fakeKeyboard stands for Windows, so that no test opens a real keyboard.
type fakeKeyboard struct {
	visible bool
	toggles int
}

func (f *fakeKeyboard) Begin() (func(), error) { return func() {}, nil }
func (f *fakeKeyboard) Visible() bool          { return f.visible }
func (f *fakeKeyboard) Toggle() error          { f.toggles++; return nil }
func (f *fakeKeyboard) Start() error           { return nil }

func keyboardServer(t *testing.T, visible bool) (func(remote, host, contentType string) int, *fakeKeyboard, *osk.Keyboard) {
	t.Helper()
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	system := &fakeKeyboard{visible: visible}
	logger := slog.New(slog.DiscardHandler)
	keyboard := osk.New(system, logger)
	h := New(config.Default(), store, WithKeyboard(keyboard), WithLogger(logger))
	post := func(remote, host, contentType string) int {
		r := httptest.NewRequest(http.MethodPost, "/api/ui/touch-keyboard", strings.NewReader("{}"))
		r.RemoteAddr, r.Host = remote, host
		r.Header.Set("Content-Type", contentType)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		_, _ = io.Copy(io.Discard, w.Result().Body)
		keyboard.Wait()
		return w.Code
	}
	return post, system, keyboard
}

func TestTouchKeyboardOnlyFromThisComputer(t *testing.T) {
	post, system, _ := keyboardServer(t, false)
	const js = "application/json"
	for _, c := range []struct {
		remote, host, contentType string
		want                      int
	}{
		{"192.168.1.20:50000", "192.168.1.10:8080", js, http.StatusForbidden},
		{"192.168.1.20:50000", "127.0.0.1:8080", js, http.StatusForbidden}, // a forged Host
		{"100.64.0.7:50000", "localhost:8080", js, http.StatusForbidden},   // a VPN peer
		{"[fe80::1]:50000", "localhost:8080", js, http.StatusForbidden},
		{"", "localhost:8080", js, http.StatusForbidden},
		{"127.0.0.1:50000", "serverus.example.com", js, http.StatusForbidden}, // a tunnel
		{"127.0.0.1:50000", "127.0.0.1:8080", "text/plain", http.StatusUnsupportedMediaType},
	} {
		if got := post(c.remote, c.host, c.contentType); got != c.want {
			t.Errorf("%q as %q, %q: %d, want %d", c.remote, c.host, c.contentType, got, c.want)
		}
	}
	if system.toggles != 0 {
		t.Fatalf("refused requests toggled %d times", system.toggles)
	}
}

func TestTouchKeyboardShownAndDebounced(t *testing.T) {
	post, system, _ := keyboardServer(t, false)
	for range 3 {
		if got := post("127.0.0.1:50000", "127.0.0.1:8080", "application/json"); got != http.StatusNoContent {
			t.Fatalf("loopback: %d", got)
		}
	}
	if system.toggles != 1 {
		t.Errorf("three quick calls toggled %d times", system.toggles)
	}
}

func TestTouchKeyboardNames(t *testing.T) {
	for _, host := range []string{"localhost", "localhost:8080", "[::1]:8080", "127.0.0.1"} {
		post, system, _ := keyboardServer(t, false)
		if got := post("[::1]:50000", host, "application/json"); got != http.StatusNoContent || system.toggles != 1 {
			t.Errorf("%s: %d, %d toggles", host, got, system.toggles)
		}
	}
}

// Toggle would close a keyboard that is already up.
func TestTouchKeyboardAlreadyVisible(t *testing.T) {
	post, system, _ := keyboardServer(t, true)
	if got := post("127.0.0.1:50000", "localhost:8080", "application/json"); got != http.StatusNoContent {
		t.Fatalf("%d", got)
	}
	if system.toggles != 0 {
		t.Errorf("toggled %d times", system.toggles)
	}
}

func TestTouchKeyboardWithoutOne(t *testing.T) {
	store, err := db.Memory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	h := New(config.Default(), store, WithLogger(slog.New(slog.DiscardHandler)))
	r := httptest.NewRequest(http.MethodPost, "/api/ui/touch-keyboard", strings.NewReader("{}"))
	r.RemoteAddr, r.Host = "127.0.0.1:50000", "localhost:8080"
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	wantStatus(t, w, http.StatusNoContent)
}
