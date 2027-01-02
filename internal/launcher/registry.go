package launcher

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// InstallDirs are the folders an uninstall entry of the registry names: where it
// says the program is, and where its icon and its uninstaller are.
func InstallDirs(location, icon, uninstall string) (dirs []string) {
	add := func(dir string) {
		if filepath.IsAbs(dir) && !slices.Contains(dirs, filepath.Clean(dir)) {
			dirs = append(dirs, filepath.Clean(dir))
		}
	}
	add(strings.Trim(location, `" `))
	for _, value := range []string{icon, uninstall} {
		if program := programOf(value); program != "" {
			add(filepath.Dir(program))
		}
	}
	return dirs
}

var programEnd = regexp.MustCompile(`(?i)\.(exe|ico)\b`)

// programOf takes the file out of a command line or an icon reference, such as
// `"C:\Game\unins000.exe" /SILENT` or `C:\Game\Game.exe,0`.
func programOf(value string) string {
	value = strings.TrimSpace(value)
	if quoted, ok := strings.CutPrefix(value, `"`); ok {
		program, _, closed := strings.Cut(quoted, `"`)
		if !closed {
			return ""
		}
		return program
	}
	if end := programEnd.FindStringIndex(value); end != nil {
		return value[:end[1]]
	}
	return ""
}
