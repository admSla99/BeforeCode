//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// detach puts the runner in a session of its own, so that closing the
// terminal that started it does not end it.
func detach(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
