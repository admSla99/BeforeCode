package core

import (
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/oklog/ulid/v2"
)

// EventIDs hands out the ULIDs of one write: its Events and the reason
// Message written with them. Events are ordered by ULID only (ADR 0002
// section 4), so a new Event must sort after the plan's newest Event even
// when this clone's clock runs behind it (issue #130). The timestamp is the
// later of the wall clock and the newest Event's time plus 1 ms; the
// entropy is monotonic, so the IDs of one write increase. The Event's at
// field stays the wall clock time.
type EventIDs struct {
	ms      uint64
	entropy *ulid.MonotonicEntropy
}

// NewEventIDs returns the generator for one write at wall clock now, after
// newest, the ULID of the plan's newest Event (zero when it has none).
// entropy is the random source, crypto/rand.Reader outside tests.
func NewEventIDs(now time.Time, newest ulid.ULID, entropy io.Reader) *EventIDs {
	ms := ulid.Timestamp(now)
	if newest != (ulid.ULID{}) && newest.Time() >= ms {
		ms = newest.Time() + 1
	}
	return &EventIDs{ms: ms, entropy: ulid.Monotonic(entropy, 0)}
}

// Next returns the next ULID of the write, later than every earlier one.
func (g *EventIDs) Next() ulid.ULID {
	return ulid.MustNew(g.ms, g.entropy)
}

// CheckCounted returns an error when the Event ours, just written to the
// plan with Short ID shortID, does not count: derivation over events (the
// plan's Events after the write) and planBlob skips it, or it is not among
// them. The Event stays in the ref, which is append-only; the error points
// to bfc doctor, which lists skipped Events (ADR 0023).
func CheckCounted(shortID string, events []Event, planBlob string, ours ulid.ULID) error {
	i := slices.IndexFunc(events, func(e Event) bool { return e.ID == ours })
	if i < 0 {
		return fmt.Errorf("the Event %s of %s was written but is not among its Events; run bfc doctor", ours, shortID)
	}
	e := events[i]
	if slices.Contains(SkippedEvents(e.Plan, events, planBlob), ours) {
		return fmt.Errorf("the %s Event of %s was written but does not count; run bfc doctor", e.Type, shortID)
	}
	return nil
}
