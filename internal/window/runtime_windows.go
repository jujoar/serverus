package window

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

// Where Microsoft Edge Update records the evergreen WebView2 Runtime.
const runtimeKey = `SOFTWARE\Microsoft\EdgeUpdate\ClientState\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`

// folderVariable names a fixed-version runtime to use instead, as Microsoft's
// own loader reads it.
const folderVariable = "WEBVIEW2_BROWSER_EXECUTABLE_FOLDER"

type installation struct {
	dll, version string
	kind         uintptr // 0: installed, 1: a folder given by folderVariable
}

// Available reports whether the WebView2 Runtime is installed.
func Available() bool {
	_, err := findRuntime()
	return err == nil
}

// findRuntime looks for the runtime the way WebView2Loader.dll does: for all
// users first, then for this one.
func findRuntime() (installation, error) {
	if dir := os.Getenv(folderVariable); dir != "" {
		return runtimeIn(dir, 1)
	}
	for _, root := range []syscall.Handle{syscall.HKEY_LOCAL_MACHINE, syscall.HKEY_CURRENT_USER} {
		if dir := registryString(root, runtimeKey, "EBWebView"); dir != "" {
			if found, err := runtimeIn(dir, 0); err == nil {
				return found, nil
			}
		}
	}
	return installation{}, ErrNoRuntime
}

// runtimeIn checks the folder of one version, which is named after it.
func runtimeIn(dir string, kind uintptr) (installation, error) {
	arch := map[string]string{"amd64": "x64", "386": "x86", "arm64": "arm64"}[runtime.GOARCH]
	dll := filepath.Join(dir, "EBWebView", arch, "EmbeddedBrowserWebView.dll")
	if !filepath.IsAbs(dll) {
		return installation{}, ErrNoRuntime // never a DLL from the current folder
	}
	if _, err := os.Stat(dll); err != nil {
		return installation{}, fmt.Errorf("%w: %w", ErrNoRuntime, err)
	}
	return installation{dll: dll, version: filepath.Base(dir), kind: kind}, nil
}

// registryString reads a string from the 32-bit view, or "" if it cannot.
func registryString(root syscall.Handle, path, name string) string {
	const wow6432 = 0x0200 // KEY_WOW64_32KEY
	keyName, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	valueName, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return ""
	}
	var key syscall.Handle
	if syscall.RegOpenKeyEx(root, keyName, 0, syscall.KEY_READ|wow6432, &key) != nil {
		return ""
	}
	defer syscall.RegCloseKey(key)
	var buf [1024]uint16
	var kind uint32
	size := uint32(unsafe.Sizeof(buf))
	err = syscall.RegQueryValueEx(key, valueName, nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size)
	if err != nil || kind != syscall.REG_SZ {
		return ""
	}
	return syscall.UTF16ToString(buf[:size/2])
}

// createEnvironment starts WebView2; done receives the environment. It is the
// runtime's own entry point, which WebView2Loader.dll calls.
func createEnvironment(found installation, dataDir string, options *envOptions, done *handler) error {
	dll, err := syscall.LoadDLL(found.dll) // stays loaded
	if err != nil {
		return err
	}
	proc, err := dll.FindProc("CreateWebViewEnvironmentWithOptionsInternal")
	if err != nil {
		return err
	}
	dir, err := syscall.UTF16PtrFromString(dataDir)
	if err != nil {
		return err
	}
	const checkRunningInstance = 1
	r, _, _ := proc.Call(checkRunningInstance, found.kind, uintptr(unsafe.Pointer(dir)),
		uintptr(unsafe.Pointer(options)), uintptr(unsafe.Pointer(done)))
	return hresult(r)
}
