package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestClaimInstance(t *testing.T) {
	name := fmt.Sprintf("Serverus-test-%d", os.Getpid())
	release, running, err := claimInstance(name)
	if err != nil || running {
		t.Fatalf("first claim: running=%v, err=%v", running, err)
	}
	if _, running, err := claimInstance(name); err != nil || !running {
		t.Errorf("second claim: running=%v, err=%v", running, err)
	}
	release()
	release, running, err = claimInstance(name)
	if err != nil || running {
		t.Fatalf("claim after release: running=%v, err=%v", running, err)
	}
	release()
}

func TestSecondLaunchOpensTheRunningInstance(t *testing.T) {
	dir := t.TempDir()
	cfgPath, dbPath := filepath.Join(dir, "config.json"), filepath.Join(dir, "serverus.db")
	port := 20000 + os.Getpid()%20000
	cfg := fmt.Sprintf(`{"mode":"unconfigured","server":{"host":"0.0.0.0","port":%d}}`, port)
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	release, running, err := claimInstance(fmt.Sprintf("Serverus-%d", port))
	if err != nil || running {
		t.Fatalf("claim: running=%v, err=%v", running, err)
	}
	defer release()

	var opened []string
	if err := run(options{configPath: cfgPath, dbPath: dbPath, browse: func(url string) { opened = append(opened, url) }}); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("http://localhost:%d", port); len(opened) != 1 || opened[0] != want {
		t.Errorf("opened %v, want [%s]", opened, want)
	}
	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Error("the second launch touched the database")
	}
	if err := run(options{configPath: cfgPath, dbPath: dbPath}); err != nil { // --no-browser
		t.Errorf("without a browser: %v", err)
	}
}
