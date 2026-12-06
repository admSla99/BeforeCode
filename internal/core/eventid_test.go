package core_test

import (
	"crypto/rand"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

var wallClock = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

// newestAt is a ULID of the plan's newest Event at time t.
func newestAt(t time.Time) ulid.ULID {
	return ulid.MustNew(ulid.Timestamp(t), rand.Reader)
}

// AC-3: a wall clock ahead of the newest Event gives its own time.
func TestEventIDsUseTheWallClockWhenItIsAheadOfTheNewestEvent(t *testing.T) {
	t.Parallel()
	newest := newestAt(wallClock.Add(-time.Minute))

	id := core.NewEventIDs(wallClock, newest, rand.Reader).Next()

	if got, want := id.Time(), ulid.Timestamp(wallClock); got != want {
		t.Errorf("ID time = %d, want the wall clock %d", got, want)
	}
}

// AC-1: a wall clock behind the newest Event gives an ID 1 ms after it.
func TestEventIDsFollowTheNewestEventWhenTheWallClockIsBehind(t *testing.T) {
	t.Parallel()
	newest := newestAt(wallClock.Add(time.Minute))

	id := core.NewEventIDs(wallClock, newest, rand.Reader).Next()

	if got, want := id.Time(), newest.Time()+1; got != want {
		t.Errorf("ID time = %d, want newest + 1 ms = %d", got, want)
	}
	if id.Compare(newest) <= 0 {
		t.Errorf("ID %s is not later than the newest Event %s", id, newest)
	}
}

// A newest Event in the same millisecond as the wall clock: its random
// part could be larger than a new one, so the ID moves 1 ms on.
func TestEventIDsMoveOnWhenTheWallClockEqualsTheNewestEvent(t *testing.T) {
	t.Parallel()
	newest := ulid.MustParseStrict(ulid.MustNew(ulid.Timestamp(wallClock), rand.Reader).String()[:10] + "ZZZZZZZZZZZZZZZZ")

	id := core.NewEventIDs(wallClock, newest, rand.Reader).Next()

	if got, want := id.Time(), newest.Time()+1; got != want {
		t.Errorf("ID time = %d, want newest + 1 ms = %d", got, want)
	}
	if id.Compare(newest) <= 0 {
		t.Errorf("ID %s is not later than the newest Event %s", id, newest)
	}
}

func TestEventIDsWithoutEventsUseTheWallClock(t *testing.T) {
	t.Parallel()

	id := core.NewEventIDs(wallClock, ulid.ULID{}, rand.Reader).Next()

	if got, want := id.Time(), ulid.Timestamp(wallClock); got != want {
		t.Errorf("ID time = %d, want the wall clock %d", got, want)
	}
}

// AC-4: several IDs of one write (a reason Message, then its Event) come
// out in increasing order, all later than the newest Event.
func TestEventIDsOfOneWriteIncrease(t *testing.T) {
	t.Parallel()
	for name, newest := range map[string]ulid.ULID{
		"clock ahead":  newestAt(wallClock.Add(-time.Minute)),
		"clock behind": newestAt(wallClock.Add(time.Minute)),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ids := core.NewEventIDs(wallClock, newest, rand.Reader)
			prev := newest
			for range 5 {
				id := ids.Next()
				if id.Compare(prev) <= 0 {
					t.Fatalf("ID %s is not later than %s", id, prev)
				}
				prev = id
			}
		})
	}
}

// skewPlan is the plan of the CheckCounted tests.
var skewPlan = ulid.MustParseStrict("01JD3K8Q2W5V7X9Y0Z1A2B3C4D")

func skewEvent(id string, typ core.EventType) core.Event {
	e := core.Event{
		ID: ulid.MustParseStrict(id), Type: typ, Plan: skewPlan, At: wallClock,
		Author: core.Person{Name: "Ada", Email: "ada@example.com"},
	}
	if typ == core.Created {
		e.ShortID = "bfc-5v7x"
	}
	return e
}

// AC-5: an Event that counts passes.
func TestCheckCountedPassesAnEventThatCounts(t *testing.T) {
	t.Parallel()
	es := []core.Event{
		skewEvent("01JD3K8Q2W5V7X9Y0Z1A2B3C4D", core.Created),
		skewEvent("01JD3K8Q2X5V7X9Y0Z1A2B3C4D", core.Submitted),
	}

	if err := core.CheckCounted("bfc-5v7x", es, "", es[1].ID); err != nil {
		t.Errorf("CheckCounted = %v, want nil", err)
	}
}

// AC-5: a skipped Event fails with the Short ID, the Event type and bfc
// doctor.
func TestCheckCountedFailsASkippedEvent(t *testing.T) {
	t.Parallel()
	es := []core.Event{
		skewEvent("01JD3K8Q2W5V7X9Y0Z1A2B3C4D", core.Created),
		skewEvent("01JD3K8Q2X5V7X9Y0Z1A2B3C4D", core.Closed),
		skewEvent("01JD3K8Q2Y5V7X9Y0Z1A2B3C4D", core.Submitted),
	}

	err := core.CheckCounted("bfc-5v7x", es, "", es[2].ID)

	want := "the submitted Event of bfc-5v7x was written but does not count; run bfc doctor"
	if err == nil || err.Error() != want {
		t.Errorf("CheckCounted = %v, want %q", err, want)
	}
}

// An Event that is not among the plan's Events after writing does not
// count either.
func TestCheckCountedFailsAMissingEvent(t *testing.T) {
	t.Parallel()
	es := []core.Event{skewEvent("01JD3K8Q2W5V7X9Y0Z1A2B3C4D", core.Created)}

	err := core.CheckCounted("bfc-5v7x", es, "", ulid.MustParseStrict("01JD3K8Q2X5V7X9Y0Z1A2B3C4D"))

	if err == nil || !strings.Contains(err.Error(), "bfc-5v7x") || !strings.Contains(err.Error(), "run bfc doctor") {
		t.Errorf("CheckCounted = %v, want an error naming bfc-5v7x and bfc doctor", err)
	}
}
