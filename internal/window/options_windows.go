package window

import (
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// envOptions implements ICoreWebView2EnvironmentOptions, which carries the
// browser's command-line switches.
type envOptions struct {
	vtbl           *[11]uintptr // first, where COM reads it
	args, language *uint16
	version        *uint16 // the runtime the caller was made for
}

// Song previews started with a gamepad, which browsers do not count as input.
const autoplay = "--autoplay-policy=no-user-gesture-required"

var shStrDup = syscall.NewLazyDLL("shlwapi.dll").NewProc("SHStrDupW")

// newEnvOptions adds the switches of the variable Microsoft's loader reads,
// which is also how a debugger attaches.
func newEnvOptions(version string) (*envOptions, error) {
	args := strings.TrimSpace(autoplay + " " + os.Getenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS"))
	o := &envOptions{vtbl: &optionsVtbl}
	var err error
	for _, field := range []struct {
		to   **uint16
		text string
	}{{&o.args, args}, {&o.language, ""}, {&o.version, version}} {
		if *field.to, err = syscall.UTF16PtrFromString(field.text); err != nil {
			return nil, err
		}
	}
	return o, nil
}

// give hands out a copy of text, which the caller frees.
func give(text *uint16, out *uintptr) uintptr {
	r, _, _ := shStrDup.Call(uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(out)))
	return r
}

// The object lives as long as its window, so it keeps no reference count.
var (
	oneRef      = syscall.NewCallback(func(*envOptions) uintptr { return 1 })
	ignorePut   = syscall.NewCallback(func(*envOptions, uintptr) uintptr { return sOK })
	optionsVtbl = [11]uintptr{
		syscall.NewCallback(func(this *envOptions, iid *syscall.GUID, out *uintptr) uintptr {
			if *iid != iidEnvironmentOptions && *iid != iidUnknown {
				*out = 0
				return eNoInterface
			}
			*out = uintptr(unsafe.Pointer(this))
			return sOK
		}),
		oneRef, oneRef,
		syscall.NewCallback(func(this *envOptions, out *uintptr) uintptr { return give(this.args, out) }),
		ignorePut,
		syscall.NewCallback(func(this *envOptions, out *uintptr) uintptr { return give(this.language, out) }),
		ignorePut,
		syscall.NewCallback(func(this *envOptions, out *uintptr) uintptr { return give(this.version, out) }),
		ignorePut,
		syscall.NewCallback(func(_ *envOptions, out *int32) uintptr { *out = 0; return sOK }),
		ignorePut,
	}
)
