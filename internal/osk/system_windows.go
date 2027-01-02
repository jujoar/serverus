//go:build windows

package osk

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	ole32               = syscall.NewLazyDLL("ole32.dll")
	coInitializeEx      = ole32.NewProc("CoInitializeEx")
	coUninitialize      = ole32.NewProc("CoUninitialize")
	coCreateInstance    = ole32.NewProc("CoCreateInstance")
	getForegroundWindow = syscall.NewLazyDLL("user32.dll").NewProc("GetForegroundWindow")
	shellExecute        = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
)

// The keyboard's COM classes (UIHostNoLaunch and FrameworkInputPane) and the
// interfaces used of them (ITipInvocation and IFrameworkInputPane).
var (
	clsidUIHost    = syscall.GUID{Data1: 0x4ce576fa, Data2: 0x83dc, Data3: 0x4f88, Data4: [8]byte{0x95, 0x1c, 0x9d, 0x07, 0x82, 0xb4, 0xe3, 0x76}}
	iidInvocation  = syscall.GUID{Data1: 0x37c994e7, Data2: 0x432b, Data3: 0x4834, Data4: [8]byte{0xa2, 0xf7, 0xdc, 0xe1, 0xf1, 0x3b, 0x83, 0x4b}}
	clsidInputPane = syscall.GUID{Data1: 0xd5120aa3, Data2: 0x46ba, Data3: 0x44c5, Data4: [8]byte{0x82, 0x2d, 0xca, 0x80, 0x92, 0xc1, 0xfc, 0x72}}
	iidInputPane   = syscall.GUID{Data1: 0x5752238b, Data2: 0x24f0, Data3: 0x495a, Data4: [8]byte{0x82, 0xf1, 0x2f, 0xd5, 0x93, 0x05, 0x67, 0x96}}
)

const (
	inprocServer  = 0x1
	inprocHandler = 0x2
	localServer   = 0x4

	methodRelease  = 2
	methodToggle   = 3 // ITipInvocation::Toggle
	methodLocation = 6 // IFrameworkInputPane::Location
)

// comObject is an interface pointer, whose methods are called by position.
type comObject struct{ vtbl *[8]uintptr }

// call invokes a method. The directive keeps Go values whose addresses are
// passed alive, and off the stack, which may move.
//
//go:uintptrescapes
func (o *comObject) call(method int, args ...uintptr) error {
	all := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	r, _, _ := syscall.SyscallN(o.vtbl[method], all...)
	return hresult(r)
}

func (o *comObject) release() { _ = o.call(methodRelease) }

func hresult(r uintptr) error {
	if int32(r) < 0 {
		return fmt.Errorf("HRESULT 0x%08X", uint32(r))
	}
	return nil
}

func create(class, iid *syscall.GUID, context uintptr) (*comObject, error) {
	var out *comObject
	r, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(class)), 0, context,
		uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	return out, hresult(r)
}

type windowsSystem struct{}

// Native is the keyboard of Windows.
func Native() System { return windowsSystem{} }

func (windowsSystem) Begin() (func(), error) {
	const apartmentThreaded = 0x2
	r, _, _ := coInitializeEx.Call(0, apartmentThreaded)
	if err := hresult(r); err != nil {
		return nil, err
	}
	return func() { _, _, _ = coUninitialize.Call() }, nil
}

// Visible is false also when Windows cannot say.
func (windowsSystem) Visible() bool {
	pane, err := create(&clsidInputPane, &iidInputPane, inprocServer)
	if err != nil {
		return false
	}
	defer pane.release()
	var r struct{ left, top, right, bottom int32 }
	err = pane.call(methodLocation, uintptr(unsafe.Pointer(&r)))
	return err == nil && r.right > r.left && r.bottom > r.top
}

func (windowsSystem) Toggle() error {
	tip, err := create(&clsidUIHost, &iidInvocation, inprocHandler|localServer)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNoHost, err)
	}
	defer tip.release()
	hwnd, _, _ := getForegroundWindow.Call()
	return tip.call(methodToggle, hwnd)
}

// Start runs TabTip.exe through the shell, without elevation: it asks for UI
// access, which CreateProcess refuses.
func (windowsSystem) Start() error {
	path := filepath.Join(os.Getenv("CommonProgramFiles"), "microsoft shared", "ink", "TabTip.exe")
	if !filepath.IsAbs(path) {
		return fmt.Errorf("no CommonProgramFiles folder")
	}
	if _, err := os.Stat(path); err != nil {
		return err
	}
	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	const showNormal = 1
	r, _, _ := shellExecute.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)), 0, 0, showNormal)
	if r <= 32 { // ShellExecute's way of failing
		return fmt.Errorf("start TabTip.exe: code %d", r)
	}
	return nil
}
