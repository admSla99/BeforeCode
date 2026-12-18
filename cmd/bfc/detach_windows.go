//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// Process creation flags. The runner gets a hidden console of its own, not
// DETACHED_PROCESS: a process without a console makes each console program
// it starts (git, claude) open a console window of its own.
const (
	createNewProcessGroup = 0x00000200
	createNoWindow        = 0x08000000
)

// detach starts the runner apart from the console of the caller, so that
// closing that console does not end it.
func detach(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup | createNoWindow}
}
