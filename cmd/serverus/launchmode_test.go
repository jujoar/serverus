package main

import (
	"flag"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"serverus/internal/config"
)

func TestLaunchFlags(t *testing.T) {
	for _, tc := range []struct {
		args      string
		mode      launchMode
		noBrowser bool
		note      []string // nil wants no note
	}{
		{args: "", mode: modeBrowser},
		{args: "-no-browser", mode: modeBrowser, noBrowser: true},
		{args: "--app", mode: modeApp},
		{args: "--kiosk", mode: modeKiosk},
		{args: "--app --kiosk", mode: modeKiosk, note: []string{"using -kiosk"}},
		{args: "--kiosk --app", mode: modeKiosk, note: []string{"using -kiosk"}},
		{args: "--app --no-browser", mode: modeApp, noBrowser: true, note: []string{"-no-browser wins over -app"}},
		{args: "--app --kiosk --no-browser", mode: modeKiosk, noBrowser: true, note: []string{"-no-browser wins over -kiosk"}},
		{args: "--kiosk=false --app", mode: modeApp},
	} {
		var f launchFlags
		fs := flag.NewFlagSet("serverus", flag.ContinueOnError)
		f.register(fs)
		if err := fs.Parse(strings.Fields(tc.args)); err != nil {
			t.Fatalf("%q: %v", tc.args, err)
		}
		note := f.note()
		if f.mode() != tc.mode || f.noBrowser != tc.noBrowser || (note == "") != (tc.note == nil) {
			t.Errorf("%q: mode %v, noBrowser %v, note %q", tc.args, f.mode(), f.noBrowser, note)
		}
		for _, want := range tc.note {
			if !strings.Contains(note, want) {
				t.Errorf("%q: note %q lacks %q", tc.args, note, want)
			}
		}
	}
}

func TestUsageDocumentsPrecedence(t *testing.T) {
	var out strings.Builder
	var f launchFlags
	fs := flag.NewFlagSet("serverus", flag.ContinueOnError)
	fs.SetOutput(&out)
	f.register(fs)
	fs.PrintDefaults()
	for _, want := range []string{"-app", "-kiosk", "wins over -app", "wins over -app and -kiosk"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("usage lacks %q:\n%s", want, out.String())
		}
	}
}

func TestSavedLaunchModePrecedence(t *testing.T) {
	for _, tc := range []struct {
		args, saved string
		want        launchMode
		noBrowser   bool
	}{
		{args: "", saved: "", want: modeBrowser},
		{args: "", saved: "browser", want: modeBrowser},
		{args: "", saved: "app", want: modeApp},
		{args: "", saved: "kiosk", want: modeKiosk},
		{args: "", saved: "nonsense", want: modeBrowser},
		{args: "--app", saved: "kiosk", want: modeApp},
		{args: "--kiosk", saved: "browser", want: modeKiosk},
		{args: "--app=false", saved: "kiosk", want: modeBrowser},
		// -no-browser stops the startup window only; the tray keeps the saved mode.
		{args: "--no-browser", saved: "kiosk", want: modeKiosk, noBrowser: true},
		{args: "--no-browser --app", saved: "kiosk", want: modeApp, noBrowser: true},
	} {
		var f launchFlags
		fs := flag.NewFlagSet("serverus", flag.ContinueOnError)
		f.register(fs)
		if err := fs.Parse(strings.Fields(tc.args)); err != nil {
			t.Fatalf("%q: %v", tc.args, err)
		}
		explicit := false
		fs.Visit(func(fl *flag.Flag) { explicit = explicit || fl.Name == "app" || fl.Name == "kiosk" })
		if got := f.resolve(explicit, tc.saved); got != tc.want || f.noBrowser != tc.noBrowser {
			t.Errorf("%q with %q saved: %v, want %v", tc.args, tc.saved, got, tc.want)
		}
	}
}

func TestSavedOpenerReadsTheSettingsEachTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	var opened []launchMode
	open := launchFlags{}.savedOpener(false, path, func(m launchMode) func(string) {
		return func(string) { opened = append(opened, m) }
	})
	open("u") // no config yet
	for _, saved := range []string{config.LaunchKiosk, config.LaunchApp} {
		if err := config.Save(path, config.Config{LaunchMode: saved}); err != nil {
			t.Fatal(err)
		}
		open("u")
	}
	if want := []launchMode{modeBrowser, modeKiosk, modeApp}; !slices.Equal(opened, want) {
		t.Errorf("opened %v, want %v", opened, want)
	}
}
