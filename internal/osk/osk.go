// Package osk shows the on-screen keyboard of the computer Serverus runs on,
// for a gamepad, which Windows does not open it for by itself.
package osk

import (
	"errors"
	"log/slog"
	"runtime"
	"sync"
	"time"
)

// ErrNoHost is what Toggle fails with while Windows runs no keyboard program.
var ErrNoHost = errors.New("the touch keyboard is not running")

// System is what the operating system does for the keyboard. Its methods are all
// called on one locked thread; tests replace it.
type System interface {
	Begin() (end func(), err error) // readies the calling thread
	Visible() bool                  // whether the keyboard is on the screen
	Toggle() error                  // shows it if hidden, hides it if shown
	Start() error                   // starts the program behind it
}

const (
	debounce = 400 * time.Millisecond
	// A program just started takes a moment to be ready: about 300ms was
	// measured on Windows 11, and a slower handheld gets more.
	hostPoll  = 100 * time.Millisecond
	hostTries = 15
)

// Keyboard shows the on-screen keyboard.
type Keyboard struct {
	system System
	logger *slog.Logger
	sleep  func(time.Duration)

	mu      sync.Mutex
	last    time.Time
	busy    bool
	running sync.WaitGroup
}

// New returns the keyboard of system. With a nil system, Show does nothing.
func New(system System, logger *slog.Logger) *Keyboard {
	return &Keyboard{system: system, logger: logger, sleep: time.Sleep}
}

// Show brings the keyboard up without waiting for it. A call within 400ms of the
// last one, or while one is still at work, is dropped.
func (k *Keyboard) Show() {
	if k.system == nil {
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.busy || time.Since(k.last) < debounce {
		return
	}
	k.busy, k.last = true, time.Now()
	k.running.Add(1)
	go k.run()
}

// Wait returns once what Show started is done.
func (k *Keyboard) Wait() { k.running.Wait() }

func (k *Keyboard) run() {
	defer k.running.Done()
	defer func() {
		k.mu.Lock()
		defer k.mu.Unlock()
		k.busy = false
	}()
	// COM is set up for a thread, not for a goroutine.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := k.show(); err != nil {
		k.logger.Warn("on-screen keyboard", "err", err)
	}
}

func (k *Keyboard) show() error {
	end, err := k.system.Begin()
	if err != nil {
		return err
	}
	defer end()
	// Toggle would close a keyboard that is up.
	if k.system.Visible() {
		return nil
	}
	err = k.system.Toggle()
	if !errors.Is(err, ErrNoHost) {
		return err
	}
	if err := k.system.Start(); err != nil {
		return err
	}
	for range hostTries {
		k.sleep(hostPoll)
		if k.system.Visible() { // it may show itself as it starts
			return nil
		}
		if err = k.system.Toggle(); !errors.Is(err, ErrNoHost) {
			break
		}
	}
	return err
}
