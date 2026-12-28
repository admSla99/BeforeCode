package main

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// checkCacheFor bounds how long the plan detail reuses what gh said about
// a plan's pull requests while the Plans ref stays the same: the detail
// reloads on every sync, and gh goes to GitHub each time.
const checkCacheFor = 2 * time.Minute

// checkCache keeps the plan check state of plans for the TUI.
type checkCache struct {
	mu      sync.Mutex
	entries map[string]checkCacheEntry
}

type checkCacheEntry struct {
	tip      string
	at       time.Time
	prs      []core.PullRequest
	problems []core.RequirementProblem
	err      error
}

// peek returns what gh last said about the plan short, without asking it:
// known when it was asked before, and fresh while the Plans ref is at the
// same tip as then and checkCacheFor has not passed.
func (c *checkCache) peek(ctx context.Context, s *store.Store, short string) (e checkCacheEntry, known, fresh bool) {
	tip := planTip(ctx, s)
	c.mu.Lock()
	defer c.mu.Unlock()
	e, known = c.entries[short]
	return e, known, known && e.tip == tip && time.Since(e.at) < checkCacheFor
}

// read asks gh for the pull requests of v and its plan check problems and
// keeps the answer, also a failed one, unless the entry is still fresh.
func (c *checkCache) read(ctx context.Context, env []string, s *store.Store, v index.Plan) {
	tip := planTip(ctx, s)
	if _, _, fresh := c.peek(ctx, s, v.ShortID); fresh {
		return
	}
	prs, problems, err := planGhState(ctx, env, s, v)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = map[string]checkCacheEntry{}
	}
	c.entries[v.ShortID] = checkCacheEntry{tip: tip, at: time.Now(), prs: prs, problems: problems, err: err}
}

// mergeCache keeps, for the plan list, the pull requests of every plan
// from one repository-wide gh pr list (plan bfc-1qqj), for checkCacheFor
// while the Plans ref stays at the same tip.
type mergeCache struct {
	mu     sync.Mutex
	read   bool
	tip    string
	at     time.Time
	byPlan map[ulid.ULID][]core.PullRequest
	err    error
}

