package room

import (
	"context"
	"fmt"
	"syscall"
	"unsafe"
)

var (
	kernel32                    = syscall.NewLazyDLL("kernel32.dll")
	procGetSystemTimes          = kernel32.NewProc("GetSystemTimes")
	procGlobalMemoryStatusEx    = kernel32.NewProc("GlobalMemoryStatusEx")
	procGetActiveProcessorCount = kernel32.NewProc("GetActiveProcessorCount")
)

// allProcessorGroups is ALL_PROCESSOR_GROUPS of winnt.h.
const allProcessorGroups = 0xffff

// memoryStatusEx is MEMORYSTATUSEX of sysinfoapi.h.
type memoryStatusEx struct {
	length               uint32
	memoryLoad           uint32
	totalPhys            uint64
	availPhys            uint64
	totalPageFile        uint64
	availPageFile        uint64
	totalVirtual         uint64
	availVirtual         uint64
	availExtendedVirtual uint64
}

func (r *Reading) read(ctx context.Context) error {
	var err error
	if r.Idle, r.Processors, err = watch(ctx, systemTimes); err != nil {
		return err
	}
	m := memoryStatusEx{}
	m.length = uint32(unsafe.Sizeof(m))
	if ok, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m))); ok == 0 {
		return fmt.Errorf("GlobalMemoryStatusEx: %w", err)
	}
	r.Available, r.Installed = m.availPhys, m.totalPhys
	return nil
}

func systemTimes() (ticks, int, error) {
	var idle, kernel, user syscall.Filetime
	ok, _, err := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if ok == 0 {
		return ticks{}, 0, fmt.Errorf("GetSystemTimes: %w", err)
	}
	n, _, err := procGetActiveProcessorCount.Call(allProcessorGroups)
	if n == 0 {
		return ticks{}, 0, fmt.Errorf("GetActiveProcessorCount: %w", err)
	}
	// The kernel's time includes the idle time.
	return ticks{idle: units(idle), total: units(kernel) + units(user)}, int(n), nil
}

func units(t syscall.Filetime) uint64 {
	return uint64(t.HighDateTime)<<32 | uint64(t.LowDateTime)
}
