package window

import (
	"log/slog"
	"syscall"
	"unsafe"
)

// Method positions in the vtables of WebView2.h.
const (
	envCreateController = 3

	ctlPutVisible, ctlPutBounds, ctlMoveFocus  = 4, 6, 12
	ctlAddAccelerator, ctlMoved, ctlClose      = 19, 23, 24
	ctlGetWebView, ctlPutBackground            = 25, 27
	viewGetSettings, viewNavigate              = 3, 5
	viewAddNavigating, viewAddProcessFailed    = 7, 25
	viewAddScript, viewReload, viewPostString  = 27, 31, 33
	viewAddMessage, viewProcessID, viewAddOpen = 34, 37, 44

	putStatusBar, putDevTools, putHostObjects = 10, 12, 16
)

// start creates the environment; the rest follows in its callbacks.
func (s *session) start(found installation) (err error) {
	if s.options, err = newEnvOptions(found.version); err != nil {
		return err
	}
	done := newHandler(iidEnvironmentDone, func(result uintptr, env *comObject) {
		if s.gone {
			return
		}
		if err := hresult(result); err != nil || env == nil {
			s.fail(orMissing("create the WebView2 environment", err))
			return
		}
		env.addRef()
		s.env = env
		s.createController()
	})
	defer done.release()
	return createEnvironment(found, s.host.opts.DataDir, s.options, done)
}

func (s *session) createController() {
	done := newHandler(iidControllerDone, func(result uintptr, ctl *comObject) {
		if s.gone {
			if ctl != nil {
				_ = ctl.call(ctlClose) // or its browser would stay
			}
			return
		}
		if err := hresult(result); err != nil || ctl == nil {
			s.fail(orMissing("create the WebView2 window", err))
			return
		}
		ctl.addRef()
		s.ctl = ctl
		if err := s.setUp(); err != nil {
			s.fail(err)
		}
	})
	defer done.release()
	if err := s.env.call(envCreateController, s.hwnd, uintptr(unsafe.Pointer(done))); err != nil {
		s.fail(err)
	}
}

// setUp configures the new WebView2, then loads the app.
func (s *session) setUp() error {
	if err := s.ctl.call(ctlGetWebView, uintptr(unsafe.Pointer(&s.view))); err != nil {
		return err
	}
	var settings *comObject
	if err := s.view.call(viewGetSettings, uintptr(unsafe.Pointer(&settings))); err != nil {
		return err
	}
	for _, off := range []int{putStatusBar, putDevTools, putHostObjects} {
		_ = settings.call(off, 0)
	}
	settings.release()
	// The canvas of the default theme, so that loading does not flash white.
	if ctl2 := s.ctl.query(&iidController2); ctl2 != nil {
		const opaqueCanvas = 0x100d0bff // COREWEBVIEW2_COLOR {A, R, G, B}
		_ = ctl2.call(ctlPutBackground, opaqueCanvas)
		ctl2.release()
	}
	_ = s.view.call(viewProcessID, uintptr(unsafe.Pointer(&s.thread.browser)))
	if err := s.listen(); err != nil {
		return err
	}
	s.resize()
	s.focus()
	return s.load()
}

// load adds the page script and navigates once it is in place.
func (s *session) load() error {
	script, err := syscall.UTF16PtrFromString(pageScript)
	if err != nil {
		return err
	}
	done := newHandler(iidScriptDone, func(uintptr, *comObject) {
		if s.gone {
			return
		}
		killTimer.Call(s.hwnd, startTimer)
		s.navigate()
		slog.Info("opened the window", "url", s.url, "webview2", s.version)
	})
	defer done.release()
	return s.view.call(viewAddScript, uintptr(unsafe.Pointer(script)), uintptr(unsafe.Pointer(done)))
}

func (s *session) navigate() {
	if s.view == nil {
		return // load follows
	}
	url, err := syscall.UTF16PtrFromString(s.url)
	if err == nil {
		err = s.view.call(viewNavigate, uintptr(unsafe.Pointer(url)))
	}
	if err != nil {
		slog.Warn("could not load the app in the window", "url", s.url, "err", err)
	}
}
