package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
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

func TestSecondLaunchHandsOverToTheRunningInstance(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	port := 21000 + os.Getpid()%20000
	cfg := fmt.Sprintf(`{"mode":"unconfigured","server":{"host":"0.0.0.0","port":%d}}`, port)
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	release, running, err := claimInstance(fmt.Sprintf("Serverus-%d", port))
	if err != nil || running {
		t.Fatalf("claim: running=%v, err=%v", running, err)
	}
	defer release()

	var opened, asked int
	o := options{configPath: cfgPath, dbPath: filepath.Join(dir, "serverus.db"),
		browse:   func(string) { opened++ },
		handOver: func(p int) bool { asked = p; return true }}
	if err := run(o); err != nil {
		t.Fatal(err)
	}
	if asked != port || opened != 0 {
		t.Errorf("asked port %d, opened %d times here", asked, opened)
	}
	// An instance that cannot be asked, such as an older one: this process opens
	// it outside, as a window of its own would end with it.
	var outside int
	o.handOver, o.outside = func(int) bool { return false }, func(string) { outside++ }
	if err := run(o); err != nil || outside != 1 || opened != 0 {
		t.Errorf("without a handover: outside %d, window %d, %v", outside, opened, err)
	}
	o.handOver = func(p int) bool { asked = p; return true }
	asked, o.browse = 0, nil // -no-browser opens nothing, there or here
	if err := run(o); err != nil || asked != 0 {
		t.Errorf("without a browser: asked %d, %v", asked, err)
	}
}

func TestOpenEvents(t *testing.T) {
	port := 22000 + os.Getpid()%20000
	if signalRunning(port, "") {
		t.Fatal("reached an instance that is not listening")
	}
	asked := make(chan string, len(handOverModes))
	stop := listenForOpen(port, func(mode string) { asked <- mode })
	for _, mode := range handOverModes {
		if !signalRunning(port, mode) {
			t.Fatalf("%q: not reached", mode)
		}
		select {
		case got := <-asked:
			if got != mode {
				t.Errorf("asked for %q, got %q", mode, got)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%q: nothing opened", mode)
		}
	}
	stop()
	if signalRunning(port, "") {
		t.Error("still reachable after stop")
	}
}
