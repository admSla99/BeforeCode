package main

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// syncedClaimedPlan is an in-progress plan in ana's clone of twoClones,
// pushed, with done.on_merge set to onMerge.
func syncedClaimedPlan(t *testing.T, onMerge string) (ana, bare, short string, id ulid.ULID) {
	t.Helper()
	ana, _, bare = twoClones(t)
	short, id = approvedTwoTasks(t, ana, "Payments")
	mustBfc(t, ana, "claim", short, "T-1")
	mustBfc(t, ana, "push")
	if onMerge != "" {
		configDone(t, ana, onMerge)
	}
	return ana, bare, short, id
}

// Plan bfc-1qqj AC-4: under done.on_merge: auto, bfc sync marks a plan
// whose pull requests are all merged done, authored by the clone's git
// author with merged_prs, says so and pushes it.
func TestSyncMarksAMergedPlanDone(t *testing.T) {
	t.Parallel()
	ana, bare, short, id := syncedClaimedPlan(t, "auto")
	useFakeGh(t, mergedPR(short, 12, "MERGED"), mergedPR(short, 13, "CLOSED"))

	out := mustBfc(t, ana, "sync")
	if !strings.Contains(out, short+" done: pull requests #12 merged\n") {
		t.Errorf("bfc sync:\n%s", out)
	}
	e := last(t, ana, id)
	if e.Type != core.Done || e.Agent != "" || e.Author.Email != adaP.Email || !slices.Equal(e.MergedPRs, []int{12}) {
		t.Errorf("event = %+v", e)
	}
	if got, want := gitIn(t, bare, "rev-parse", plansRef), gitIn(t, ana, "rev-parse", plansRef); got != want {
		t.Errorf("the done was not pushed: remote %s, local %s", got, want)
	}
	if out := mustBfc(t, ana, "show", short); !strings.Contains(out, "finished because pull requests #12 were merged") {
		t.Errorf("bfc show:\n%s", out)
	}
}

// Plan bfc-1qqj AC-4, AC-6: under offer, or without the done section, and
// for a plan with an open, only a closed, or no pull request, bfc sync
// takes no done.
func TestSyncTakesNoDoneWithoutAutoOrAMerge(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		onMerge string
		prs     func(short string) []fakePR
	}{
		"no done section": {"", func(s string) []fakePR { return []fakePR{mergedPR(s, 12, "MERGED")} }},
		"offer":           {"offer", func(s string) []fakePR { return []fakePR{mergedPR(s, 12, "MERGED")} }},
		"open":            {"auto", func(s string) []fakePR { return []fakePR{mergedPR(s, 12, "MERGED"), mergedPR(s, 14, "OPEN")} }},
		"only closed":     {"auto", func(s string) []fakePR { return []fakePR{mergedPR(s, 13, "CLOSED")} }},
		"none":            {"auto", func(string) []fakePR { return nil }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ana, _, short, _ := syncedClaimedPlan(t, c.onMerge)
			useFakeGh(t, c.prs(short)...)
			out := mustBfc(t, ana, "sync")
			if strings.Contains(out, " done:") || strings.Contains(out, "not done") {
				t.Errorf("%s: bfc sync:\n%s", name, out)
			}
			if got := state(t, ana, short); got != "in-progress" {
				t.Errorf("%s: state = %s", name, got)
			}
		})
	}
}

// Plan bfc-1qqj AC-7: under check.required, a merged plan whose plan check
// breaks the rule stays in-progress, and bfc sync names the problem.
func TestSyncKeepsTheRequiredCheck(t *testing.T) {
	t.Parallel()
	ana, _, short, _ := syncedClaimedPlan(t, "auto")
	configCheck(t, ana, "  required: true\n")
	useFakeGh(t, mergedPR(short, 12, "MERGED"))
	out := mustBfc(t, ana, "sync")
	if !strings.Contains(out, short+": pull requests merged, not done: pull request #12 has no plan check") {
		t.Errorf("bfc sync:\n%s", out)
	}
	if got := state(t, ana, short); got != "in-progress" {
		t.Errorf("state = %s", got)
	}
}

// Plan bfc-1qqj AC-8, AC-9: inside an agent, and without gh, bfc sync takes
// no done and fails on nothing.
func TestSyncTakesNoDoneForAnAgentOrWithoutGh(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"agent", "no gh", "logged out"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ana, _, short, _ := syncedClaimedPlan(t, "auto")
			useFakeGh(t, mergedPR(short, 12, "MERGED"))
			switch name {
			case "agent":
				setEnv(t, agentEnv, "1")
			case "no gh":
				setEnv(t, ghEnv, t.TempDir()+"/no-gh-here")
			case "logged out":
				setEnv(t, "FAKEGH_AUTH", "fail")
			}
			out := mustBfc(t, ana, "sync")
			if strings.Contains(out, "done") {
				t.Errorf("bfc sync:\n%s", out)
			}
			setEnv(t, agentEnv, "") // bfc show as a person
			if got := state(t, ana, short); got != "in-progress" {
				t.Errorf("state = %s", got)
			}
		})
	}
}

// Plan bfc-1qqj AC-4: the TUI's background sync takes the automatic done,
// pushes it, reports it as a change and names it.
func TestTheTUISyncMarksAMergedPlanDone(t *testing.T) {
	t.Parallel()
	ana, bare, short, id := syncedClaimedPlan(t, "auto")
	useFakeGh(t, mergedPR(short, 12, "MERGED"))
	y := &tuiSyncer{cmd: tuiPlansIn(t, ana).cmd}
	r := y.Sync(context.Background())
	if r.Outcome != tui.SyncOK || !r.Changed || r.Notice != short+" done: pull requests #12 merged" {
		t.Errorf("sync = %+v", r)
	}
	if e := last(t, ana, id); e.Type != core.Done || !slices.Equal(e.MergedPRs, []int{12}) {
		t.Errorf("event = %+v", e)
	}
	if got, want := gitIn(t, bare, "rev-parse", plansRef), gitIn(t, ana, "rev-parse", plansRef); got != want {
		t.Errorf("the done was not pushed")
	}
}
