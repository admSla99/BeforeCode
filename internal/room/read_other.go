//go:build !linux && !darwin && !windows

package room

import (
	"context"
	"fmt"
	"runtime"
)

func (r *Reading) read(context.Context) error {
	return fmt.Errorf("not supported on %s", runtime.GOOS)
}
