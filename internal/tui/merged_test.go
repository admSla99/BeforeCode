package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Plan bfc-1qqj AC-1: the plan list marks an in-progress plan whose pull
// requests are merged: merged when every counted one is, 1/2 merged when
// only some are; a plan without a merged pull request has no mark.
func TestPlanListMarksMergedPlans(t *testing.T) {
	f := team()
	f.plans = append(f.plans,
		PlanRow{ShortID: "bfc-m3rg", State: core.StateInProgress, Title: "Stripe merged", Author: "ada@example.com", LastActivity: at(17, 10), MergedPRs: 1, CountedPRs: 1},
		PlanRow{ShortID: "bfc-h4lf", State: core.StateInProgress, Title: "Webhooks half merged", Author: "jana@example.com", LastActivity: at(17, 9), MergedPRs: 1, CountedPRs: 2},
		PlanRow{ShortID: "bfc-0pen", State: core.StateInProgress, Title: "Refunds open", Author: "ben@example.com", LastActivity: at(17, 8), CountedPRs: 1},
	)
	out := run(t, f, 80, 40, "IN-PROGRESS (3)")
	for _, want := range []string{"bfc-m3rg · merged · ada@example.com", "bfc-h4lf · 1/2 merged · jana@example.com", "bfc-0pen · ben@example.com"} {
		if !strings.Contains(out, want) {
			t.Errorf("plan list has no %q:\n%s", want, out)
		}
	}
	golden(t, out)
}

// Plan bfc-1qqj AC-1, AC-5: the detail's status bar names the merged pull
// requests of an in-progress plan, and of a plan finished because they
// were merged.
func TestTheDetailNamesTheMergedPullRequests(t *testing.T) {
	cases := map[string]struct {
		state           core.State
		merged, counted []int
		want            string
	}{
		"all merged":  {core.StateInProgress, []int{12}, []int{12}, "#12 merged"},
		"some merged": {core.StateInProgress, []int{12}, []int{12, 14}, "#12 merged (1/2)"},
		"done":        {core.StateDone, []int{12, 14}, nil, "finished: #12, #14 merged"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := inProgressTeam()
			d := f.details["bfc-5v7x"]
			d.State, d.MergedPRs, d.CountedPRs = c.state, c.merged, c.counted
			f.details["bfc-5v7x"] = d
			tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true})
			waitFor(t, tm, c.want)
			if out := screen(t, tm); name == "some merged" {
				golden(t, out)
			}
		})
	}
}

// mergedTeam is the in-progress team whose bfc-5v7x may be done and whose
// pull requests are merged and counted as given.
func mergedTeam(merged, counted []int) *fakeTeam {
	f := inProgressTeam()
	d := f.details["bfc-5v7x"]
	d.Actions = []ReviewAction{ActionClose, ActionDone}
	d.MergedPRs, d.CountedPRs = merged, counted
	f.details["bfc-5v7x"] = d
	return f
}

// Plan bfc-1qqj AC-3: when every counted pull request is merged, d asks to
// mark the plan done for them, without a note; enter writes done with the
// merges, esc leaves the plan as it is.
func TestDoneOffersTheMergedPullRequests(t *testing.T) {
	f := mergedTeam([]int{12, 14}, []int{12, 14})
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true})
	send(tm, "d")
	waitFor(t, tm, "Mark bfc-5v7x done: pull requests #12, #14 merged? (enter: done, esc: cancel)")
	send(tm, "esc")
	waitFor(t, tm, "d done")
	if got := f.count(&f.reviews); len(got) != 0 {
		t.Errorf("esc wrote %q", got)
	}
	send(tm, "d")
	waitFor(t, tm, "pull requests #12, #14 merged?")
	send(tm, "enter")
	waitFor(t, tm, "done (merged): done")
	screen(t, tm)
	if got := f.count(&f.reviews); len(got) != 1 || got[0] != string(ActionDoneMerged)+" bfc-5v7x" {
		t.Errorf("reviews = %q", got)
	}
}

// Plan bfc-1qqj AC-6, AC-7: with a pull request still open, d keeps the
// ordinary done with a note; under a required check with problems it keeps
// today's path that lists them.
func TestDoneOffersNoMergeWhileAPullRequestIsOpenOrTheCheckIsMissing(t *testing.T) {
	f := mergedTeam([]int{12}, []int{12, 14})
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true})
	send(tm, "d")
	waitFor(t, tm, "Mark bfc-5v7x done? It is final. Note (optional):")
	screen(t, tm)

	f = mergedTeam([]int{12}, []int{12})
	d := f.details["bfc-5v7x"]
	d.CheckProblems = []string{"pull request #12 has no plan check"}
	f.details["bfc-5v7x"] = d
	tm = startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true})
	send(tm, "d")
	waitFor(t, tm, "Mark bfc-5v7x done without a plan check? Reason:")
	waitFor(t, tm, "pull request #12 has no plan check")
	screen(t, tm)
}

// Plan bfc-1qqj AC-4: after a sync that took the automatic done, the
// screen names it; the next sync without one clears it.
func TestTheAppShowsTheAutomaticDone(t *testing.T) {
	f := newFakeTeam()
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour})
	f.mu.Lock()
	f.syncFn = func() SyncResult {
		return SyncResult{Outcome: SyncOK, Changed: true, Notice: "bfc-5v7x done: pull requests #12 merged"}
	}
	f.mu.Unlock()
	send(tm, "a") // a local change syncs at once
	waitFor(t, tm, "bfc-5v7x done: pull requests #12 merged")
	screen(t, tm)

	s, _ := newSyncState(false).start()
	s, _ = s.done(SyncResult{Outcome: SyncOK, Notice: "bfc-5v7x done: pull requests #12 merged"}, t0)
	if !strings.Contains(s.hint(testTheme), "bfc-5v7x done") {
		t.Errorf("hint = %q", s.hint(testTheme))
	}
	s, _ = s.start()
	if s, _ = s.done(SyncResult{Outcome: SyncOK}, t0); s.hint(testTheme) != "" {
		t.Errorf("hint after a sync without a notice = %q", s.hint(testTheme))
	}
}
