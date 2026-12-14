package bfccli

import (
	"context"
	"testing"
)

// TestCommandHidesConsole covers AC-1: every bfc call, through Run and
// Stream, is built by command, which starts bfc without a console window.
func TestCommandHidesConsole(t *testing.T) {
	t.Parallel()
	cmd := command(context.Background(), `C:\bfc.exe`, `C:\repo`, "list", "--json")
	if cmd.Dir != `C:\repo` {
		t.Errorf("Dir = %q, want %q", cmd.Dir, `C:\repo`)
	}
	if cmd.SysProcAttr == nil {
		t.Fatal("SysProcAttr is nil, want HideWindow and CREATE_NO_WINDOW")
	}
	if !cmd.SysProcAttr.HideWindow {
		t.Error("SysProcAttr.HideWindow = false, want true")
	}
	if cmd.SysProcAttr.CreationFlags&0x08000000 == 0 {
		t.Errorf("SysProcAttr.CreationFlags = %#x, want CREATE_NO_WINDOW (0x08000000) set", cmd.SysProcAttr.CreationFlags)
	}
}
