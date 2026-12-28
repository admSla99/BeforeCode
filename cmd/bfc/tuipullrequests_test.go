package main

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/tui"
)

// readDetail is the detail of the plan short once its pull requests are
// read, as the screen shows it after the late read.
func readDetail(t *testing.T, p *tuiPlans, short string) (tui.PlanDetail, error) {
	t.Helper()
	if err := p.ReadPullRequests(context.Background(), short); err != nil {
		return tui.PlanDetail{}, err
	}
	return p.Detail(context.Background(), short)
}

// detailOf is the detail of the plan short as it is now.
func detailOf(t *testing.T, p *tuiPlans, short string) tui.PlanDetail {
	t.Helper()
	d, err := p.Detail(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Plan bfc-pn5b AC-9: the first detail of an in-progress plan starts no gh,
// shows the plan and offers no done; the read brings merges and done.
func TestTheTUIDetailDoesNotWaitForGh(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	configCheck(t, dir, "  required: true\n")
	log := useFakeGh(t, mergedPR(short, 12, "MERGED"))
	p := tuiPlansIn(t, dir)

	d := detailOf(t, p, short)
	if calls := ghCalls(t, log); calls != "" {
		t.Errorf("Detail ran gh:\n%s", calls)
	}
	if !d.PullRequestsStale || !d.PullRequestsUnread {
		t.Errorf("stale %v, unread %v, want both", d.PullRequestsStale, d.PullRequestsUnread)
	}
	if len(d.Tasks) == 0 || len(d.Plan) == 0 {
		t.Errorf("detail = %+v", d)
	}
	if slices.Contains(d.Actions, tui.ActionDone) || !slices.Contains(d.Actions, tui.ActionClose) {
		t.Errorf("actions = %v, want close and no done", d.Actions)
	}
	if d.MergedPRs != nil || d.CheckProblems != nil {
		t.Errorf("merged %v, problems %q before the read", d.MergedPRs, d.CheckProblems)
	}

	d, err := readDetail(t, p, short)
	if err != nil {
		t.Fatal(err)
	}
	if d.PullRequestsStale || d.PullRequestsUnread {
		t.Errorf("after the read: stale %v, unread %v", d.PullRequestsStale, d.PullRequestsUnread)
	}
	if !slices.Contains(d.Actions, tui.ActionDone) || !d.AllMerged() || len(d.CheckProblems) != 1 {
		t.Errorf("after the read: actions %v, merged %v, problems %q", d.Actions, d.MergedPRs, d.CheckProblems)
	}
}

// Plan bfc-pn5b AC-10: after a change of the plans or 2 minutes, the detail
// keeps the last known state and done, starts no gh and asks for a read.
func TestTheTUIDetailKeepsTheLastPullRequestsUntilTheyAreReadAgain(t *testing.T) {
	t.Parallel()
	for name, age := range map[string]func(t *testing.T, p *tuiPlans, dir, short string, plan ulid.ULID){
		"the plans changed": func(t *testing.T, _ *tuiPlans, dir, _ string, plan ulid.ULID) {
			addPlanFiles(t, dir, plan, 1)
		},
		"2 minutes passed": func(_ *testing.T, p *tuiPlans, _, short string, _ ulid.ULID) {
			p.checks.mu.Lock()
			defer p.checks.mu.Unlock()
			e := p.checks.entries[short]
			e.at = e.at.Add(-checkCacheFor - time.Second)
			p.checks.entries[short] = e
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, short, id := claimedPlan(t)
			log := useFakeGh(t, mergedPR(short, 12, "MERGED"))
			p := tuiPlansIn(t, dir)
			if _, err := readDetail(t, p, short); err != nil {
				t.Fatal(err)
			}
			age(t, p, dir, short, id)
			before := prListCalls(t, log)

			d := detailOf(t, p, short)
			if !d.PullRequestsStale || d.PullRequestsUnread {
				t.Errorf("stale %v, unread %v, want stale only", d.PullRequestsStale, d.PullRequestsUnread)
			}
			if !slices.Equal(d.MergedPRs, []int{12}) || !slices.Contains(d.Actions, tui.ActionDone) {
				t.Errorf("merged %v, actions %v", d.MergedPRs, d.Actions)
			}
			if n := prListCalls(t, log); n != before {
				t.Errorf("Detail ran gh pr list %d times", n-before)
			}
			if d, err := readDetail(t, p, short); err != nil || d.PullRequestsStale || prListCalls(t, log) == before {
				t.Errorf("after the read: stale %v, %v", d.PullRequestsStale, err)
			}
		})
	}
}

// A plan that is not in-progress has no pull requests to read.
func TestTheTUIDetailAsksForNoReadOfAPlanNotInProgress(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	if d := detailOf(t, tuiPlansIn(t, dir), short); d.PullRequestsStale || d.PullRequestsUnread {
		t.Errorf("stale %v, unread %v", d.PullRequestsStale, d.PullRequestsUnread)
	}
}
