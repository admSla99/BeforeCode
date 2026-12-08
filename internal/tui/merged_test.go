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
