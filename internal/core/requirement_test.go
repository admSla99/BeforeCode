package core_test

import (
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

const (
	headA = "9f2c4b1e0d8a7c6b5a49382716f5e4d3c2b1a090"
	headB = "1111111111111111111111111111111111111111"
)

// checkAt is a check of pull request pr at the head commit head.
func checkAt(id string, pr int, blob, head string, criteria map[string]core.CriterionStatus, outOfScope ...string) core.Check {
	c := check(id, pr, blob, criteria, outOfScope...)
	c.HeadSHA = head
	return c
}

// Plan bfc-6ds2 AC-3 to AC-6: with a required check, each counted pull
// request needs a newest check of the current plan.md and its current head,
// with no Findings and no cannot-verify left unacknowledged.
func TestCheckRequirement(t *testing.T) {
	t.Parallel()
	met := map[string]core.CriterionStatus{"AC-1": core.Met, "AC-2": core.Met}
	notMet := map[string]core.CriterionStatus{"AC-1": core.Met, "AC-2": core.NotMet}
	unverified := map[string]core.CriterionStatus{"AC-1": core.Met, "AC-2": core.CannotVerify}
	open := func(n int, head string) core.PullRequest {
		return core.PullRequest{Number: n, Head: head, State: core.PullRequestOpen}
	}

	cases := map[string]struct {
		prs    []core.PullRequest
		checks []core.Check
		acked  bool
		want   []string // substrings of the problems, in order; nil: none
	}{
		"no pull requests": {},
		"no check": {
			prs:  []core.PullRequest{open(42, headA)},
			want: []string{"pull request #42 has no plan check"},
		},
		"a passing check": {
			prs:    []core.PullRequest{open(42, headA)},
			checks: []core.Check{checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 42, "cur", headA, met)},
		},
		"a merged pull request counts": {
			prs:  []core.PullRequest{{Number: 7, Head: headA, State: core.PullRequestMerged}},
			want: []string{"pull request #7 has no plan check"},
		},
		"a pull request closed without merging does not count": {
			prs: []core.PullRequest{{Number: 7, Head: headA, State: core.PullRequestClosed}},
		},
		"a check of another pull request does not count": {
			prs:    []core.PullRequest{open(42, headA)},
			checks: []core.Check{checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 41, "cur", headA, met)},
			want:   []string{"pull request #42 has no plan check"},
		},
		"stale": {
			prs:    []core.PullRequest{open(42, headA)},
			checks: []core.Check{checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 42, "old", headA, met)},
			want:   []string{"checked an older plan.md"},
		},
		"an older head": {
			prs:    []core.PullRequest{open(42, headB)},
			checks: []core.Check{checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 42, "cur", headA, met)},
			want:   []string{"checked commit 9f2c4b1, not its head 1111111"},
		},
		"an abbreviated head of the same commit": {
			prs:    []core.PullRequest{open(42, headA)},
			checks: []core.Check{checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 42, "cur", "9F2C4B1E", met)},
		},
		"a Finding": {
			prs:    []core.PullRequest{open(42, headA)},
			checks: []core.Check{checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 42, "cur", headA, notMet)},
			want:   []string{"1 Finding"},
		},
		"an out-of-scope change": {
			prs:    []core.PullRequest{open(42, headA)},
			checks: []core.Check{checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 42, "cur", headA, met, "Touches billing.")},
			want:   []string{"1 Finding"},
		},
		"cannot-verify": {
			prs:    []core.PullRequest{open(42, headA)},
			checks: []core.Check{checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 42, "cur", headA, unverified)},
			want:   []string{"1 criterion it could not verify (AC-2)"},
		},
		"acknowledged Findings and cannot-verify": {
			prs:    []core.PullRequest{open(42, headA)},
			checks: []core.Check{checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 42, "cur", headA, map[string]core.CriterionStatus{"AC-1": core.NotMet, "AC-2": core.CannotVerify})},
			acked:  true,
		},
		"only the newest check counts": {
			prs: []core.PullRequest{open(42, headA)},
			checks: []core.Check{
				checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 42, "cur", headA, notMet),
				checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C41", 42, "cur", headA, met),
			},
		},
		"every pull request is named": {
			prs:    []core.PullRequest{open(42, headA), open(43, headB)},
			checks: []core.Check{checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 42, "cur", headA, notMet)},
			want:   []string{"#42", "pull request #43 has no plan check"},
		},
	}
	for name, c := range cases {
		var msgs []core.Message
		if c.acked {
			msgs = []core.Message{ack("01JD3K8Q2W5V7X9Y0Z1A2B3C50", c.checks[0].ID, "")}
		}
		got := core.CheckRequirement(c.prs, core.PullRequestChecks(c.checks, "cur", msgs))
		if len(got) != len(c.want) {
			t.Errorf("%s: problems = %+v, want %d matching %q", name, got, len(c.want), c.want)
			continue
		}
		for i, w := range c.want {
			if !strings.Contains(got[i].Text, w) {
				t.Errorf("%s: problem %d = %q, want it to contain %q", name, i, got[i].Text, w)
			}
		}
	}
}

// Plan bfc-6ds2 AC-8: a done Event marks a skipped check with skip_check,
// and an Event without the field reads as before.
func TestADoneEventCarriesSkipCheck(t *testing.T) {
	t.Parallel()
	e := core.Event{Type: core.Done, Plan: checkPlanID, Author: bot, At: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC),
		PlanBlob: "3b18e512dba79e4c8300dd08aeb37f8e728b8dad", Message: "01JD3K8Q2W5V7X9Y0Z1A2B3C50", SkipCheck: true}
	data := core.EncodeEvent(e)
	if !strings.Contains(string(data), "skip_check: true\n") {
		t.Errorf("encoded done has no skip_check:\n%s", data)
	}
	id := ulid.MustParseStrict("01JD3K8Q2W5V7X9Y0Z1A2B3C60")
	got, err := core.ParseEvent(id, data)
	if err != nil || !got.SkipCheck {
		t.Errorf("ParseEvent = %+v, %v; want SkipCheck", got, err)
	}
	e.SkipCheck = false
	data = core.EncodeEvent(e)
	if strings.Contains(string(data), "skip_check") {
		t.Errorf("a done without a skip writes skip_check:\n%s", data)
	}
	if got, err := core.ParseEvent(id, data); err != nil || got.SkipCheck {
		t.Errorf("ParseEvent = %+v, %v; want no SkipCheck", got, err)
	}
}

// A problem that a new check solves says so, so that bfc can offer one.
func TestCheckRequirementSaysWhichProblemsANewCheckSolves(t *testing.T) {
	t.Parallel()
	prs := []core.PullRequest{{Number: 7, Head: headA, State: core.PullRequestOpen}, {Number: 8, Head: headB, State: core.PullRequestOpen}}
	checks := core.PullRequestChecks([]core.Check{
		checkAt("01JD3K8Q2W5V7X9Y0Z1A2B3C40", 7, "cur", headA, map[string]core.CriterionStatus{"AC-1": core.NotMet}),
	}, "cur", nil)
	got := core.CheckRequirement(prs, checks)
	if len(got) != 2 || got[0].PR != 7 || got[0].NeedsCheck || got[1].PR != 8 || !got[1].NeedsCheck {
		t.Errorf("problems = %+v; want #7 without and #8 with NeedsCheck", got)
	}
}
