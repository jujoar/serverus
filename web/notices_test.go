package web

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// THIRD_PARTY_NOTICES.txt ships inside the binary, so it has to follow every
// dependency upgrade: regenerate it with "npm run notices" in web/.
func TestNoticesNameWhatShips(t *testing.T) {
	data, err := os.ReadFile("../THIRD_PARTY_NOTICES.txt")
	if err != nil {
		t.Fatal(err)
	}
	notices := strings.ReplaceAll(string(data), "\r\n", "\n")
	// A section's title sits between two rules; npm's end with the license.
	has := func(title string) bool {
		return strings.Contains(notices, "=\n"+title+"\n=") || strings.Contains(notices, "=\n"+title+" (")
	}

	// Art, which neither go.mod nor package-lock.json names.
	if !has("Kenney Input Prompts 1.5, controller button glyphs") {
		t.Error("no section for the Kenney controller glyphs")
	}

	// The Go modules in the Windows build (scripts/build.ps1).
	cmd := exec.Command("go", "list", "-deps", "-f", "{{if and .Module (not .Module.Main)}}{{.Module.Path}} {{.Module.Version}}{{end}}", "./cmd/serverus")
	cmd.Dir = ".."
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	modules := 0
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		modules++
		if !has(line) {
			t.Errorf("no section for Go module %q", line)
		}
	}
	if modules == 0 {
		t.Fatal("go list named no module")
	}

	// The npm packages whose code or CSS ends up in dist.
	lock, err := os.ReadFile("package-lock.json")
	if err != nil {
		t.Fatal(err)
	}
	var tree struct {
		Packages map[string]struct{ Version string }
	}
	if err := json.Unmarshal(lock, &tree); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"react", "react-dom", "scheduler", "qrcode", "dijkstrajs", "tailwindcss", "vite", "rolldown"} {
		version := tree.Packages["node_modules/"+name].Version
		if version == "" || !has(name+" "+version) {
			t.Errorf("no section for npm package %s %s", name, version)
		}
	}
}
