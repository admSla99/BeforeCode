//go:build !windows

package bfccli

import "os/exec"

// hideConsole does nothing outside Windows: there a program started from a
// GUI app opens no console window.
func hideConsole(*exec.Cmd) {}
