package osk

import (
	"errors"
	"log/slog"
	"slices"
	"testing"
	"time"
)

// fake records what Keyboard asks of Windows, and never opens a keyboard.
type fake struct {
	calls   []string
	visible []bool  // what Visible answers, in turn; then false
	toggle  []error // what Toggle answers, in turn; then nil
	start   error
	begin   error
}

func (f *fake) Begin() (func(), error) {
	f.calls = append(f.calls, "begin")
	return func() { f.calls = append(f.calls, "end") }, f.begin
}

func (f *fake) Visible() (v bool) {
	f.calls = append(f.calls, "visible")
	if len(f.visible) > 0 {
		v, f.visible = f.visible[0], f.visible[1:]
	}
	return v
}

func (f *fake) Toggle() (err error) {
	f.calls = append(f.calls, "toggle")
	if len(f.toggle) > 0 {
		err, f.toggle = f.toggle[0], f.toggle[1:]
	}
	return err
}

func (f *fake) Start() error {
	f.calls = append(f.calls, "start")
	return f.start
}

func newTest(f *fake) *Keyboard {
	k := New(f, slog.New(slog.DiscardHandler))
	k.sleep = func(time.Duration) {}
	return k
}

func TestShow(t *testing.T) {
	other := errors.New("other")
	for name, c := range map[string]struct {
		system fake
		want   []string
	}{
		"hidden":  {fake{}, []string{"begin", "visible", "toggle", "end"}},
		"visible": {fake{visible: []bool{true}}, []string{"begin", "visible", "end"}},
		"cold start": {fake{toggle: []error{ErrNoHost}},
			[]string{"begin", "visible", "toggle", "start", "visible", "toggle", "end"}},
		"shown by starting": {fake{visible: []bool{false, true}, toggle: []error{ErrNoHost}},
			[]string{"begin", "visible", "toggle", "start", "visible", "end"}},
		"nothing to start": {fake{toggle: []error{ErrNoHost}, start: other},
			[]string{"begin", "visible", "toggle", "start", "end"}},
		"slow to start": {fake{toggle: []error{ErrNoHost, ErrNoHost}},
			[]string{"begin", "visible", "toggle", "start", "visible", "toggle", "visible", "toggle", "end"}},
		"another failure": {fake{toggle: []error{other}}, []string{"begin", "visible", "toggle", "end"}},
		"no COM":          {fake{begin: other}, []string{"begin"}},
	} {
		t.Run(name, func(t *testing.T) {
			k := newTest(&c.system)
			k.Show()
			k.Wait()
			if !slices.Equal(c.system.calls, c.want) {
				t.Errorf("calls %v, want %v", c.system.calls, c.want)
			}
		})
	}
}

// A program that never gets ready is given up on.
func TestShowGivesUp(t *testing.T) {
	f := &fake{toggle: slices.Repeat([]error{ErrNoHost}, 100)}
	k := newTest(f)
	var waited time.Duration
	k.sleep = func(d time.Duration) { waited += d }
	k.Show()
	k.Wait()
	if waited != hostTries*hostPoll || len(f.toggle) != 100-1-hostTries || f.calls[len(f.calls)-1] != "end" {
		t.Errorf("waited %v, %d answers left, calls %v", waited, len(f.toggle), f.calls)
	}
}

func TestShowDebounced(t *testing.T) {
	f := &fake{}
	k := newTest(f)
	k.Show()
	k.Wait()
	k.Show()
	k.Wait()
	want := []string{"begin", "visible", "toggle", "end"}
	if !slices.Equal(f.calls, want) {
		t.Fatalf("calls %v, want %v", f.calls, want)
	}
	k.last = time.Now().Add(-debounce)
	k.Show()
	k.Wait()
	if len(f.calls) != 2*len(want) {
		t.Errorf("after the debounce: %v", f.calls)
	}
}

func TestShowWithoutSystem(t *testing.T) {
	k := New(nil, slog.New(slog.DiscardHandler))
	k.Show()
	k.Wait()
}
