package window

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// placementFile is kept in the user data folder, so that removing it forgets
// the window too.
const placementFile = "window.json"

// The first window, in pixels at 100% display scaling.
const defaultWidth, defaultHeight = 1200, 820

// rect mirrors the Win32 RECT.
type rect struct{ Left, Top, Right, Bottom int32 }

// placement is where the window was, when not fullscreen or maximized.
type placement struct {
	Rect      rect `json:"rect"`
	Maximized bool `json:"maximized"`
}

// loadPlacement returns the saved placement; ok is false if there is no usable one.
func loadPlacement(dir string) (p placement, ok bool) {
	data, err := os.ReadFile(filepath.Join(dir, placementFile))
	if err != nil || json.Unmarshal(data, &p) != nil {
		return placement{}, false
	}
	const smallest = 200
	return p, p.Rect.Right-p.Rect.Left >= smallest && p.Rect.Bottom-p.Rect.Top >= smallest
}

func savePlacement(dir string, p placement) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, placementFile), data, 0o644)
}

// fit moves and, if need be, shrinks r into the work area, since the screen may
// be smaller than when r was saved, as on a handheld taken off its dock.
func fit(r, work rect) rect {
	w := min(r.Right-r.Left, work.Right-work.Left)
	h := min(r.Bottom-r.Top, work.Bottom-work.Top)
	left := max(work.Left, min(r.Left, work.Right-w))
	top := max(work.Top, min(r.Top, work.Bottom-h))
	return rect{left, top, left + w, top + h}
}

// centered is the first window: the default size at this display scaling, in
// the middle of the work area, and no larger than most of it.
func centered(work rect, dpi int32) rect {
	if dpi <= 0 {
		dpi = 96
	}
	w := min(defaultWidth*dpi/96, (work.Right-work.Left)*92/100)
	h := min(defaultHeight*dpi/96, (work.Bottom-work.Top)*92/100)
	left := work.Left + (work.Right-work.Left-w)/2
	top := work.Top + (work.Bottom-work.Top-h)/2
	return rect{left, top, left + w, top + h}
}
