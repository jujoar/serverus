package window

import (
	"errors"
	"fmt"
	"log/slog"
	"syscall"
	"unsafe"
)

// Method positions in the event arguments of WebView2.h.
const (
	messageSource, messageString          = 3, 5
	newWindowURI, newWindowHandled        = 3, 6
	navigatingURI, navigatingCancel       = 3, 8
	keyKind, keyCode, keyLParam, keyTaken = 3, 4, 5, 8
	failedKind                            = 3
)

func orMissing(what string, err error) error {
	if err == nil {
		err = errors.New("no object")
	}
	return fmt.Errorf("%s: %w", what, err)
}

// listen subscribes to what the window has to act on.
func (s *session) listen() error {
	return errors.Join(
		subscribe(s.view, viewAddMessage, iidMessage, s.onMessage),
		subscribe(s.view, viewAddOpen, iidNewWindow, s.onNewWindow),
		subscribe(s.view, viewAddNavigating, iidNavigation, s.onNavigating),
		subscribe(s.view, viewAddProcessFailed, iidProcessFailed, s.onProcessFailed),
		subscribe(s.ctl, ctlAddAccelerator, iidAccelerator, s.onKey),
	)
}

// onMessage serves the page's fullscreen and copy buttons, which the browser's
// own APIs would refuse for a gamepad press.
func (s *session) onMessage(_ uintptr, args *comObject) {
	if s.gone || !sameOrigin(s.app, args.text(messageSource)) {
		return
	}
	message := args.text(messageString)
	if reply, ok := copyRequest(message, s.copyText); ok {
		s.tell(reply)
		return
	}
	switch message {
	case msgToggle:
		s.setFullscreen(!s.fullscreen)
	case msgQuery:
		s.tellFullscreen()
	}
}

func (s *session) copyText(text string) error {
	err := setClipboard(s.hwnd, text)
	if err != nil {
		slog.Warn("could not copy for the window", "error", err)
	}
	return err
}

func (s *session) tellFullscreen() {
	msg := msgOff
	if s.fullscreen {
		msg = msgOn
	}
	s.tell(msg)
}

// tell sends the page a message.
func (s *session) tell(msg string) {
	if s.view == nil {
		return
	}
	if text, err := syscall.UTF16PtrFromString(msg); err == nil {
		_ = s.view.call(viewPostString, uintptr(unsafe.Pointer(text)))
	}
}

// onNewWindow hands links that ask for a new tab to the default browser.
func (s *session) onNewWindow(_ uintptr, args *comObject) {
	_ = args.call(newWindowHandled, 1)
	s.openOutside(args.text(newWindowURI))
}

func (s *session) onNavigating(_ uintptr, args *comObject) {
	target := args.text(navigatingURI)
	switch route(s.app, target) {
	case navExternal:
		s.openOutside(target)
		fallthrough
	case navBlock:
		_ = args.call(navigatingCancel, 1)
	}
}

func (s *session) openOutside(link string) {
	if open := s.host.opts.External; open != nil && isWeb(link) {
		open(link)
	}
}

// onKey makes F11 toggle fullscreen, as in a browser.
func (s *session) onKey(_ uintptr, args *comObject) {
	const keyDown, vkF11, wasDown = 0, 0x7A, 1 << 30
	var kind, key, lParam int32
	_ = args.call(keyKind, uintptr(unsafe.Pointer(&kind)))
	_ = args.call(keyCode, uintptr(unsafe.Pointer(&key)))
	if kind != keyDown || key != vkF11 {
		return
	}
	_ = args.call(keyTaken, 1)
	_ = args.call(keyLParam, uintptr(unsafe.Pointer(&lParam)))
	if lParam&wasDown == 0 { // not the repeat of a held key
		s.setFullscreen(!s.fullscreen)
	}
}

// onProcessFailed recovers from a crash of WebView2.
func (s *session) onProcessFailed(_ uintptr, args *comObject) {
	const browserExited, renderExited = 0, 1
	var kind int32
	if s.gone || args.call(failedKind, uintptr(unsafe.Pointer(&kind))) != nil {
		return
	}
	slog.Warn("a WebView2 process failed", "kind", kind)
	switch kind {
	case browserExited:
		s.thread.post(s.close) // opening it again starts a new one
	case renderExited:
		_ = s.view.call(viewReload)
	}
}
