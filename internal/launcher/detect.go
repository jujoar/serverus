package launcher

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// cloneHeroPaths are where Clone Hero's program may be, the registered install
// folders first. It has no fixed place: many just unpack it somewhere.
func (l *Launcher) cloneHeroPaths(installDirs []string) (paths []string) {
	dirs := append([]string{}, installDirs...)
	add := func(variable string, below ...string) {
		if base := l.Env(variable); base != "" {
			dirs = append(dirs, filepath.Join(append([]string{base}, below...)...))
		}
	}
	for _, variable := range []string{"ProgramFiles", "ProgramW6432", "ProgramFiles(x86)"} {
		add(variable, "Clone Hero")
	}
	add("LOCALAPPDATA", "Programs", "Clone Hero")
	add("LOCALAPPDATA", "Clone Hero")
	for _, dir := range dirs {
		paths = append(paths, filepath.Join(dir, CloneHero.Exe()))
	}
	return paths
}

// The YARC Launcher's profile of each YARG channel.
var yargProfiles = map[string]string{
	"release": "2d78800c-1397-496a-83c1-50759607999a",
	"nightly": "35dc0e7e-e9b5-49f3-881d-8dbed8678dc7",
}

// An install's ID names a folder, and may be nothing else.
var installID = regexp.MustCompile(`^[0-9A-Za-z-]{1,64}$`)

type yarcSettings struct {
	DownloadLocation string `json:"downloadLocation"`
	ActiveProfiles   []struct {
		UUID    string `json:"uuid"` // of the install
		Profile struct {
			UUID string `json:"uuid"` // of the channel
		} `json:"profile"`
	} `json:"activeProfiles"`
}

// yargPaths reads the YARC Launcher's settings, which are never written. It
// returns where YARG of the channel may be, and the launcher's download folder;
// both are empty without a readable launcher.
func (l *Launcher) yargPaths(channel string) (paths []string, downloads string) {
	appData := l.Env("APPDATA")
	if appData == "" {
		return nil, ""
	}
	f, err := os.Open(filepath.Join(appData, "in.yarg.launcher", "settings.json"))
	if err != nil {
		return nil, ""
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1<<20))
	var settings yarcSettings
	if err != nil || json.Unmarshal(bytes.TrimPrefix(data, []byte("\ufeff")), &settings) != nil {
		return nil, ""
	}
	downloads = settings.DownloadLocation
	if local := l.Env("LOCALAPPDATA"); downloads == "" && local != "" {
		downloads = filepath.Join(local, "YARC")
	}
	if !filepath.IsAbs(downloads) {
		return nil, ""
	}
	channels := []string{channel}
	if yargProfiles[channel] == "" {
		channels = []string{"release", "nightly"}
	}
	for _, c := range channels {
		for _, active := range settings.ActiveProfiles {
			if strings.EqualFold(active.Profile.UUID, yargProfiles[c]) && installID.MatchString(active.UUID) {
				paths = append(paths, filepath.Join(downloads, "YARG Installs", active.UUID, "installation", YARG.Exe()))
			}
		}
	}
	return paths, downloads
}
