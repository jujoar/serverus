package version

import (
	"os"
	"regexp"
	"testing"
)

func TestCurrentMatchesTheBuildFiles(t *testing.T) {
	for file, pattern := range map[string]string{
		"../../web/package.json":          `"version": "([^"]+)"`,
		"../../scripts/installer.iss":     `#define AppVersion "([^"]+)"`,
		"../../scripts/build.ps1":         `\$Version = '([^']+)'`,
		"../../scripts/genassets/main.go": `"ProductVersion", "([^"]+)"`,
	} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		found := regexp.MustCompile(pattern).FindSubmatch(data)
		if found == nil || string(found[1]) != Current {
			t.Errorf("%s names version %q, want %q", file, found, Current)
		}
	}
}
