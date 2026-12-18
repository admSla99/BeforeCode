package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// bfcAfterWrite runs bfc in dir like bfcIn, with hook run right after the
// command stores its Event.
func bfcAfterWrite(t *testing.T, dir string, hook func(), args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd("dev")
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(context.WithValue(inPlace(t, dir), afterWriteKey{}, hook))
	return out.String(), err
}

// justBefore writes e into the plan right before its newest Event: in the
// same millisecond, with the smallest random part. The new Event's ULID is
// at least 1 ms after the Event before it (ADR 0023), so e lands between.
func justBefore(t *testing.T, dir string, plan ulid.ULID, e core.Event) {
	t.Helper()
	es := events(t, dir, plan)
	var id ulid.ULID
	if err := id.SetTime(es[len(es)-1].ID.Time()); err != nil {
		t.Fatal(err)
	}
	e.ID, e.Plan, e.At = id, plan, es[len(es)-1].At
	writeRef(t, dir, string(e.Type), map[string][]byte{
		core.PlanDir(plan) + "/events/" + e.ID.String() + ".yaml": core.EncodeEvent(e),
	})
}

// AC-5: when a closed Event lands right before a writer's own Event, the
// writer fails, names the plan, the Event type and bfc doctor, and prints
// no success line.
func TestAWriteWhoseEventIsSkippedFails(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		typ   core.EventType
		setup func(t *testing.T, dir, short string)
		args  func(short string) []string
	}{
		{name: "submit", typ: core.Submitted, args: func(s string) []string { return []string{"submit", s} }},
		{name: "claim", typ: core.Claimed, setup: func(t *testing.T, dir, short string) {
			mustBfc(t, dir, "submit", short)
			as(t, dir, janaP)
			mustBfc(t, dir, "approve", short)
			as(t, dir, adaP)
		}, args: func(s string) []string { return []string{"claim", s} }},
		{name: "handoff", typ: core.Completed, setup: func(t *testing.T, dir, short string) {
			mustBfc(t, dir, "submit", short)
			as(t, dir, janaP)
			mustBfc(t, dir, "approve", short)
			as(t, dir, adaP)
			mustBfc(t, dir, "claim", short, "T-1")
		}, args: func(s string) []string {
			return []string{"handoff", s, "T-1", "--done", "--no-checks", "no check ran", "-m", "Added the client."}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := newLocalRepo(t)
			as(t, dir, adaP)
			short, id := draftTwoTasks(t, dir)
			if tc.setup != nil {
				tc.setup(t, dir, short)
			}
			args := tc.args(short)

			out, err := bfcAfterWrite(t, dir, func() {
				justBefore(t, dir, id, core.Event{Type: core.Closed, Author: benP})
			}, args...)

			want := "the " + string(tc.typ) + " Event of " + short + " was written but does not count; run bfc doctor"
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("bfc %s: err = %v, want %q\n%s", strings.Join(args, " "), err, want, out)
			}
			for _, success := range []string{"in-review", "claimed  T-1", "completed T-1"} {
				if strings.Contains(out, success) {
					t.Errorf("output has the success line %q:\n%s", success, out)
				}
			}
		})
	}
}

// A Claim that lost the race to an earlier Claim keeps its message.
func TestALostClaimKeepsItsMessage(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, id := approvedTwoTasks(t, dir, "Payments")

	_, err := bfcAfterWrite(t, dir, func() {
		justBefore(t, dir, id, core.Event{Type: core.Claimed, Author: benP, Task: "T-1"})
	}, "claim", short, "T-1")

	if err == nil || !strings.Contains(err.Error(), "T-1 of "+short+" went to ben@example.com, whose Claim came first") {
		t.Errorf("err = %v", err)
	}
}

// draftTwoTasks is a draft plan by Ada with two Tasks.
func draftTwoTasks(t *testing.T, dir string) (short string, id ulid.ULID) {
	t.Helper()
	short, id = newPlan(t, dir, "Payments")
	writeRef(t, dir, "plan", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(twoTasksPlan)})
	return short, id
}
