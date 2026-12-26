package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestLevelFilteringAndFileOutput(t *testing.T) {
	tests := []struct {
		level string
		want  []string
	}{
		{"debug", []string{"d-msg", "i-msg", "w-msg", "e-msg"}},
		{"", []string{"i-msg", "w-msg", "e-msg"}},
		{"WARN", []string{"w-msg", "e-msg"}},
		{"error", []string{"e-msg"}},
	}
	for _, tt := range tests {
		path := filepath.Join(t.TempDir(), "sub", "serverus.log")
		logger, closer, err := New(tt.level, path, 0)
		if err != nil {
			t.Fatal(err)
		}
		logger.Debug("d-msg")
		logger.Info("i-msg")
		logger.Warn("w-msg")
		logger.Error("e-msg")
		if err := closer.Close(); err != nil {
			t.Fatal(err)
		}
		got := read(t, path)
		for _, msg := range []string{"d-msg", "i-msg", "w-msg", "e-msg"} {
			want := strings.Contains(strings.Join(tt.want, " "), msg)
			if strings.Contains(got, msg) != want {
				t.Errorf("level %q: %s present = %v, want %v", tt.level, msg, !want, want)
			}
		}
	}
}

func TestUnknownLevelAndNoFile(t *testing.T) {
	if _, _, err := New("verbose", "", 0); err == nil {
		t.Error("unknown level: want error")
	}
	_, closer, err := New("info", "", 0)
	if err != nil || closer.Close() != nil {
		t.Errorf("no file: err = %v", err)
	}
}

func TestRotation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "serverus.log")
	// An existing file counts towards the limit.
	if err := os.WriteFile(path, []byte("old-run\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := &rotatingFile{path: path, maxBytes: 16}
	if err := f.open(); err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	write := func(s string) {
		t.Helper()
		if _, err := f.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	write("first-record\n")
	if got := read(t, path+".1"); got != "old-run\n" {
		t.Errorf("backup = %q", got)
	}
	write("second-record\n") // replaces the previous backup
	if got := read(t, path+".1"); got != "first-record\n" {
		t.Errorf("backup = %q", got)
	}
	if got := read(t, path); got != "second-record\n" {
		t.Errorf("current = %q", got)
	}

	f.Close()
	if _, err := f.Write([]byte("late")); err == nil {
		t.Error("write after close: want error")
	}
}
