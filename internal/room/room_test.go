package room

import (
	"context"
	"math"
	"testing"
	"time"
)

const gib = 1 << 30

// AC-1: a reading on this system gives plausible values.
func TestAC1ReadThisComputer(t *testing.T) {
	t.Parallel()
	before := time.Now()
	r, err := Read(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d logical processors, %.2f idle, %.2f of %.2f GiB available: room for %d",
		r.Processors, r.Idle, float64(r.Available)/gib, float64(r.Installed)/gib, r.Fits())
	if r.Processors < 1 || r.Processors > 4096 || r.Idle < 0 || r.Idle > float64(r.Processors) {
		t.Errorf("%v of %d logical processors idle", r.Idle, r.Processors)
	}
	if r.Installed < gib/2 || r.Installed > 1<<50 || r.Available < 16<<20 || r.Available > r.Installed {
		t.Errorf("%d of %d bytes available", r.Available, r.Installed)
	}
	if r.Began.Before(before) || time.Since(r.Began) < 900*time.Millisecond {
		t.Errorf("the window began at %v, the call at %v", r.Began, before)
	}
}

// AC-1: a reading that fails is told as such.
func TestAC1ReadFails(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if r, err := Read(ctx); err == nil {
		t.Errorf("a cancelled reading gave %+v", r)
	}
	good := Reading{Idle: 1, Processors: 2, Available: gib, Installed: 4 * gib}
	if err := good.check(); err != nil {
		t.Errorf("good reading: %v", err)
	}
	for name, change := range map[string]func(*Reading){
		"no processors":     func(r *Reading) { r.Processors, r.Idle = 0, 0 },
		"more idle than is": func(r *Reading) { r.Idle = 2.5 },
		"negative idle":     func(r *Reading) { r.Idle = -1 },
		"idle no number":    func(r *Reading) { r.Idle = math.NaN() },
		"no memory":         func(r *Reading) { r.Installed, r.Available = 0, 0 },
		"more than is":      func(r *Reading) { r.Available = 5 * gib },
	} {
		r := good
		change(&r)
		if r.check() == nil {
			t.Errorf("%s: no error for %+v", name, r)
		}
	}
}

// AC-2: the room by processors and by memory, whichever is less.
func TestAC2Fits(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name                 string
		idle                 float64
		available, installed float64 // GiB
		want                 int
	}{
		{"processors decide", 5, 100, 128, 8},
		{"just under a whole one", 3.124, 100, 128, 4},
		{"exactly a whole one", 3.125, 100, 128, 5},
		{"memory decides, a tenth stays free", 16, 13.2, 32, 5},
		{"just under, by memory", 16, 13.1, 32, 4},
		{"memory decides, 512 MiB stay free", 16, 2.5, 4, 1},
		{"just under 512 MiB", 16, 2.4, 4, 0},
		{"one idle processor", 1, 100, 128, 1},
		{"no idle processor", 0, 100, 128, 0},
		{"less memory than stays free", 16, 0.4, 4, 0},
	} {
		r := Reading{Idle: tt.idle, Processors: 16,
			Available: uint64(math.Ceil(tt.available * gib)), Installed: uint64(tt.installed * gib)}
		if got := r.Fits(); got != tt.want {
			t.Errorf("%s: %d fit, want %d", tt.name, got, tt.want)
		}
	}
}

func TestParseLinux(t *testing.T) {
	t.Parallel()
	// The guest time (the last two) is in the user time already.
	a, n, err := parseStat("cpu  100 0 50 800 50 0 0 0 40 0\ncpu0 50 0 25 400 25 0 0 0 20 0\ncpu1 50 0 25 400 25 0 0 0 20 0\nintr 1 2\n")
	if err != nil || n != 2 || a != (ticks{idle: 850, total: 1000}) {
		t.Fatalf("got %+v, %d processors, %v", a, n, err)
	}
	idle, err := idleBetween(a, ticks{idle: 1000, total: 1200}, n)
	if err != nil || idle != 1.5 {
		t.Errorf("idle %v, %v, want 1.5", idle, err)
	}
	for _, b := range []ticks{a, {idle: 800, total: 1200}, {idle: 1100, total: 1200}} {
		if v, err := idleBetween(a, b, n); err == nil {
			t.Errorf("%+v then %+v: %v, want an error", a, b, v)
		}
	}
	for _, s := range []string{"", "cpu 1 2\ncpu0 1 2\n", "cpu 1 2 3 x\ncpu0 1\n", "cpu 1 2 3 4\n"} {
		if _, _, err := parseStat(s); err == nil {
			t.Errorf("%q: no error", s)
		}
	}
	available, installed, err := parseMeminfo("MemTotal:  4096 kB\nMemFree: 1 kB\nMemAvailable:   1024 kB\n")
	if err != nil || available != 1<<20 || installed != 4<<20 {
		t.Errorf("%d of %d, %v", available, installed, err)
	}
	for _, s := range []string{"", "MemTotal: 4096 kB\nMemFree: 1 kB\n", "MemTotal: x kB\nMemAvailable: 1 kB\n"} {
		if _, _, err := parseMeminfo(s); err == nil {
			t.Errorf("%q: no error", s)
		}
	}
}

func TestParseMacOS(t *testing.T) {
	t.Parallel()
	top := "CPU usage: 9.0% user, 1.0% sys, 90.0% idle \n\nCPU usage: 3.33% user, 21.67% sys, 75.0% idle \n"
	if share, err := parseTop(top); err != nil || share != 0.75 {
		t.Errorf("idle share %v, %v, want 0.75", share, err)
	}
	if share, err := parseTop("CPU usage: 9.0% user, 1.0% sys, 90.0% idle \n"); err == nil {
		t.Errorf("one sample gave %v", share)
	}
	const vm = "Mach Virtual Memory Statistics: (page size of 16384 bytes)\nPages free:      10.\nPages active:    99.\nPages inactive:  20.\nPages speculative: 2.\nPages wired down: 7.\n"
	if got, err := parseVMStat(vm); err != nil || got != 32*16384 {
		t.Errorf("available %d, %v, want %d", got, err, 32*16384)
	}
	for _, s := range []string{"", vm[:80], "Pages free: 10.\n"} {
		if got, err := parseVMStat(s); err == nil {
			t.Errorf("%q gave %d", s, got)
		}
	}
	installed, n, err := parseSysctl("17179869184\n10\n")
	if err != nil || installed != 16*gib || n != 10 {
		t.Errorf("%d bytes, %d processors, %v", installed, n, err)
	}
	if _, _, err := parseSysctl("17179869184\n"); err == nil {
		t.Error("one number of sysctl: no error")
	}
}
