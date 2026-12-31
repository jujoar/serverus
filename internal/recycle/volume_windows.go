//go:build windows && (amd64 || arm64)

package recycle

import (
	"errors"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	getFinalPathName   = kernel32.NewProc("GetFinalPathNameByHandleW")
	getVolumePathName  = kernel32.NewProc("GetVolumePathNameW")
	getVolumeGUIDName  = kernel32.NewProc("GetVolumeNameForVolumeMountPointW")
	getDriveType       = kernel32.NewProc("GetDriveTypeW")
	explorerPolicies   = `Software\Microsoft\Windows\CurrentVersion\Policies\Explorer`
	bitBucketVolumeKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\BitBucket\Volume\`
)

// volumeOf describes the drive that really holds path: a junction or a mounted
// folder above it may lead to a share or a USB stick.
func volumeOf(path string) (volume, error) {
	real, err := finalPath(filepath.Dir(path))
	if err != nil {
		return volume{}, err
	}
	if isUNC(real) {
		return volume{}, nil // no drive type: refused
	}
	root, err := volumeString(getVolumePathName, strings.TrimPrefix(real, `\\?\`))
	if err != nil {
		return volume{}, err
	}
	rootPtr, err := syscall.UTF16PtrFromString(root)
	if err != nil {
		return volume{}, err
	}
	kind, _, _ := getDriveType.Call(uintptr(unsafe.Pointer(rootPtr)))
	v := volume{driveType: uint32(kind)}
	v.disabled = registryDWORD(syscall.HKEY_CURRENT_USER, explorerPolicies, "NoRecycleFiles") != 0 ||
		registryDWORD(syscall.HKEY_LOCAL_MACHINE, explorerPolicies, "NoRecycleFiles") != 0
	// \\?\Volume{GUID}\ : Windows keeps the bin's settings under the GUID.
	if name, err := volumeString(getVolumeGUIDName, root); err == nil {
		if i := strings.Index(name, "{"); i >= 0 {
			key := bitBucketVolumeKey + strings.TrimRight(name[i:], `\`)
			v.disabled = v.disabled || registryDWORD(syscall.HKEY_CURRENT_USER, key, "NukeOnDelete") != 0
			v.capacity = int64(registryDWORD(syscall.HKEY_CURRENT_USER, key, "MaxCapacity")) << 20 // MiB
		}
	}
	return v, nil
}

// volumeString calls a function that answers about path in a UTF-16 buffer.
func volumeString(proc *syscall.LazyProc, path string) (string, error) {
	in, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	out := make([]uint16, 1024)
	if ok, _, err := proc.Call(uintptr(unsafe.Pointer(in)), uintptr(unsafe.Pointer(&out[0])), uintptr(len(out))); ok == 0 {
		return "", err
	}
	return syscall.UTF16ToString(out), nil
}

// finalPath resolves links, junctions and mapped drives in dir.
func finalPath(dir string) (string, error) {
	p, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return "", err
	}
	// Backup semantics is what opens a folder.
	h, err := syscall.CreateFile(p, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return "", err
	}
	defer syscall.CloseHandle(h)
	out := make([]uint16, 1024)
	n, _, err := getFinalPathName.Call(uintptr(h), uintptr(unsafe.Pointer(&out[0])), uintptr(len(out)), 0)
	if n == 0 || int(n) >= len(out) {
		return "", errors.Join(errors.New("cannot resolve the folder"), err)
	}
	return syscall.UTF16ToString(out[:n]), nil
}

// registryDWORD is 0 for a value that is not there.
func registryDWORD(root syscall.Handle, path, name string) uint32 {
	p, pathErr := syscall.UTF16PtrFromString(path)
	n, nameErr := syscall.UTF16PtrFromString(name)
	if pathErr != nil || nameErr != nil {
		return 0
	}
	var key syscall.Handle
	if syscall.RegOpenKeyEx(root, p, 0, syscall.KEY_READ, &key) != nil {
		return 0
	}
	defer syscall.RegCloseKey(key)
	var value, kind uint32
	size := uint32(unsafe.Sizeof(value))
	err := syscall.RegQueryValueEx(key, n, nil, &kind, (*byte)(unsafe.Pointer(&value)), &size)
	if err != nil || kind != syscall.REG_DWORD {
		return 0
	}
	return value
}
