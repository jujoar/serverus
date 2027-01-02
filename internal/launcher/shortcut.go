package launcher

import (
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

const startMenu = "Microsoft/Windows/Start Menu/Programs"

// A Start menu or a desktop holds far more than a folder of games.
const maxShortcuts = 1024

// shortcutTargets are what the Start menu and desktop shortcuts called
// "<name>*.lnk" point at. A Start menu folder of its own is looked into.
func (l *Launcher) shortcutTargets(name string) (targets []string) {
	var dirs []string
	for _, variable := range []string{"APPDATA", "ProgramData"} {
		for _, menu := range l.under(variable, filepath.FromSlash(startMenu)) {
			dirs = append(append(dirs, menu), children(menu, maxShortcuts)...)
		}
	}
	dirs = append(dirs, l.under("USERPROFILE", "Desktop")...)
	dirs = append(dirs, l.under("USERPROFILE", "OneDrive", "Desktop")...)
	dirs = append(dirs, l.under("PUBLIC", "Desktop")...)
	prefix := strings.ToLower(name)
	for _, dir := range dirs {
		for _, entry := range list(dir, maxShortcuts) {
			file := strings.ToLower(entry.Name())
			if !strings.HasPrefix(file, prefix) || !strings.HasSuffix(file, ".lnk") {
				continue
			}
			if target := shortcutTarget(filepath.Join(dir, entry.Name())); target != "" {
				targets = append(targets, target)
			}
		}
	}
	return targets
}

// shortcutTarget reads the local file a Windows shortcut points at, or "". See
// [MS-SHLLINK]: a header, an optional ID list, then where the target is.
func shortcutTarget(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1<<16))
	const header, hasIDList, hasLinkInfo = 0x4C, 0x1, 0x2
	le := binary.LittleEndian
	if err != nil || len(data) < header || le.Uint32(data) != header {
		return ""
	}
	flags, at := le.Uint32(data[20:]), header
	if flags&hasIDList != 0 {
		if len(data) < at+2 {
			return ""
		}
		at += 2 + int(le.Uint16(data[at:]))
	}
	if flags&hasLinkInfo == 0 || len(data) < at+28 {
		return ""
	}
	info := data[at:]
	size, headerSize := int(le.Uint32(info)), int(le.Uint32(info[4:]))
	if size < 28 || size > len(info) || le.Uint32(info[8:])&1 == 0 { // no local path
		return ""
	}
	info = info[:size]
	// The base path and what follows it, in Unicode where the shortcut has it.
	if headerSize >= 0x24 && size >= 0x24 {
		return wideString(info, le.Uint32(info[28:])) + wideString(info, le.Uint32(info[32:]))
	}
	return narrowString(info, le.Uint32(info[16:])) + narrowString(info, le.Uint32(info[24:]))
}

// narrowString reads the system code page as Latin-1, which Western ones mostly are.
func narrowString(b []byte, at uint32) string {
	var out []rune
	for i := int64(at); i < int64(len(b)) && b[i] != 0; i++ {
		out = append(out, rune(b[i]))
	}
	return string(out)
}

func wideString(b []byte, at uint32) string {
	var out []uint16
	for i := int64(at); i+1 < int64(len(b)); i += 2 {
		c := binary.LittleEndian.Uint16(b[i:])
		if c == 0 {
			break
		}
		out = append(out, c)
	}
	return string(utf16.Decode(out))
}
