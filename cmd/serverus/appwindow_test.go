package main

import (
	"errors"
	"flag"
	"path/filepath"
	"slices"
	"testing"
)

func TestNativeWindowIsPreferred(t *testing.T) {
	chrome := filepath.Join("pf", "Google", "Chrome", "Application", "chrome.exe")
	broken := errors.New("no WebView2")
	for name, tc := range map[string]struct {
		mode                      launchMode
		err, later                error // from Open at once, or from the window's thread
		native                    []bool
		external, fallbackBrowser int
	}{
		"browser mode leaves it alone": {mode: modeBrowser, fallbackBrowser: 1},
		"app":                          {mode: modeApp, native: []bool{false}},
		"kiosk is fullscreen":          {mode: modeKiosk, native: []bool{true}},
		"no runtime":                   {mode: modeKiosk, err: broken, native: []bool{true}, external: 1},
		"window not made":              {mode: modeApp, later: broken, native: []bool{false}, external: 1},
	} {
		var native []bool
		var external, browser int
		env := fakeMachine([]string{chrome}, nil)
		env.start = func(string, []string) error { external++; return nil }
		env.fallback = func(string) { browser++ }
		env.native = func(url string, fullscreen bool, failed func(error)) error {
			native = append(native, fullscreen)
			if tc.later != nil {
				failed(tc.later)
			}
			return tc.err
		}
		newOpener(tc.mode, env)("http://x")
		if !slices.Equal(native, tc.native) || external != tc.external || browser != tc.fallbackBrowser {
			t.Errorf("%s: native %v, external %d, browser %d", name, native, external, browser)
		}
	}
}

func TestWebviewProfile(t *testing.T) {
	got := webviewProfile(func(string) string { return "local" })
	if want := filepath.Join("local", "Serverus", "webview2"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := webviewProfile(func(string) string { return "" }); !filepath.IsAbs(got) {
		t.Errorf("without LOCALAPPDATA, %q is not absolute", got)
	}
}

func TestReopenFlags(t *testing.T) {
	for _, tc := range []struct {
		open, fullscreen bool
		want             []string
	}{
		{},
		{open: true, want: []string{"-reopen-window=app"}},
		{open: true, fullscreen: true, want: []string{"-reopen-window=kiosk"}},
	} {
		got := reopenArgs(func() (bool, bool) { return tc.open, tc.fullscreen })()
		if !slices.Equal(got, tc.want) {
			t.Errorf("%+v: %v", tc, got)
		}
	}
	// A second update must not carry the first one's.
	set := flag.NewFlagSet("serverus", flag.ContinueOnError)
	set.String("reopen-window", "", "")
	if err := set.Parse([]string{"-reopen-window=kiosk"}); err != nil {
		t.Fatal(err)
	}
	if got := restartArgs(set); len(got) != 0 {
		t.Errorf("restart args %v", got)
	}
	if parseWindowMode("kiosk") != modeKiosk || parseWindowMode("app") != modeApp {
		t.Error("reopen mode")
	}
}

func TestOpenRequested(t *testing.T) {
	var got []string
	openAs := func(m launchMode) func(string) {
		return func(string) { got = append(got, m.String()) }
	}
	for _, mode := range handOverModes {
		openRequested(mode, "u", func(string) { got = append(got, "own") }, openAs)
	}
	if want := []string{"own", "browser", "app", "kiosk"}; !slices.Equal(got, want) {
		t.Errorf("opened %v, want %v", got, want)
	}
}
