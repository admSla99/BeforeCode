package tui

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeChecker is the test adapter of Checker: Pending returns pending, and
// each Check records its pull request and ends at once with a result.
type fakeChecker struct {
	mu      sync.Mutex
	pending []int
	checked []int
}

func (f *fakeChecker) Pending(context.Context, string) ([]int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.pending, nil
}

func (f *fakeChecker) Check(_ context.Context, _ string, pr int) CheckOutcome {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.checked = append(f.checked, pr)
	return CheckOutcome{PR: pr, Log: "/repo/.git/beforecode/check/x.log", Result: fmt.Sprintf("Checked #%d.\n1 met, 0 not met, 0 cannot verify.", pr)}
}

func (f *fakeChecker) prs() []int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]int(nil), f.checked...)
}

// checkTeam is the in-progress team whose bfc-5v7x may be done, with the
// plan check fields given.
func checkTeam(problems []string, checkable []int) *fakeTeam {
	f := inProgressTeam()
	d := f.details["bfc-5v7x"]
	d.Actions = []ReviewAction{ActionClose, ActionDone}
	d.CheckProblems, d.CheckablePRs = problems, checkable
	f.details["bfc-5v7x"] = d
	return f
}

// Plan bfc-6ds2 AC-10: after a run ends, the app checks each pull request
// the Checker names, one after the other, and shows the last result.
func TestChecksRunAfterARun(t *testing.T) {
	f, im, ch := implementTeam(), newFakeImplementer(), &fakeChecker{pending: []int{7, 8}}
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true, Implement: im, Checker: ch})
	send(tm, "tab", "tab")
	waitFor(t, tm, "T-3")
	send(tm, "i")
	waitFor(t, tm, "enter: start")
	send(tm, "enter")
	waitFor(t, tm, "Implementing: running since")
	im.release <- ImplementEvent{Result: "Every Task is done."}
	waitFor(t, tm, "Plan check of pull request #8: 1 met, 0 not met, 0 cannot verify.")
	if got := ch.prs(); len(got) != 2 || got[0] != 7 || got[1] != 8 {
		t.Errorf("checked = %v, want [7 8]", got)
	}
}

// Plan bfc-6ds2 AC-10: a failed run starts no check.
func TestNoCheckAfterAFailedRun(t *testing.T) {
	f, im, ch := implementTeam(), newFakeImplementer(), &fakeChecker{pending: []int{7}}
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true, Implement: im, Checker: ch})
	send(tm, "tab", "tab")
	waitFor(t, tm, "T-3")
	send(tm, "i")
	waitFor(t, tm, "enter: start")
	send(tm, "enter")
	waitFor(t, tm, "Implementing: running since")
	im.release <- ImplementEvent{Err: fmt.Errorf("claude exited with 1")}
	waitFor(t, tm, "Implementing failed")
	screen(t, tm)
	if got := ch.prs(); len(got) != 0 {
		t.Errorf("checked = %v after a failed run", got)
	}
}

// Plan bfc-6ds2 AC-12: v is offered only for pull requests that lack a
// valid check, and starts their check.
func TestVStartsTheMissingCheck(t *testing.T) {
	ch := &fakeChecker{}
	tm := startAppWith(t, checkTeam(nil, []int{7}), AppOptions{Interval: time.Hour, Local: true, Checker: ch})
	waitFor(t, tm, "v check PR")
	send(tm, "v")
	waitFor(t, tm, "Plan check of pull request #7: 1 met, 0 not met, 0 cannot verify.")
	if got := ch.prs(); len(got) != 1 || got[0] != 7 {
		t.Errorf("checked = %v, want [7]", got)
	}
	golden(t, screen(t, tm))
}

// Plan bfc-6ds2 AC-12: without pull requests to check, or without a
// Checker, v is neither offered nor works.
func TestVNotOffered(t *testing.T) {
	for name, c := range map[string]struct {
		checkable []int
		checker   Checker
	}{
		"nothing to check": {nil, &fakeChecker{}},
		"no checker":       {[]int{7}, nil},
	} {
		tm := startAppWith(t, checkTeam(nil, c.checkable), AppOptions{Interval: time.Hour, Local: true, Checker: c.checker})
		waitFor(t, tm, "d done")
		send(tm, "v")
		out := screen(t, tm)
		if strings.Contains(out, "check PR") || strings.Contains(out, "Checking pull request") {
			t.Errorf("%s: v offered or worked:\n%s", name, out)
		}
	}
}

// Plan bfc-6ds2 AC-13: when a required check keeps the plan from done, d
// lists the problems and asks for the reason to skip the check; an empty
// reason cancels, a given one marks the plan done without the check.
func TestDoneListsWhatKeepsThePlanBack(t *testing.T) {
	f := checkTeam([]string{"pull request #7 has no plan check"}, nil)
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true})
	waitFor(t, tm, "d done")
	send(tm, "d")
	waitFor(t, tm, "Mark bfc-5v7x done without a plan check? Reason:")
	waitFor(t, tm, "pull request #7 has no plan check")
	golden(t, screen(t, tm))
}

// Plan bfc-6ds2 AC-13: an empty reason cancels, a given one marks the plan
// done without the check.
func TestDoneAsksForTheReasonToSkipTheCheck(t *testing.T) {
	f := checkTeam([]string{"pull request #7 has no plan check"}, nil)
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true})
	waitFor(t, tm, "d done")
	send(tm, "d")
	waitFor(t, tm, "done without a plan check? Reason:")
	send(tm, "enter") // empty: cancelled
	waitFor(t, tm, "d done")
	send(tm, "d")
	waitFor(t, tm, "done without a plan check? Reason:")
	send(tm, strings.Split("Docs only", "")...)
	send(tm, "enter")
	waitFor(t, tm, "done --skip-check: done")
	screen(t, tm)
	if got := f.count(&f.reviews); len(got) != 1 || got[0] != "done --skip-check bfc-5v7x Docs only" {
		t.Errorf("reviews = %q", got)
	}
}
