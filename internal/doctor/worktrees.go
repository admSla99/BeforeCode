package doctor

import (
	"context"
	"fmt"
	"strings"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// staleWorktree is a worktree of a Task that bfc made and no run needs any
// more (ADR 0036).
type staleWorktree struct {
	w       store.TaskWorktree
	why     string
	changes bool // uncommitted changes: --fix keeps it
}

// staleWorktrees lists the worktrees whose plan is done or closed, and those
// whose Task is completed with its branch already in the plan branch. A
// worktree of a plan this clone does not know is left alone, and so is one
// whose Task is completed but not merged: its commits would be lost.
func staleWorktrees(ctx context.Context, e *env) ([]staleWorktree, error) {
	all, err := e.s.TaskWorktrees(ctx)
	if err != nil || len(all) == 0 {
		return nil, err
	}
	var plans []index.Plan
	ix, err := index.Open(ctx, e.s)
	if err != nil {
		return nil, err
	}
	plans, err = ix.Plans(ctx)
	if cerr := ix.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, err
	}
	var stale []staleWorktree
	for _, w := range all {
		why := ""
		for _, p := range plans {
			if !strings.EqualFold(p.ShortID, w.ShortID) {
				continue
			}
			switch {
			case p.Status.State == core.StateDone || p.Status.State == core.StateClosed:
				why = "its plan is " + string(p.Status.State)
			case taskState(p, w.Task) == core.TaskCompleted && mergedIntoPlanBranch(ctx, e.s, w):
				why = w.Task + " is completed and in " + planBranchOf(w)
			}
			break
		}
		if why == "" {
			continue
		}
		changes, err := e.s.HasChanges(ctx, w)
		if err != nil {
			return nil, err
		}
		stale = append(stale, staleWorktree{w: w, why: why, changes: changes})
	}
	return stale, nil
}

func taskState(p index.Plan, task string) core.TaskState {
	if ts, ok := p.Status.Tasks[task]; ok {
		return ts.State
	}
	return core.TaskOpen
}

func planBranchOf(w store.TaskWorktree) string {
	b, _, _ := core.SplitTaskBranch(w.Branch)
	return b
}

// mergedIntoPlanBranch reports whether every commit of the Task's branch is
// in the plan branch, which is the Task branch's name without its suffix.
func mergedIntoPlanBranch(ctx context.Context, s *store.Store, w store.TaskWorktree) bool {
	plan := planBranchOf(w)
	if plan == "" {
		return false
	}
	if has, err := s.HasBranch(ctx, plan); err != nil || !has {
		return false
	}
	merged, err := s.IsAncestor(ctx, "refs/heads/"+w.Branch, "refs/heads/"+plan)
	return err == nil && merged
}

// checkWorktrees reports worktrees that no run needs any more. They are
// only disk space, but each keeps a branch and a checkout alive.
func checkWorktrees(ctx context.Context, e *env) Result {
	if e.s == nil {
		return skip("needs a git repository")
	}
	if e.tip(ctx) == "" {
		return skip("needs " + store.Ref)
	}
	stale, err := staleWorktrees(ctx, e)
	if err != nil {
		return fail("check the repository with git worktree list", "cannot read the worktrees of Tasks: %s", firstLine(err))
	}
	if len(stale) == 0 {
		return pass("none to remove")
	}
	items := make([]string, len(stale))
	for i, st := range stale {
		items[i] = fmt.Sprintf("%s (%s of %s): %s", st.w.Path, st.w.Task, st.w.ShortID, st.why)
		if st.changes {
			items[i] += "; has uncommitted changes"
		}
	}
	r := fail("bfc worktree remove <id> T-n for each, or bfc worktree prune for those of done and closed plans",
		"%d worktree(s) no run needs any more", len(stale))
	r.Repair = "removes each one, with its branch, that has no uncommitted changes"
	r.Items = items
	return r
}

// fixWorktrees removes the stale worktrees without uncommitted changes. A
// worktree with changes stays, and the fix says so.
func fixWorktrees(ctx context.Context, e *env) error {
	stale, err := staleWorktrees(ctx, e)
	if err != nil {
		return err
	}
	var kept []string
	for _, st := range stale {
		if st.changes {
			kept = append(kept, st.w.Path)
			continue
		}
		if _, err := e.s.RemoveTaskWorktree(ctx, st.w); err != nil {
			return err
		}
	}
	if len(kept) > 0 {
		return fixHint{fmt.Errorf("not removed, uncommitted changes: %s", strings.Join(kept, ", ")),
			"commit or discard the changes there, then bfc doctor --fix"}
	}
	return nil
}
