package window

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalURL(t *testing.T) {
	for in, want := range map[string]string{
		"http://localhost:8080":    "http://127.0.0.1:8080",
		"http://localhost":         "http://127.0.0.1",
		"http://192.168.1.5:8080":  "http://192.168.1.5:8080",
		"http://[::1]:8080":        "http://[::1]:8080",
		"http://localhost.example": "http://localhost.example",
	} {
		if got := LocalURL(in); got != want {
			t.Errorf("LocalURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRoute(t *testing.T) {
	const app = "http://127.0.0.1:8080"
	for target, want := range map[string]navigation{
		app + "/":                         navStay,
		app + "/setup?x=1":                navStay,
		"about:blank":                     navStay,
		"blob:http://127.0.0.1:8080/uuid": navStay,
		"https://github.com/jujoar":       navExternal,
		"http://127.0.0.1:9090/":          navExternal,
		"http://127.0.0.1.evil.test:8080": navExternal,
		"file:///C:/Users/x/song.zip":     navBlock,
		"ms-settings:display":             navBlock,
		"javascript:alert(1)":             navBlock,
	} {
		if got := route(app, target); got != want {
			t.Errorf("route(%q) = %v, want %v", target, got, want)
		}
	}
}

func TestPlacement(t *testing.T) {
	work := rect{0, 0, 1920, 1040}
	// A 4K docked window comes back inside a handheld's screen.
	if got := fit(rect{2400, 300, 4800, 1900}, work); got != work {
		t.Errorf("too large: %+v", got)
	}
	if got := fit(rect{1800, -50, 2600, 550}, work); got != (rect{1120, 0, 1920, 600}) {
		t.Errorf("off screen: %+v", got)
	}
	// The default size follows the display scaling, up to most of the screen.
	if got := centered(work, 96); got != (rect{360, 110, 1560, 930}) {
		t.Errorf("at 100%%: %+v", got)
	}
	for _, dpi := range []int32{144, 192, 0} {
		got := centered(rect{0, 0, 1280, 680}, dpi)
		if got.Left < 0 || got.Top < 0 || got.Right > 1280 || got.Bottom > 680 {
			t.Errorf("at %d dpi: %+v", dpi, got)
		}
	}

	dir := filepath.Join(t.TempDir(), "webview2")
	if _, ok := loadPlacement(dir); ok {
		t.Error("loaded a placement never saved")
	}
	saved := placement{Rect: rect{10, 20, 900, 700}, Maximized: true}
	if err := savePlacement(dir, saved); err != nil {
		t.Fatal(err)
	}
	if got, ok := loadPlacement(dir); !ok || got != saved {
		t.Errorf("loaded %+v, %v", got, ok)
	}
	for _, bad := range []string{`{`, `{"rect":{"Left":0,"Top":0,"Right":5,"Bottom":5}}`} {
		if err := os.WriteFile(filepath.Join(dir, placementFile), []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, ok := loadPlacement(dir); ok {
			t.Errorf("accepted %s", bad)
		}
	}
}
