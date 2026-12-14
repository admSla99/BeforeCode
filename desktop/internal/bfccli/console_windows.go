package bfccli

import (
	"os/exec"
	"syscall"
)

// createNoWindow is CREATE_NO_WINDOW: the new process runs in a console
// that has no window. Defined here to need no golang.org/x/sys.
const createNoWindow = 0x08000000

// hideConsole starts bfc without a console window. The release app is a
// GUI binary (-H windowsgui) without a console, so Windows would give each
// bfc.exe it starts a console window of its own.
func hideConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
