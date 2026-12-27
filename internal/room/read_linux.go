package room

import (
	"context"
	"os"
)

func (r *Reading) read(ctx context.Context) error {
	var err error
	r.Idle, r.Processors, err = watch(ctx, func() (ticks, int, error) {
		data, err := os.ReadFile("/proc/stat")
		if err != nil {
			return ticks{}, 0, err
		}
		return parseStat(string(data))
	})
	if err != nil {
		return err
	}
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return err
	}
	r.Available, r.Installed, err = parseMeminfo(string(data))
	return err
}
