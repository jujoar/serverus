package launcher

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// CheckExe accepts only an existing local file called as the game's program is,
// outside the songs folders. It returns an error code, or "" for a usable path.
//
// Charts arrive in the songs folders from downloads, imports and other devices,
// so nothing there is ever run, whatever its name.
func CheckExe(path string, g Game, libraryDirs []string) string {
	path = filepath.FromSlash(path)
	parts := strings.Split(path, string(filepath.Separator))
	switch {
	case strings.HasPrefix(filepath.ToSlash(path), "//"): // network and device paths
		return "exe_path_network"
	case !filepath.IsAbs(path) || slices.Contains(parts, "..") || slices.Contains(parts, "."):
		return "exe_path_relative"
	case !g.Valid() || !strings.EqualFold(filepath.Base(path), g.Exe()):
		return "exe_path_name"
	}
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return "exe_path_missing"
	}
	if within(path, libraryDirs) || slices.ContainsFunc(parts, func(p string) bool {
		return strings.EqualFold(p, "$Recycle.Bin") // deleted songs keep their files' names
	}) {
		return "exe_path_library"
	}
	return ""
}

// within reports whether path is inside one of dirs. Folders are compared as
// files rather than by name, which short names and links would get past.
func within(path string, dirs []string) bool {
	var roots []os.FileInfo
	for _, dir := range dirs {
		if info, err := os.Stat(dir); err == nil {
			roots = append(roots, info)
		}
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil && resolved != path {
		if within(resolved, dirs) {
			return true
		}
	}
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		if info, err := os.Stat(dir); err == nil && slices.ContainsFunc(roots, func(root os.FileInfo) bool {
			return os.SameFile(root, info)
		}) {
			return true
		}
		if filepath.Dir(dir) == dir {
			return false
		}
	}
}

func firstUsable(g Game, candidates, libraryDirs []string) string {
	for _, path := range candidates {
		if CheckExe(path, g, libraryDirs) == "" {
			return filepath.Clean(path)
		}
	}
	return ""
}