// pullRequests returns the pull requests of the plans by plan ULID, from
// the cache while it is fresh.
func (c *mergeCache) pullRequests(ctx context.Context, env []string, s *store.Store, views []index.Plan) (map[ulid.ULID][]core.PullRequest, error) {
	tip, _ := s.Tip(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.read && c.tip == tip && time.Since(c.at) < checkCacheFor {
		return c.byPlan, c.err
	}
	c.byPlan, c.err = nil, nil
	g, err := ghFromEnv(env, s)
	if err == nil {
		_, plans := planHandles(views)
		c.byPlan, err = repoPullRequests(ctx, g, plans)
	}
	c.read, c.tip, c.at, c.err = true, tip, time.Now(), err
	return c.byPlan, c.err
}

// detailCheck fills what the plan detail shows of the plan check of an
// in-progress plan (ADR 0035), from what gh said in e: the problems that
// keep it from done under check.required, and the pull requests to check
// under check.run: auto.
func detailCheck(e checkCacheEntry, cfg config.Config, d *tui.PlanDetail) {
	if !cfg.CheckRequired && !cfg.AutoCheck() {
		return
	}
	if e.err != nil {
		if cfg.CheckRequired {
			d.CheckProblems = []string{"the pull requests cannot be read: " + firstLine(e.err.Error())}
		}
		return
	}
	for _, p := range e.problems {
		if cfg.CheckRequired {
			d.CheckProblems = append(d.CheckProblems, p.Text)
		}
		if cfg.AutoCheck() && p.NeedsCheck && !slices.Contains(d.CheckablePRs, p.PR) {
			d.CheckablePRs = append(d.CheckablePRs, p.PR)
		}
	}
}

// detailMerges fills the merged pull requests the detail shows of v (plan
// bfc-1qqj): for an in-progress plan those gh reported in e; for a plan
// finished by its merge, those of its done Event. Without gh, or with gh
// logged out, it fills nothing.
func detailMerges(e checkCacheEntry, v index.Plan, d *tui.PlanDetail) {
	switch v.Status.State {
	case core.StateDone:
		d.MergedPRs = v.Status.MergedPRs
	case core.StateInProgress:
		if e.err != nil {
			return
		}
		m := core.MergeState(e.prs)
		d.MergedPRs, d.CountedPRs = m.Merged, m.Counted
	}
}

// mergedForDone reads the pull requests of the plan through gh and returns
// the merged ones when every counted one is merged (plan bfc-1qqj), else
// an error that says what is missing.
func mergedForDone(ctx context.Context, env []string, s *store.Store, query string) ([]int, error) {
	v, err := resolvePlan(ctx, s, query)
	if err != nil {
		return nil, err
	}
	prs, err := readPlanPullRequests(ctx, env, s, v)
	if err != nil {
		return nil, err
	}
	m := core.MergeState(prs)
	if !m.AllMerged {
		return nil, mergeMissing(v.ShortID, m)
	}
	return m.Merged, nil
}

// mergeMissing says why the plan short is not finished by its merge.
func mergeMissing(short string, m core.Merges) error {
	if len(m.Counted) == 0 {
		return fmt.Errorf("%s has no open or merged pull request", short)
	}
	var open []int
	for _, n := range m.Counted {
		if !slices.Contains(m.Merged, n) {
			open = append(open, n)
		}
	}
	return fmt.Errorf("%s still has open pull requests: %s", short, pullRequestNumbers(open))
}

// tuiChecker is the Checker of the TUI: it runs plan checks with Claude
// Code through the agent adapter (ADR 0035).
type tuiChecker struct {
	cmd *cobra.Command
}

var _ tui.Checker = (*tuiChecker)(nil)

// Pending implements tui.Checker: under check.run: auto and once every Task
// of the plan is completed, the pull requests of the plan that a new plan
// check would bring up to date. Before that it starts no gh.
func (c *tuiChecker) Pending(ctx context.Context, shortID string) ([]int, error) {
	s, err := openPlans(c.cmd, forReading)
	if err != nil {
		return nil, err
	}
	cfg, _, err := readConfig(s)
	if err != nil || !cfg.AutoCheck() {
		return nil, err
	}
	v, err := resolvePlan(ctx, s, shortID)
	if err != nil {
		return nil, err
	}
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		if t.State != core.TaskCompleted {
			return nil, nil
		}
	}
	return pendingChecks(ctx, extraEnv(c.cmd), s, v)
}

// pendingChecks reads the pull requests of v through gh and returns, each
// once, those that a new plan check would bring up to date: no check of
// the current plan.md and head (core.CheckRequirement's NeedsCheck). env
// holds the variables of the command's place.
func pendingChecks(ctx context.Context, env []string, s *store.Store, v index.Plan) ([]int, error) {
	problems, err := checkProblems(ctx, env, s, v)
	if err != nil {
		return nil, err
	}
	var prs []int
	for _, p := range problems {
		if p.NeedsCheck && !slices.Contains(prs, p.PR) {
			prs = append(prs, p.PR)
		}
	}
	return prs, nil
}

// Check implements tui.Checker: one plan check turn, to its end.
func (c *tuiChecker) Check(ctx context.Context, shortID string, pr int) tui.CheckOutcome {
	out := tui.CheckOutcome{PR: pr}
	s, err := openPlans(c.cmd, forReading)
	if err != nil {
		out.Err = err
		return out
	}
	v, err := resolvePlan(ctx, s, shortID)
	if err != nil {
		out.Err = err
		return out
	}
	turn, err := newCheckTurn(ctx, extraEnv(c.cmd), s, v, pr)
	if err != nil {
		out.Err = err
		return out
	}
	out.Log = turn.Log
	out.Result, out.Err = turn.run(ctx, nil)
	return out
}

// tuiRequireCheck is bfc done's refusal under a required plan check, for
// the TUI, which asks for the reason to skip the check itself.
func tuiRequireCheck(ctx context.Context, env []string, s *store.Store, shortID string) error {
	cfg, _, err := readConfig(s)
	if err != nil || !cfg.CheckRequired {
		return err
	}
	v, err := resolvePlan(ctx, s, shortID)
	if err != nil {
		return err
	}
	if core.CheckDone(v.Status) != nil {
		return nil // writeReview refuses it with the reason
	}
	problems, err := checkProblems(ctx, env, s, v)
	if err != nil {
		return err
	}
	return checkRefusal(v, problems)
}
