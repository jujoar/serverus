package server

import (
	"strings"
	"syscall"
	"unsafe"

	"serverus/internal/launcher"
)

// cloneHeroInstallDirs reads Clone Hero's folders from the uninstall entries. It
// is best effort: unreadable keys are skipped.
func cloneHeroInstallDirs() (dirs []string) {
	const uninstall = `\Microsoft\Windows\CurrentVersion\Uninstall`
	for _, root := range []syscall.Handle{syscall.HKEY_CURRENT_USER, syscall.HKEY_LOCAL_MACHINE} {
		for _, path := range []string{`Software` + uninstall, `Software\WOW6432Node` + uninstall} {
			key, ok := openKey(root, path)
			if !ok {
				continue
			}
			for i := uint32(0); ; i++ {
				var name [256]uint16 // key names are at most 255 characters
				n := uint32(len(name))
				if syscall.RegEnumKeyEx(key, i, &name[0], &n, nil, nil, nil, nil) != nil {
					break
				}
				app, ok := openKey(key, syscall.UTF16ToString(name[:n]))
				if !ok {
					continue
				}
				if strings.Contains(strings.ToLower(stringValue(app, "DisplayName")), "clone hero") {
					dirs = append(dirs, launcher.InstallDirs(stringValue(app, "InstallLocation"),
						stringValue(app, "DisplayIcon"), stringValue(app, "UninstallString"))...)
				}
				syscall.RegCloseKey(app)
			}
			syscall.RegCloseKey(key)
		}
	}
	return dirs
}

func openKey(parent syscall.Handle, path string) (key syscall.Handle, ok bool) {
	p, err := syscall.UTF16PtrFromString(path)
	return key, err == nil && syscall.RegOpenKeyEx(parent, p, 0, syscall.KEY_READ, &key) == nil
}

// stringValue returns "" if the value is missing, not a string or too long.
func stringValue(key syscall.Handle, name string) string {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return ""
	}
	var buf [1024]uint16
	var kind uint32
	size := uint32(unsafe.Sizeof(buf))
	err = syscall.RegQueryValueEx(key, p, nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size)
	if err != nil || (kind != syscall.REG_SZ && kind != syscall.REG_EXPAND_SZ) {
		return ""
	}
	return syscall.UTF16ToString(buf[:size/2])
}
