package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSave(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested")
	path := filepath.Join(dir, "config.json")
	cfg := Config{
		Version: "dev", Mode: ModeServer, LogLevel: "debug",
		Server: &ServerConfig{Port: 9000, Host: "0.0.0.0", SongsDirs: map[string]string{"clone-hero": "Canción"}},
	}
	for range 2 { // the second save replaces an existing file
		if err := Save(path, cfg); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 || data[0] != '{' {
		t.Fatalf("want JSON without BOM, got %q, %v", data, err)
	}
	got, err := Load(path)
	if err != nil || !reflect.DeepEqual(*got, cfg) {
		t.Errorf("reload = %+v, %v", got, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Errorf("leftover files: %v, %v", entries, err)
	}
}
