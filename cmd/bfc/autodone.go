package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// autoDone takes done on its own for every in-progress plan whose counted
// pull requests are all merged (plan bfc-1qqj), after a successful sync in
// bfc sync and in the TUI. It runs only under done.on_merge: auto, for a
// person (an agent never takes a Gate, ADR 0011), and with gh logged in;
// otherwise it does nothing, without an error. Under check.required a plan
// that breaks the rule stays in-progress (ADR 0023).
//
// The plans to look at come from one repository-wide gh pr list, through
// cache when it is not nil; each is confirmed with the plan's own lookup.
// lines say what happened to each such plan; done counts the plans marked
// done, which the caller pushes.
func autoDone(ctx context.Context, cmd *cobra.Command, s *store.Store, cache *mergeCache) (lines []string, done int) {
	cfg, _, err := readConfig(s)
	if err != nil || !cfg.AutoDone() || checkPerson(cmd) != nil {
		return nil, 0
	}
	views, err := loadPlans(ctx, s)
	if err != nil {
		return nil, 0
	}
	var candidates []index.Plan
	for _, v := range views {
		if v.Status.State == core.StateInProgress {
			candidates = append(candidates, v)
		}
	}
	if len(candidates) == 0 {
		return nil, 0
	}
	env := extraEnv(cmd)
	if cache == nil {
		cache = &mergeCache{}
	}
	byPlan, err := cache.pullRequests(ctx, env, s, views)
	if err != nil {
		return nil, 0 // without gh, or logged out: as before
	}
	for _, v := range candidates {
		if !core.MergeState(byPlan[v.ID]).AllMerged {
			continue
		}
		prs, problems, err := planGhState(ctx, env, s, v)
		if err != nil {
			continue
		}
		m := core.MergeState(prs)
		if !m.AllMerged {
			continue
		}
		if cfg.CheckRequired && len(problems) > 0 {
			texts := make([]string, len(problems))
			for i, p := range problems {
				texts[i] = p.Text
			}
			lines = append(lines, fmt.Sprintf("%s: pull requests merged, not done: %s", v.ShortID, strings.Join(texts, "; ")))
			continue
		}
		if _, err := writeDone(ctx, s, v.ShortID, "", false, m.Merged); err != nil {
			lines = append(lines, fmt.Sprintf("%s: pull requests merged, not done: %s", v.ShortID, firstLine(err.Error())))
			continue
		}
		lines = append(lines, fmt.Sprintf("%s done: pull requests %s merged", v.ShortID, pullRequestNumbers(m.Merged)))
		done++
	}
	return lines, done
}
