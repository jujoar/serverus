package server

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// noConsole keeps a console program from opening a terminal window: Serverus is
// built without a console, so Windows would give each child its own. Windows the
// child creates itself, such as the folder picker, still show.
func noConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
}
