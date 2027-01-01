package main

import (
	"flag"
	"slices"
	"testing"
	"time"
)

// A restart must open what the settings say, whatever this run was told.
func TestSavedModeArgs(t *testing.T) {
	set := flag.NewFlagSet("serverus", flag.ContinueOnError)
	var launch launchFlags
	launch.register(set)
	set.String("config", "config.json", "")
	set.String("reopen-window", "", "")
	set.Bool("after-update", false, "")
	set.Bool("log-stderr", false, "")
	if err := set.Parse([]string{"--app", "--kiosk", "--no-browser", `-config=C:\My Games\config.json`,
		"-log-stderr", "-after-update", "-reopen-window=app"}); err != nil {
		t.Fatal(err)
	}
	got := savedModeArgs(restartArgs(set))
	want := []string{`-config=C:\My Games\config.json`, "-log-stderr=true"}
	if !slices.Equal(got, want) {
		t.Errorf("args = %q, want %q", got, want)
	}
}

// The real start and quit are replaced: no test restarts a process.
func TestRestarter(t *testing.T) {
	quit := make(chan struct{})
	var started [][]string
	r := newRestarter("serverus.exe", []string{"-config=x"}, func() { close(quit) })
	r.delay = time.Millisecond
	r.start = func(exe string, args []string) error {
		started = append(started, append([]string{exe}, args...))
		return nil
	}
	// Quitting for another reason starts nothing.
	if err := r.Relaunch(); err != nil || started != nil {
		t.Fatalf("not asked: %v, %v", started, err)
	}
	r.hook()()
	select {
	case <-quit:
	case <-time.After(5 * time.Second):
		t.Fatal("did not quit")
	}
	for range 2 { // once only
		if err := r.Relaunch(); err != nil {
			t.Fatal(err)
		}
	}
	if len(started) != 1 || !slices.Equal(started[0], []string{"serverus.exe", "-config=x"}) {
		t.Errorf("started %q", started)
	}
}

func TestNoRestarterWithoutAnExe(t *testing.T) {
	r := newRestarter("", nil, func() {})
	if r != nil || r.hook() != nil || r.Relaunch() != nil {
		t.Errorf("got %+v", r)
	}
}
