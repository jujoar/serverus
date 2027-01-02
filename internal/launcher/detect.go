package launcher

// cloneHeroPaths are where Clone Hero's program may be, the likeliest first. It
// has no fixed place: many just unpack it somewhere.
func (l *Launcher) cloneHeroPaths(s Settings) []string {
	const name = "Clone Hero"
	dirs := append([]string{}, s.InstallDirs...) // from the registry
	dirs = append(dirs, besideSongs(s.LibraryDirs, name)...)
	dirs = append(dirs, l.programDirs(name)...)
	dirs = append(dirs, l.under("USERPROFILE", name)...)
	paths := append(programsIn(CloneHero, dirs), l.shortcutTargets(name)...)

	// The Clone Hero Launcher keeps the game in folders of its own.
	var launcher []string
	for _, variable := range []string{"LOCALAPPDATA", "APPDATA"} {
		for _, root := range l.under(variable, name+" Launcher") {
			launcher = append(launcher, root)
			for _, child := range children(root, maxListed) {
				launcher = append(append(launcher, child), children(child, maxListed)...)
				if len(launcher) > maxListed {
					break
				}
			}
		}
	}
	return append(paths, programsIn(CloneHero, append(launcher, l.driveDirs(name)...))...)
}
