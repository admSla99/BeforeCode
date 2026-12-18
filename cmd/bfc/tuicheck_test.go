package main

import (
	"context"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// tuiPlansIn returns the Plans adapter of the TUI in dir.
func tuiPlansIn(t *testing.T, dir string) *tuiPlans {
	t.Helper()
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, dir))
	return &tuiPlans{cmd: cmd}
}

// Plan bfc-6ds2 AC-12, AC-13: the detail of an in-progress plan carries
// what keeps it from done under a required check, and under run: auto the
// pull requests to check; without a check section it has neither. (It
// reads gh anyway, for the merged pull requests of plan bfc-1qqj.)
func TestTheDetailCarriesThePlanCheck(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	useFakeGh(t, openPR(short))
	ctx := context.Background()

	d, err := tuiPlansIn(t, dir).Detail(ctx, short)
	if err != nil {
		t.Fatal(err)
	}
	if d.CheckProblems != nil || d.CheckablePRs != nil {
		t.Errorf("without a check section: problems %q, checkable %v", d.CheckProblems, d.CheckablePRs)
	}

	configCheck(t, dir, "  required: true\n  run: auto\n")
	d, err = tuiPlansIn(t, dir).Detail(ctx, short)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.CheckProblems) != 1 || d.CheckProblems[0] != "pull request #7 has no plan check" {
		t.Errorf("problems = %q", d.CheckProblems)
	}
	if len(d.CheckablePRs) != 1 || d.CheckablePRs[0] != 7 {
		t.Errorf("checkable = %v", d.CheckablePRs)
	}
}

// Plan bfc-6ds2 AC-13: the TUI's done keeps bfc done's rule, and its skip
// writes the done Event with skip_check and the reason.
func TestTheTUIDoneKeepsTheRequiredCheck(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	configCheck(t, dir, "  required: true\n")
	useFakeGh(t, openPR(short))
	p := tuiPlansIn(t, dir)
	ctx := context.Background()

	if err := p.Review(ctx, short, tui.ActionDone, ""); err == nil || !strings.Contains(err.Error(), "pull request #7 has no plan check") {
		t.Errorf("done: %v", err)
	}
	if err := p.Review(ctx, short, tui.ActionDoneSkipCheck, "Docs only."); err != nil {
		t.Fatal(err)
	}
	if e := last(t, dir, id); e.Type != core.Done || !e.SkipCheck || e.Message == "" {
		t.Errorf("event = %+v", e)
	}
}

// Plan bfc-6ds2 AC-10: after a run, the TUI checks the plan's pull requests
// only when every Task is completed; before that it starts no gh.
func TestChecksAfterARunWaitForEveryTask(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	configCheck(t, dir, "  run: auto\n")
	log := useFakeGh(t, openPR(short))
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, dir))
	ch := &tuiChecker{cmd: cmd}
	ctx := context.Background()

	prs, err := ch.Pending(ctx, short)
	if err != nil {
		t.Fatal(err)
	}
	if prs != nil || ghCalls(t, log) != "" {
		t.Errorf("with T-1 in progress: pending %v, gh calls %q", prs, ghCalls(t, log))
	}

	mustStdin(t, dir, "Done.\n", "handoff", short, "T-1", "--done", "--no-checks", "no check ran")
	mustBfc(t, dir, "claim", short, "T-2")
	mustStdin(t, dir, "Done.\n", "handoff", short, "T-2", "--done", "--no-checks", "no check ran")
	prs, err = ch.Pending(ctx, short)
	if err != nil {
		t.Fatal(err)
	}
	if len(prs) != 1 || prs[0] != 7 {
		t.Errorf("with every Task completed: pending %v", prs)
	}
}
