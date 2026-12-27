package room

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// macOS gives these numbers to C only, so the reading asks the system's own
// commands, by their full paths.
func (r *Reading) read(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := output(ctx, "/usr/sbin/sysctl", "-n", "hw.memsize", "hw.logicalcpu")
	if err != nil {
		return err
	}
	if r.Installed, r.Processors, err = parseSysctl(out); err != nil {
		return err
	}
	// Two samples, one second apart, and no processes.
	if out, err = output(ctx, "/usr/bin/top", "-l", "2", "-s", "1", "-n", "0"); err != nil {
		return err
	}
	share, err := parseTop(out)
	if err != nil {
		return err
	}
	r.Idle = share * float64(r.Processors)
	if out, err = output(ctx, "/usr/bin/vm_stat"); err != nil {
		return err
	}
	r.Available, err = parseVMStat(out)
	return err
}

func output(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	// A decimal point, whatever the language of the computer.
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return string(out), nil
}
