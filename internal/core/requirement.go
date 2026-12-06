package core

import (
	"fmt"
	"strings"
)

// PullRequestState is the state of a pull request as GitHub reports it.
type PullRequestState string

// The states of a pull request.
const (
	PullRequestOpen   PullRequestState = "open"
	PullRequestMerged PullRequestState = "merged"
	// PullRequestClosed is closed without merging: its code never reached
	// the base branch, so a required check does not count it.
	PullRequestClosed PullRequestState = "closed"
)

// PullRequest is a pull request of a plan, as bfc reads it through gh
// (ADR 0023).
type PullRequest struct {
	Number int
	Head   string // the object ID of its head commit
	State  PullRequestState
}

// RequirementProblem is one thing that keeps a plan from done when its
// plan check is required.
type RequirementProblem struct {
	PR   int
	Text string
	// NeedsCheck is set when a new plan check of the pull request would
	// solve it: it has none, or its newest is stale or of another head.
	NeedsCheck bool
}

// CheckRequirement says what keeps a plan from done when its plan check is
// required (ADR 0023): for each open or merged pull request of prs, a
// missing check, a newest check that is stale or of another head commit,
// and a newest check with Findings or cannot-verify criteria that nobody
// acknowledged. checks are the plan's checks from PullRequestChecks. No
// problem, or no pull request that counts, means the check is passed.
func CheckRequirement(prs []PullRequest, checks []PullRequestCheck) []RequirementProblem {
	newest := map[int]PullRequestCheck{}
	for _, c := range checks {
		newest[c.Check.PR] = c
	}
	var out []RequirementProblem
	add := func(pr int, needsCheck bool, format string, args ...any) {
		out = append(out, RequirementProblem{PR: pr, Text: fmt.Sprintf(format, args...), NeedsCheck: needsCheck})
	}
	for _, pr := range prs {
		if pr.State == PullRequestClosed {
			continue
		}
		c, ok := newest[pr.Number]
		if !ok {
			add(pr.Number, true, "pull request #%d has no plan check", pr.Number)
			continue
		}
		if c.Stale {
			add(pr.Number, true, "the plan check of pull request #%d checked an older plan.md", pr.Number)
		}
		if !sameCommit(c.Check.HeadSHA, pr.Head) {
			add(pr.Number, true, "the plan check of pull request #%d checked commit %s, not its head %s", pr.Number, shortSHA(c.Check.HeadSHA), shortSHA(pr.Head))
		}
		if c.Acknowledgement != nil {
			continue
		}
		var waiting []string
		if n := len(c.Findings); n > 0 {
			waiting = append(waiting, plural(n, "Finding", "Findings"))
		}
		if n := len(c.Unverified); n > 0 {
			waiting = append(waiting, fmt.Sprintf("%s it could not verify (%s)", plural(n, "criterion", "criteria"), strings.Join(c.Unverified, ", ")))
		}
		if len(waiting) > 0 {
			add(pr.Number, false, "the plan check of pull request #%d has %s that nobody acknowledged", pr.Number, strings.Join(waiting, " and "))
		}
	}
	return out
}

// sameCommit reports whether a and b name the same commit: equal, or one an
// abbreviation of the other of at least 7 hex digits, ignoring case.
func sameCommit(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	if len(a) > len(b) {
		a, b = b, a
	}
	return len(a) >= 7 && strings.HasPrefix(b, a)
}

// shortSHA is the first 7 characters of an object ID.
func shortSHA(s string) string {
	if len(s) > 7 {
		return s[:7]
	}
	return s
}

// plural is n with the singular or plural noun.
func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
