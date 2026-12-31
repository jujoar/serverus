package logging

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("no console") }

// A GUI build has no stderr, which must not keep records out of the file.
func TestFileSurvivesMissingConsole(t *testing.T) {
	for name, console := range map[string]*brokenWriter{"broken": {}, "none": nil} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "serverus.log")
			logger, closer, err := NewWithConsole("", path, 0, nil)
			if console != nil {
				closer.Close()
				logger, closer, err = NewWithConsole("", path, 0, console)
			}
			if err != nil {
				t.Fatal(err)
			}
			logger.Info("hello file")
			closer.Close()
			if data, err := os.ReadFile(path); err != nil || !strings.Contains(string(data), "hello file") {
				t.Errorf("log = %q, %v", data, err)
			}
		})
	}
}
