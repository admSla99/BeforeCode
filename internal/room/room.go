// Package room reads how much of the computer is free and says how many
// Crewmates fit there (ADR 0061). It reads the whole computer, not the
// share of one process, and needs no cgo.
package room

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	// Processors is what one Crewmate needs of the logical processors.
	Processors = 0.5
	// Memory is what one Crewmate needs of the memory, in bytes.
	Memory = 2 << 30

	// usableIdle is the share of the idle processors that Crewmates may take.
	usableIdle = 0.8
	// minReserve is the least memory that stays free, in bytes; a larger
	// computer keeps a tenth of what is installed.
	minReserve = 512 << 20

	// window is how long the processors are watched for one Reading.
	window = time.Second
)

// Reading is what of the computer was free in one short window.
type Reading struct {
	// Began is when the window began: a Crewmate that started later is not
	// in the Reading.
	Began time.Time `json:"began"`
	// Idle is how many logical processors had nothing to do, on average.
	Idle float64 `json:"idle"`
	// Processors is how many logical processors there are.
	Processors int `json:"processors"`
	// Available and Installed are the memory in bytes.
	Available uint64 `json:"available"`
	Installed uint64 `json:"installed"`
}

// Read watches the computer for about one second. A reading that fails, or
// that no computer can have, is an error, never a zero or a guess.
func Read(ctx context.Context) (Reading, error) {
	r := Reading{Began: time.Now()}
	if err := r.read(ctx); err != nil {
		return Reading{}, fmt.Errorf("reading the room on this computer: %w", err)
	}
	if err := r.check(); err != nil {
		return Reading{}, fmt.Errorf("reading the room on this computer: %w", err)
	}
	return r, nil
}

// check refuses a reading that cannot be true.
func (r Reading) check() error {
	switch {
	case r.Processors < 1:
		return errors.New("no logical processors were found")
	case !(r.Idle >= 0 && r.Idle <= float64(r.Processors)):
		return fmt.Errorf("%v of %d logical processors are said to be idle", r.Idle, r.Processors)
	case r.Installed == 0:
		return errors.New("no installed memory was found")
	case r.Available > r.Installed:
		return fmt.Errorf("%d bytes of memory are said to be available, of %d installed", r.Available, r.Installed)
	}
	return nil
}

// Fits is how many Crewmates more the computer can carry by this Reading.
// Those that started after it began are not in it: the caller takes them off.
func (r Reading) Fits() int {
	// The small addition keeps an exact fit from being lost to rounding.
	processors := int(r.Idle*usableIdle/Processors + 1e-9)
	reserve := max(minReserve, r.Installed/10)
	if r.Available <= reserve {
		return 0
	}
	return min(processors, int((r.Available-reserve)/Memory))
}

// ticks is the time of all processors together since the computer started,
// in any unit.
type ticks struct{ idle, total uint64 }

// idleBetween is how many of n processors were idle between two ticks.
func idleBetween(a, b ticks, n int) (float64, error) {
	if b.total <= a.total || b.idle < a.idle || b.idle-a.idle > b.total-a.total {
		return 0, fmt.Errorf("the times of the processors do not add up: %+v, then %+v", a, b)
	}
	return float64(b.idle-a.idle) / float64(b.total-a.total) * float64(n), nil
}

// watch reads the processors at both ends of the window.
func watch(ctx context.Context, read func() (ticks, int, error)) (idle float64, n int, err error) {
	a, _, err := read()
	if err != nil {
		return 0, 0, err
	}
	select {
	case <-ctx.Done():
		return 0, 0, ctx.Err()
	case <-time.After(window):
	}
	b, n, err := read()
	if err != nil {
		return 0, 0, err
	}
	idle, err = idleBetween(a, b, n)
	return idle, n, err
}
