package core_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Plan bfc-1qqj AC-1, AC-6: MergeState counts open and merged pull
// requests, ignores one closed without merging, and says every counted one
// is merged only when there is at least one and none is open.
func TestMergeState(t *testing.T) {
	t.Parallel()
	pr := func(n int, s core.PullRequestState) core.PullRequest {
		return core.PullRequest{Number: n, State: s}
	}
	cases := map[string]struct {
		prs     []core.PullRequest
		merged  []int
		counted []int
		all     bool
	}{
		"no pull request":              {nil, nil, nil, false},
		"one merged":                   {[]core.PullRequest{pr(12, core.PullRequestMerged)}, []int{12}, []int{12}, true},
		"one open":                     {[]core.PullRequest{pr(12, core.PullRequestOpen)}, nil, []int{12}, false},
		"only closed":                  {[]core.PullRequest{pr(12, core.PullRequestClosed)}, nil, nil, false},
		"one of two merged":            {[]core.PullRequest{pr(14, core.PullRequestOpen), pr(12, core.PullRequestMerged)}, []int{12}, []int{12, 14}, false},
		"merged and closed":            {[]core.PullRequest{pr(13, core.PullRequestClosed), pr(12, core.PullRequestMerged)}, []int{12}, []int{12}, true},
		"two merged, sorted by number": {[]core.PullRequest{pr(14, core.PullRequestMerged), pr(12, core.PullRequestMerged)}, []int{12, 14}, []int{12, 14}, true},
	}
	for name, c := range cases {
		got := core.MergeState(c.prs)
		if !slices.Equal(got.Merged, c.merged) || !slices.Equal(got.Counted, c.counted) || got.AllMerged != c.all {
			t.Errorf("%s: MergeState = %+v, want merged %v, counted %v, all %v", name, got, c.merged, c.counted, c.all)
		}
	}
}

// Plan bfc-1qqj AC-4, AC-11: a done Event carries the merged pull requests
// as merged_prs, and a done without them reads and writes as before.
func TestADoneEventCarriesMergedPullRequests(t *testing.T) {
	t.Parallel()
	e := core.Event{Type: core.Done, Plan: checkPlanID, Author: bot, At: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
		PlanBlob: "3b18e512dba79e4c8300dd08aeb37f8e728b8dad", MergedPRs: []int{12, 14}}
	data := core.EncodeEvent(e)
	if !strings.Contains(string(data), "merged_prs:\n  - 12\n  - 14\n") {
		t.Errorf("encoded done has no merged_prs:\n%s", data)
	}
	id := ulid.MustParseStrict("01JD3K8Q2W5V7X9Y0Z1A2B3C61")
	got, err := core.ParseEvent(id, data)
	if err != nil || !slices.Equal(got.MergedPRs, []int{12, 14}) {
		t.Errorf("ParseEvent = %+v, %v; want MergedPRs [12 14]", got, err)
	}
	e.MergedPRs = nil
	data = core.EncodeEvent(e)
	if strings.Contains(string(data), "merged_prs") {
		t.Errorf("a done without merges writes merged_prs:\n%s", data)
	}
	if got, err := core.ParseEvent(id, data); err != nil || got.MergedPRs != nil {
		t.Errorf("ParseEvent = %+v, %v; want no MergedPRs", got, err)
	}
	// merged_prs belongs to done only.
	e.Type, e.MergedPRs = core.Closed, []int{12}
	if data := core.EncodeEvent(e); strings.Contains(string(data), "merged_prs") {
		t.Errorf("a closed writes merged_prs:\n%s", data)
	}
}

// Plan bfc-1qqj AC-5, AC-11: a plan finished because its pull requests were
// merged says so in its Status; a done without merged_prs reads as before.
func TestDeriveReportsMergedPullRequests(t *testing.T) {
	t.Parallel()
	events := ev(t, "created ada", "submitted ada v1 1", "approved jana v1", "claimed jana T-1", "done jana v1")
	if got := core.Derive(planID, events, blobV1); got.State != core.StateDone || got.MergedPRs != nil {
		t.Fatalf("done without merges: state %s, MergedPRs %v", got.State, got.MergedPRs)
	}
	events[4].MergedPRs = []int{12, 14}
	if got := core.Derive(planID, events, blobV1); got.State != core.StateDone || !slices.Equal(got.MergedPRs, []int{12, 14}) {
		t.Errorf("done with merges: state %s, MergedPRs %v", got.State, got.MergedPRs)
	}
	// Plan bfc-1qqj AC-8: a done by an agent stays invalid, merges or not.
	events[4].Agent = "claude-code"
	if got := core.Derive(planID, events, blobV1); got.State != core.StateInProgress || got.MergedPRs != nil {
		t.Errorf("done by an agent: state %s, MergedPRs %v", got.State, got.MergedPRs)
	}
}
