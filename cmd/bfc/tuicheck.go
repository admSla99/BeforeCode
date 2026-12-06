package main

import (
	"context"
	"slices"
	"sync"
	"time"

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
	problems []core.RequirementProblem
	err      error
}

// problems returns the plan check problems of v, from the cache while the
// Plans ref is at the same tip and the entry is fresh.
func (c *checkCache) problems(ctx context.Context, env []string, s *store.Store, v index.Plan) ([]core.RequirementProblem, error) {
	tip, _ := s.Tip(ctx)
	c.mu.Lock()
	e, ok := c.entries[v.ShortID]
	c.mu.Unlock()
	if ok && e.tip == tip && time.Since(e.at) < checkCacheFor {
		return e.problems, e.err
	}
	problems, err := checkProblems(ctx, env, s, v)
	c.mu.Lock()
	if c.entries == nil {
		c.entries = map[string]checkCacheEntry{}
	}
	c.entries[v.ShortID] = checkCacheEntry{tip: tip, at: time.Now(), problems: problems, err: err}
	c.mu.Unlock()
	return problems, err
}

// detailCheck fills what the plan detail shows of the plan check of v, an
// in-progress plan (ADR 0023): the problems that keep it from done under
// check.required, and the pull requests to check under check.run: auto.
// Without either it starts no gh.
func detailCheck(ctx context.Context, cache *checkCache, env []string, s *store.Store, v index.Plan, cfg config.Config, d *tui.PlanDetail) {
	if !cfg.CheckRequired && !cfg.AutoCheck() {
		return
	}
	problems, err := cache.problems(ctx, env, s, v)
	if err != nil {
		if cfg.CheckRequired {
			d.CheckProblems = []string{"the pull requests cannot be read: " + firstLine(err.Error())}
		}
		return
	}
	for _, p := range problems {
		if cfg.CheckRequired {
			d.CheckProblems = append(d.CheckProblems, p.Text)
		}
		if cfg.AutoCheck() && p.NeedsCheck && !slices.Contains(d.CheckablePRs, p.PR) {
			d.CheckablePRs = append(d.CheckablePRs, p.PR)
		}
	}
}

// tuiChecker is the Checker of the TUI: it runs plan checks with Claude
// Code through the agent adapter (ADR 0023).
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
	problems, err := checkProblems(ctx, extraEnv(c.cmd), s, v)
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
