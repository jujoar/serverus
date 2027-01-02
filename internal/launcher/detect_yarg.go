package launcher

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The YARC Launcher's profile of each YARG channel.
var yargProfiles = map[string]string{
	"release": "2d78800c-1397-496a-83c1-50759607999a",
	"nightly": "35dc0e7e-e9b5-49f3-881d-8dbed8678dc7",
}

// An install's ID names a folder, and may be nothing else.
var installID = regexp.MustCompile(`^[0-9A-Za-z-]{1,64}$`)

// The YARC Launcher keeps each of its installs in a folder here.
const yargInstalls = "YARG Installs"

type yarcInstall struct{ id, profile string }

type yarcSettings struct {
	downloads string
	installs  []yarcInstall
}

// field finds a setting however its name is spelled: downloadLocation,
// download_location and Download-Location are one.
func field(object map[string]any, names ...string) any {
	plain := strings.NewReplacer("_", "", "-", "")
	for _, name := range names {
		for key, value := range object {
			if strings.EqualFold(plain.Replace(key), name) {
				return value
			}
		}
	}
	return nil
}

// readYARC reads one of the launcher's settings files, which are never written.
func readYARC(path string) (s yarcSettings, ok bool) {
	f, err := os.Open(path)
	if err != nil {
		return s, false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1<<20))
	var root map[string]any
	if err != nil || json.Unmarshal(bytes.TrimPrefix(data, []byte("\ufeff")), &root) != nil {
		return s, false
	}
	s.downloads, _ = field(root, "downloadlocation", "downloadfolder", "downloaddirectory",
		"installlocation", "installfolder", "installdirectory", "installpath").(string)
	active, _ := field(root, "activeprofiles").([]any)
	for _, entry := range active {
		install, _ := entry.(map[string]any)
		profile, _ := field(install, "profile").(map[string]any)
		id, _ := field(install, "uuid", "id").(string)
		of, _ := field(profile, "uuid", "id").(string)
		if installID.MatchString(id) {
			s.installs = append(s.installs, yarcInstall{id, of})
		}
	}
	return s, true
}

// yarc reads what the launcher has saved, wherever it did. The download folder
// is empty without a readable launcher.
func (l *Launcher) yarc() (found yarcSettings) {
	read := false
	for _, dir := range append(l.under("APPDATA", "in.yarg.launcher"), l.under("LOCALAPPDATA", "YARC")...) {
		for _, name := range []string{"settings.json", "config.json"} {
			s, ok := readYARC(filepath.Join(dir, name))
			if !ok {
				continue
			}
			read = true
			if found.downloads == "" && filepath.IsAbs(s.downloads) {
				found.downloads = s.downloads
			}
			found.installs = append(found.installs, s.installs...)
		}
	}
	if standard := l.under("LOCALAPPDATA", "YARC"); read && found.downloads == "" && len(standard) > 0 {
		found.downloads = standard[0]
	}
	return found
}

// yargPaths are where YARG of the channel may be, the likeliest first, and the
// launcher's download folder.
func (l *Launcher) yargPaths(s Settings) (paths []string, downloads string) {
	const name = "YARG"
	launcher := l.yarc()
	roots := l.under("LOCALAPPDATA", "YARC")
	if launcher.downloads != "" {
		roots = append([]string{launcher.downloads}, roots...)
	}
	installed := func(root, id string) string {
		return filepath.Join(root, yargInstalls, id, "installation", YARG.Exe())
	}

	channels := []string{s.YARGChannel}
	if yargProfiles[s.YARGChannel] == "" {
		channels = []string{"release", "nightly"}
	}
	var other []string // installs the launcher lists as another channel's
	for _, c := range channels {
		for _, install := range launcher.installs {
			if strings.EqualFold(install.profile, yargProfiles[c]) {
				for _, root := range roots {
					paths = append(paths, installed(root, install.id))
				}
			}
		}
	}
	for _, install := range launcher.installs {
		if !slices.ContainsFunc(channels, func(c string) bool { return strings.EqualFold(install.profile, yargProfiles[c]) }) {
			other = append(other, install.id)
		}
	}
	// Without settings that name it, whatever the launcher has installed.
	for _, root := range roots {
		for _, dir := range children(filepath.Join(root, yargInstalls), maxListed) {
			if id := filepath.Base(dir); !slices.Contains(other, id) {
				paths = append(paths, installed(root, id))
			}
		}
	}

	var dirs []string
	dirs = append(dirs, l.under("USERPROFILE", "Documents", name)...)
	dirs = append(dirs, l.under("USERPROFILE", "OneDrive", "Documents", name)...)
	dirs = append(dirs, l.programDirs(name)...)
	dirs = append(dirs, besideSongs(s.LibraryDirs, name)...)
	dirs = append(dirs, l.driveDirs(name)...)
	return append(paths, programsIn(YARG, dirs)...), launcher.downloads
}

// installRoot is the download folder that holds path, if the launcher installed it.
func installRoot(path string) string {
	installs := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	if !strings.EqualFold(filepath.Base(installs), yargInstalls) {
		return ""
	}
	return filepath.Dir(installs)
}
