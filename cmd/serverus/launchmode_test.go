package main

import (
	"flag"
	"strings"
	"testing"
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
