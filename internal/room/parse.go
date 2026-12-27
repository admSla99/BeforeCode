package room

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// What Linux and macOS print is parsed here, on every system, so that each
// can be tested everywhere.

// parseStat reads /proc/stat: the ticks of all processors, and how many
// there are.
func parseStat(s string) (ticks, int, error) {
	var t ticks
	found, n := false, 0
	for line := range strings.Lines(s) {
		f := strings.Fields(line)
		if len(f) == 0 || !strings.HasPrefix(f[0], "cpu") {
			continue
		}
		if f[0] != "cpu" {
			n++
			continue
		}
		if len(f) < 5 {
			return ticks{}, 0, fmt.Errorf("/proc/stat has a short line %q", strings.TrimSpace(line))
		}
		found = true
		// user nice system idle iowait irq softirq steal; guest and
		// guest_nice, which follow, are in user and nice already.
		for i, v := range f[1:min(len(f), 9)] {
			u, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				return ticks{}, 0, fmt.Errorf("/proc/stat: %w", err)
			}
			t.total += u
			if i == 3 || i == 4 {
				t.idle += u
			}
		}
	}
	if !found || n == 0 {
		return ticks{}, 0, fmt.Errorf("/proc/stat names no processors")
	}
	return t, n, nil
}

// parseMeminfo reads /proc/meminfo.
func parseMeminfo(s string) (available, installed uint64, err error) {
	if installed, err = meminfoField(s, "MemTotal"); err != nil {
		return 0, 0, err
	}
	available, err = meminfoField(s, "MemAvailable")
	return available, installed, err
}

func meminfoField(s, name string) (uint64, error) {
	for line := range strings.Lines(s) {
		v, ok := strings.CutPrefix(line, name+":")
		if !ok {
			continue
		}
		f := strings.Fields(v)
		if len(f) != 2 || f[1] != "kB" {
			return 0, fmt.Errorf("/proc/meminfo has %q", strings.TrimSpace(line))
		}
		kb, err := strconv.ParseUint(f[0], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("/proc/meminfo: %w", err)
		}
		return kb << 10, nil
	}
	return 0, fmt.Errorf("/proc/meminfo has no %s", name)
}

var topIdle = regexp.MustCompile(`(?m)^CPU usage:.*?([0-9]+(?:\.[0-9]+)?)% idle`)

// parseTop reads the share of idle time from `top -l 2`. The first sample is
// an average since the start of the computer, so it must have a second one.
func parseTop(s string) (float64, error) {
	m := topIdle.FindAllStringSubmatch(s, -1)
	if len(m) < 2 {
		return 0, fmt.Errorf("top printed %d samples of the processors, not 2", len(m))
	}
	percent, err := strconv.ParseFloat(m[len(m)-1][1], 64)
	return percent / 100, err
}

var vmPageSize = regexp.MustCompile(`page size of ([0-9]+) bytes`)

// parseVMStat reads the available memory from `vm_stat`: what is free, and
// what macOS gives away before it swaps.
func parseVMStat(s string) (uint64, error) {
	m := vmPageSize.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("vm_stat names no page size")
	}
	size, err := strconv.ParseUint(m[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("vm_stat: %w", err)
	}
	var pages uint64
	for _, name := range []string{"Pages free", "Pages inactive", "Pages speculative"} {
		n, err := vmStatField(s, name)
		if err != nil {
			return 0, err
		}
		pages += n
	}
	return pages * size, nil
}

func vmStatField(s, name string) (uint64, error) {
	for line := range strings.Lines(s) {
		if v, ok := strings.CutPrefix(line, name+":"); ok {
			n, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(v), "."), 10, 64)
			if err != nil {
				return 0, fmt.Errorf("vm_stat: %w", err)
			}
			return n, nil
		}
	}
	return 0, fmt.Errorf("vm_stat has no %q", name)
}

// parseSysctl reads `sysctl -n hw.memsize hw.logicalcpu`.
func parseSysctl(s string) (installed uint64, processors int, err error) {
	f := strings.Fields(s)
	if len(f) != 2 {
		return 0, 0, fmt.Errorf("sysctl printed %q", s)
	}
	if installed, err = strconv.ParseUint(f[0], 10, 64); err != nil {
		return 0, 0, fmt.Errorf("sysctl: %w", err)
	}
	if processors, err = strconv.Atoi(f[1]); err != nil {
		return 0, 0, fmt.Errorf("sysctl: %w", err)
	}
	return installed, processors, nil
}
