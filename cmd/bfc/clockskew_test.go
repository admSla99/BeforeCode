package main

import (
	"crypto/rand"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// skew is how far the Events of a futurePlan lie ahead of this clone's
// clock: the #130 repro.
const skew = time.Minute

// futureSeq keeps the IDs of futureEvent apart and in order.
var futureSeq atomic.Uint64

// futureID is a ULID one minute ahead of the wall clock, later than every
// earlier futureID.
func futureID() ulid.ULID {
	return ulid.MustNew(ulid.Timestamp(time.Now().Add(skew))+futureSeq.Add(1), rand.Reader)
}

// futurePlan writes a plan by Ada with planMD straight into the ref, as a
// clone whose clock runs a minute ahead would: its created Event lies one
// minute in the future. Ada is the git author afterwards.
func futurePlan(t *testing.T, planMD string) (dir, short string, id ulid.ULID) {
	t.Helper()
	dir = newLocalRepo(t)
	at := time.Now().Add(skew)
	p, files, err := core.NewPlan([]byte("---\ntitle: Payments\n---\n"), adaP, at, futureID, nil)
	if err != nil {
		t.Fatal(err)
	}
	files[core.PlanDir(p.ID)+"/plan.md"] = []byte(planMD)
	writeRef(t, dir, "plan from the future", files)
	as(t, dir, adaP)
	return dir, p.ShortID, p.ID
}

// futureEvent writes e into the ref with a ULID one minute in the future.
func futureEvent(t *testing.T, dir string, plan ulid.ULID, e core.Event) {
	t.Helper()
	e.ID, e.Plan, e.At = futureID(), plan, time.Now().Add(skew)
	writeRef(t, dir, string(e.Type), map[string][]byte{
		core.PlanDir(plan) + "/events/" + e.ID.String() + ".yaml": core.EncodeEvent(e),
	})
}

// futureApproved makes a futurePlan submitted by Ada and approved by Jana,
// both in the future.
func futureApproved(t *testing.T, planMD string) (dir, short string, id ulid.ULID) {
	t.Helper()
	dir, short, id = futurePlan(t, planMD)
	blob := planBlob(t, dir, id)
	futureEvent(t, dir, id, core.Event{Type: core.Submitted, Author: adaP, PlanBlob: blob, RequiredApprovals: 1})
	futureEvent(t, dir, id, core.Event{Type: core.Approved, Author: janaP, PlanBlob: blob})
	return dir, short, id
}

// shownState is the state and Tasks bfc show --json reports.
func shownState(t *testing.T, dir, short string) (state string, tasks map[string]string) {
	t.Helper()
	var got struct {
		State string `json:"state"`
		Tasks []struct {
			ID    string `json:"id"`
			State string `json:"state"`
		} `json:"tasks"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &got); err != nil {
		t.Fatal(err)
	}
	tasks = map[string]string{}
	for _, ts := range got.Tasks {
		tasks[ts.ID] = ts.State
	}
	return got.State, tasks
}

// newestOf checks that the newest Event of the plan has type typ and was
// written in the window [from, to] by the wall clock, and returns it with
// the Event before it.
func newestOf(t *testing.T, dir string, id ulid.ULID, typ core.EventType, from, to time.Time) (newest, before core.Event) {
	t.Helper()
	es := events(t, dir, id)
	newest, before = es[len(es)-1], es[len(es)-2]
	if newest.Type != typ {
		t.Fatalf("newest Event is %s, want %s: %+v", newest.Type, typ, es)
	}
	if newest.At.Before(from.Truncate(time.Second)) || newest.At.After(to.Add(time.Second)) {
		t.Errorf("at = %s, want the wall clock between %s and %s (AC-3)", newest.At, from, to)
	}
	return newest, before
}

// #130 repro, AC-1: with the plan's Events a minute in the future, close
// closes the plan, and its Event is later than every other.
func TestCloseCountsWhenThePlansEventsLieInTheFuture(t *testing.T) {
	t.Parallel()
	dir, short, id := futurePlan(t, validPlan)

	from := time.Now()
	mustBfc(t, dir, "close", short, "-m", "Not needed.")
	to := time.Now()

	newest, before := newestOf(t, dir, id, core.Closed, from, to)
	if newest.ID.Compare(before.ID) <= 0 {
		t.Errorf("closed %s is not later than %s", newest.ID, before.ID)
	}
	if got := ulid.MustParseStrict(newest.Message); got.Compare(before.ID) <= 0 || got.Compare(newest.ID) >= 0 {
		t.Errorf("reason Message %s is not between %s and its Event %s (AC-4)", got, before.ID, newest.ID)
	}
	if got, _ := shownState(t, dir, short); got != "closed" {
		t.Errorf("state = %s, want closed", got)
	}
}

// AC-2: submit counts.
func TestSubmitCountsWhenThePlansEventsLieInTheFuture(t *testing.T) {
	t.Parallel()
	dir, short, id := futurePlan(t, validPlan)

	from := time.Now()
	mustBfc(t, dir, "submit", short)
	newestOf(t, dir, id, core.Submitted, from, time.Now())

	if got, _ := shownState(t, dir, short); got != "in-review" {
		t.Errorf("state = %s, want submitted", got)
	}
}

// AC-2: approve counts.
func TestApproveCountsWhenThePlansEventsLieInTheFuture(t *testing.T) {
	t.Parallel()
	dir, short, id := futurePlan(t, validPlan)
	futureEvent(t, dir, id, core.Event{Type: core.Submitted, Author: adaP, PlanBlob: planBlob(t, dir, id), RequiredApprovals: 1})
	as(t, dir, janaP)

	from := time.Now()
	mustBfc(t, dir, "approve", short)
	newestOf(t, dir, id, core.Approved, from, time.Now())

	if got, _ := shownState(t, dir, short); got != "approved" {
		t.Errorf("state = %s, want approved", got)
	}
}

// AC-4: the reason of request-changes is earlier than its Event, and both
// are later than the plan's Events.
func TestRequestChangesCountsWhenThePlansEventsLieInTheFuture(t *testing.T) {
	t.Parallel()
	dir, short, id := futurePlan(t, validPlan)
	futureEvent(t, dir, id, core.Event{Type: core.Submitted, Author: adaP, PlanBlob: planBlob(t, dir, id), RequiredApprovals: 1})
	as(t, dir, janaP)

	from := time.Now()
	mustBfc(t, dir, "request-changes", short, "-m", "Name the retry limit.")
	newest, before := newestOf(t, dir, id, core.ChangesRequested, from, time.Now())

	if got := ulid.MustParseStrict(newest.Message); got.Compare(before.ID) <= 0 || got.Compare(newest.ID) >= 0 {
		t.Errorf("reason Message %s is not between %s and its Event %s", got, before.ID, newest.ID)
	}
	if got, _ := shownState(t, dir, short); got != "draft" {
		t.Errorf("state = %s, want changes-requested", got)
	}
}

// AC-2: claim counts.
func TestClaimCountsWhenThePlansEventsLieInTheFuture(t *testing.T) {
	t.Parallel()
	dir, short, id := futureApproved(t, twoTasksPlan)

	from := time.Now()
	mustBfc(t, dir, "claim", short, "T-1")
	newestOf(t, dir, id, core.Claimed, from, time.Now())

	state, tasks := shownState(t, dir, short)
	if state != "in-progress" || tasks["T-1"] != "claimed" {
		t.Errorf("state = %s, tasks = %v, want in-progress with T-1 claimed", state, tasks)
	}
}

// AC-2: handoff counts.
func TestHandoffCountsWhenThePlansEventsLieInTheFuture(t *testing.T) {
	t.Parallel()
	dir, short, id := futureApproved(t, twoTasksPlan)
	futureEvent(t, dir, id, core.Event{Type: core.Claimed, Author: adaP, Task: "T-1"})

	from := time.Now()
	mustBfc(t, dir, "handoff", short, "T-1", "--done", "--no-checks", "no check ran", "-m", "Added the client.")
	newestOf(t, dir, id, core.Completed, from, time.Now())

	if _, tasks := shownState(t, dir, short); tasks["T-1"] != "completed" {
		t.Errorf("tasks = %v, want T-1 completed", tasks)
	}
}

// AC-3: with the wall clock ahead of the plan's Events, the new Event's
// ULID time is the wall clock time.
func TestANewEventTakesTheWallClockWhenItIsAhead(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)

	from := time.Now()
	mustBfc(t, dir, "submit", short)
	to := time.Now()

	e := last(t, dir, id)
	if got := ulid.Time(e.ID.Time()); got.Before(from.Truncate(time.Millisecond)) || got.After(to) {
		t.Errorf("ULID time %s, want the wall clock between %s and %s", got, from, to)
	}
}
