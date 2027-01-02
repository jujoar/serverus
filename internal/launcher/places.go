package launcher

import (
	"os"
	"path/filepath"
)

// Only so many entries are ever listed in one place: nothing is searched for.
const maxListed = 64

// under is the folder below the one an environment variable names, if it is set.
func (l *Launcher) under(variable string, below ...string) []string {
	base := l.Env(variable)
	if base == "" {
		return nil
	}
	return []string{filepath.Join(append([]string{base}, below...)...)}
}

// programDirs are where programs are usually installed.
func (l *Launcher) programDirs(name string) (dirs []string) {
	for _, variable := range []string{"ProgramFiles", "ProgramW6432", "ProgramFiles(x86)"} {
		dirs = append(dirs, l.under(variable, name)...)
	}
	dirs = append(dirs, l.under("LOCALAPPDATA", "Programs", name)...)
	return append(dirs, l.under("LOCALAPPDATA", name)...)
}

// driveDirs are the usual folders at the top of the fixed drives.
func (l *Launcher) driveDirs(name string) (dirs []string) {
	if l.Drives == nil {
		return nil
	}
	for _, root := range l.Drives() {
		dirs = append(dirs, filepath.Join(root, "Games", name), filepath.Join(root, name))
	}
	return dirs
}

// besideSongs are the folders around the songs folders: a portable copy keeps
// its program next to them, or one level up.
func besideSongs(libraryDirs []string, name string) (dirs []string) {
	for _, songs := range libraryDirs {
		parent := filepath.Dir(filepath.Clean(songs))
		dirs = append(dirs, parent, filepath.Join(parent, name), filepath.Dir(parent))
	}
	return dirs
}

// list reads up to limit entries of dir.
func list(dir string, limit int) []os.DirEntry {
	f, err := os.Open(dir)
	if err != nil {
		return nil
	}
	defer f.Close()
	entries, _ := f.ReadDir(limit) // whatever was read counts
	return entries
}

// children lists the folders among the first limit entries of dir.
func children(dir string, limit int) (dirs []string) {
	for _, entry := range list(dir, limit) {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join(dir, entry.Name()))
		}
	}
	return dirs
}

// programsIn is where the game's program would be in each folder.
func programsIn(g Game, dirs []string) []string {
	paths := make([]string, len(dirs))
	for i, dir := range dirs {
		paths[i] = filepath.Join(dir, g.Exe())
	}
	return paths
}
