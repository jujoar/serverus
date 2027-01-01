package window

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"
)

// The little of COM that WebView2 needs: calling its objects, and implementing
// the callback objects it calls.

var (
	ole32         = syscall.NewLazyDLL("ole32.dll")
	coInitialize  = ole32.NewProc("CoInitializeEx")
	coUninit      = ole32.NewProc("CoUninitialize")
	coTaskMemFree = ole32.NewProc("CoTaskMemFree")
)

const (
	sOK          = 0
	eNoInterface = 0x80004002
)

func hresult(r uintptr) error {
	if int32(r) < 0 {
		return fmt.Errorf("HRESULT 0x%08X", uint32(r))
	}
	return nil
}

// comObject is an interface pointer. Methods are called by their position in
// the vtable, as WebView2.h declares them.
type comObject struct{ vtbl *[64]uintptr }

// call invokes a method. The directive keeps Go values whose addresses are
// passed alive, and off the stack, which may move.
//
//go:uintptrescapes
func (o *comObject) call(method int, args ...uintptr) error {
	all := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	r, _, _ := syscall.SyscallN(o.vtbl[method], all...)
	return hresult(r)
}

func (o *comObject) addRef()  { _ = o.call(1) }
func (o *comObject) release() { _ = o.call(2) }

// query returns another interface of the object, or nil; release it after use.
func (o *comObject) query(iid *syscall.GUID) *comObject {
	var out *comObject
	if o.call(0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out))) != nil {
		return nil
	}
	return out
}

// text reads a string property, whose copy the caller frees.
func (o *comObject) text(method int) string {
	var p *uint16
	if o.call(method, uintptr(unsafe.Pointer(&p))) != nil || p == nil {
		return ""
	}
	defer coTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), n*2)) != 0 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}

// handler is a COM callback object. Every handler WebView2 takes has a single
// Invoke with two arguments, so one vtable serves them all.
type handler struct {
	vtbl   *[4]uintptr // first, where COM reads it
	refs   int32       // guarded by handlers
	iid    syscall.GUID
	invoke func(first uintptr, second *comObject)
}

// handlers keeps the objects WebView2 holds from being collected.
var handlers = struct {
	sync.Mutex
	live map[*handler]struct{}
}{live: map[*handler]struct{}{}}

var handlerVtbl = [4]uintptr{
	syscall.NewCallback(func(this *handler, iid *syscall.GUID, out *uintptr) uintptr {
		if *iid != this.iid && *iid != iidUnknown {
			*out = 0
			return eNoInterface
		}
		*out = uintptr(unsafe.Pointer(this))
		this.count(1)
		return sOK
	}),
	syscall.NewCallback(func(this *handler) uintptr { return this.count(1) }),
	syscall.NewCallback(func(this *handler) uintptr { return this.count(-1) }),
	syscall.NewCallback(func(this *handler, first uintptr, second *comObject) uintptr {
		this.invoke(first, second)
		return sOK
	}),
}

// newHandler returns a handler holding one reference, which the caller releases
// once WebView2 has taken its own.
func newHandler(iid syscall.GUID, invoke func(uintptr, *comObject)) *handler {
	h := &handler{vtbl: &handlerVtbl, refs: 1, iid: iid, invoke: invoke}
	handlers.Lock()
	defer handlers.Unlock()
	handlers.live[h] = struct{}{}
	return h
}

func (h *handler) count(step int32) uintptr {
	handlers.Lock()
	defer handlers.Unlock()
	h.refs += step
	if h.refs <= 0 {
		delete(handlers.live, h)
	}
	return uintptr(h.refs)
}

func (h *handler) release() { h.count(-1) }

// subscribe passes invoke to a method that registers a handler, such as an add_
// event, whose token is not kept: the object goes away with its events.
func subscribe(o *comObject, method int, iid syscall.GUID, invoke func(uintptr, *comObject)) error {
	h := newHandler(iid, invoke)
	defer h.release()
	var token int64
	return o.call(method, uintptr(unsafe.Pointer(h)), uintptr(unsafe.Pointer(&token)))
}
