package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

func newWorktreeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "worktree",
		Short: "Create, list and remove the worktrees of a plan's Tasks",
		Long: `The worktrees bfc makes for the Tasks it runs (ADR 0036): one per Task, at
~/.beforecode/worktrees/<clone>/<Short ID>/T-<n> (ADR 0048; BFC_WORKTREES
replaces ~/.beforecode/worktrees), on the branch
<plan branch>--T-<n>. They never touch the checkout, the index or the
branch of the developer.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newWorktreeAddCmd(), newWorktreeListCmd(), newWorktreeRemoveCmd(), newWorktreePruneCmd())
	return cmd
}

func newWorktreeAddCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "add <id> [T-n]",
		Short: "Make the worktree of a Task and print its path",
		Long: `Make the worktree of a Task of an approved or in-progress plan on the branch
<plan branch>--T-<n>, made from the plan branch, and print its path. The plan
branch is the one bfc start names; when there is none yet, bfc worktree add
makes it at HEAD (or from the remote's branch) without switching to it.
Without T-n it takes the Task bfc claim would take. A Task that already has a
worktree, such as a Paused one, keeps it: its path is printed again.

It does not claim the Task, and changes neither the checkout, the index nor
the current branch.`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			task := ""
			if len(args) == 2 {
				var err error
				if task, err = taskArg(args[1]); err != nil {
					return err
				}
			}
			return runWorktreeAdd(cmd, args[0], task, asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the worktree as JSON for scripts and agents")
	return cmd
}

// taskArg checks that arg is a Task ID such as T-1.
func taskArg(arg string) (string, error) {
	if !strings.HasPrefix(strings.ToUpper(arg), "T-") {
		return "", fmt.Errorf("%q is not a Task ID such as T-1", arg)
	}
	return strings.ToUpper(arg), nil
}

// worktreeJSON is the --json shape of bfc worktree add, documented in
// docs/design.md.
type worktreeJSON struct {
	Plan       string `json:"plan"`
	ShortID    string `json:"short_id"`
	Task       string `json:"task"`
	Path       string `json:"path"`
	Branch     string `json:"branch"`
	PlanBranch string `json:"plan_branch"`
	// Created is false when the Task already had its worktree.
	Created bool `json:"created"`
}

func runWorktreeAdd(cmd *cobra.Command, query, task string, asJSON bool) error {
	ctx := cmd.Context()
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return err
	}
	v, err := resolvePlan(ctx, s, query)
	if err != nil {
		return err
	}
	if err := core.CheckHasWork(v.Status); err != nil {
		return err
	}
	if task, err = worktreeTask(ctx, s, v, task); err != nil {
		return err
	}
	if _, err := s.MoveLegacyTaskWorktree(ctx, v.ShortID, task); err != nil {
		return err
	}
	have, err := s.TaskWorktrees(ctx)
	if err != nil {
		return err
	}
	out := worktreeJSON{Plan: v.ID.String(), ShortID: v.ShortID, Task: task}
	for _, w := range have {
		if w.ShortID == v.ShortID && w.Task == task {
			out.Path, out.Branch = w.Path, w.Branch
			out.PlanBranch, _, _ = core.SplitTaskBranch(w.Branch)
		}
	}
	if out.Path == "" {
		if err := addWorktree(cmd, s, v, &out); err != nil {
			return err
		}
	}
	if asJSON {
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), out.Path)
	return err
}

// addWorktree makes the plan branch when the clone has none, without
// switching to it, and the worktree of out.Task on a branch of its own.
func addWorktree(cmd *cobra.Command, s *store.Store, v index.Plan, out *worktreeJSON) error {
	ctx := cmd.Context()
	remote, err := syncRemote(s, "", false)
	if err != nil {
		remote = "" // local mode has no remote to take a branch from
	}
	b, err := planBranch(ctx, s, v, remote)
	if err != nil {
		return err
	}
	switch b.kind {
	case newBranch:
		err = s.CreateBranch(ctx, b.name, "HEAD", false)
	case remoteBranch:
		err = s.CreateBranch(ctx, b.name, remote+"/"+b.name, true)
	}
	if err != nil {
		return err
	}
	w, err := s.AddTaskWorktree(ctx, v.ShortID, out.Task, core.TaskBranchName(b.name, out.Task), b.name)
	if err != nil {
		return err
	}
	out.Path, out.Branch, out.PlanBranch, out.Created = w.Path, w.Branch, b.name, true
	return nil
}

// worktreeTask returns the Task to make a worktree for: the one asked for,
// or the one bfc claim would take. A completed Task has nothing left to work
// on.
func worktreeTask(ctx context.Context, s *store.Store, v index.Plan, task string) (string, error) {
	if task == "" {
		blocked, err := blockedOf(ctx, s, v)
		if err != nil {
			return "", err
		}
		next, ok := core.NextTask(v.Status, v.Plan, blocked)
		if !ok {
			return "", fmt.Errorf("%s has no open or Paused Task, that is not Blocked, whose after: Tasks are completed; bfc ready lists the open Tasks of the approved plans", v.ShortID)
		}
		return next.ID, nil
	}
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		if t.ID != task {
			continue
		}
		if t.State == core.TaskCompleted {
			return "", fmt.Errorf("%s of %s is completed", task, v.ShortID)
		}
		return task, nil
	}
	return "", fmt.Errorf("%s has no Task %s", v.ShortID, task)
}

func newWorktreeListCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list [id]",
		Short: "List the worktrees bfc made, with their plan, Task and branch",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			s, err := openPlans(cmd, forReading)
			if err != nil {
				return err
			}
			plans, err := loadPlans(ctx, s)
			if err != nil {
				return err
			}
			want := ""
			if len(args) == 1 {
				v, err := resolvePlan(ctx, s, args[0])
				if err != nil {
					return err
				}
				want = v.ShortID
			}
			have, err := s.TaskWorktrees(ctx)
			if err != nil {
				return err
			}
			rows := []worktreeRow{}
			for _, w := range have {
				if want == "" || w.ShortID == want {
					r, err := describeWorktree(ctx, s, w, plans)
					if err != nil {
						return err
					}
					rows = append(rows, r)
				}
			}
			return printWorktrees(cmd.OutOrStdout(), rows, asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	return cmd
}

// worktreeRow is a worktree in bfc worktree list --json, documented in
// docs/design.md.
type worktreeRow struct {
	Plan    string `json:"plan"` // "" when this clone does not know the plan
	ShortID string `json:"short_id"`
	Title   string `json:"title,omitempty"`
	State   string `json:"plan_state,omitempty"`
	Task    string `json:"task"`
	// TaskState is the state of the Task, "" when plan.md has no such Task.
	TaskState core.TaskState `json:"task_state,omitempty"`
	Branch    string         `json:"branch"`
	Path      string         `json:"path"`
	// Changes is true when the worktree has uncommitted changes.
	Changes bool `json:"uncommitted"`
}

// planOf returns the plan whose Short ID the worktree carries.
func planOf(w store.TaskWorktree, plans []index.Plan) (index.Plan, bool) {
	for _, p := range plans {
		if strings.EqualFold(p.ShortID, w.ShortID) {
			return p, true
		}
	}
	return index.Plan{}, false
}

func describeWorktree(ctx context.Context, s *store.Store, w store.TaskWorktree, plans []index.Plan) (worktreeRow, error) {
	changes, err := s.HasChanges(ctx, w)
	if err != nil {
		return worktreeRow{}, err
	}
	r := worktreeRow{ShortID: w.ShortID, Task: w.Task, Branch: w.Branch, Path: w.Path, Changes: changes}
	if p, ok := planOf(w, plans); ok {
		r.Plan, r.Title, r.State = p.ID.String(), p.Title, string(p.Status.State)
		r.TaskState = core.TaskOpen // a Task without Events
		if ts, ok := p.Status.Tasks[w.Task]; ok {
			r.TaskState = ts.State
		}
	}
	return r, nil
}

func printWorktrees(w io.Writer, rows []worktreeRow, asJSON bool) error {
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(rows)
	}
	if len(rows) == 0 {
		_, err := fmt.Fprintln(w, "no worktrees of bfc")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, r := range rows {
		note := r.Title
		if r.Plan == "" {
			note = "(plan unknown here)"
		}
		if r.Changes {
			note += " [uncommitted changes]"
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", r.ShortID, r.Task, r.Branch, r.Path, note)
	}
	return tw.Flush()
}

func newWorktreeRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <id> T-n",
		Short: "Remove the worktree of a Task and its branch",
		Long: `Remove the worktree of a Task and delete its branch, whether or not its
commits are in the plan branch. It refuses a worktree with uncommitted
changes and names it.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			task, err := taskArg(args[1])
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			s, err := openPlans(cmd, forReading)
			if err != nil {
				return err
			}
			v, err := resolvePlan(ctx, s, args[0])
			if err != nil {
				return err
			}
			have, err := s.TaskWorktrees(ctx)
			if err != nil {
				return err
			}
			for _, w := range have {
				if w.ShortID == v.ShortID && w.Task == task {
					return removeWorktree(ctx, s, cmd.OutOrStdout(), w)
				}
			}
			return fmt.Errorf("%s has no worktree of %s; bfc worktree list shows them", v.ShortID, task)
		},
	}
}

// errChanges is a worktree that holds uncommitted changes.
var errChanges = errors.New("has uncommitted changes")

// removeWorktree removes a worktree and its branch, unless it has
// uncommitted changes.
func removeWorktree(ctx context.Context, s *store.Store, out io.Writer, w store.TaskWorktree) error {
	changes, err := s.HasChanges(ctx, w)
	if err != nil {
		return err
	}
	if changes {
		return fmt.Errorf("%s %w; commit or discard them first", w.Path, errChanges)
	}
	tip, err := s.RemoveTaskWorktree(ctx, w)
	if err != nil {
		return err
	}
	msg := "removed " + w.Path
	if w.Branch != "" {
		msg += " and its branch " + w.Branch + " (it was at " + tip + ")"
	}
	_, err = fmt.Fprintln(out, msg)
	return err
}

func newWorktreePruneCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "prune",
		Short: "Remove the worktrees of plans that are done or closed",
		Long: `Remove the worktrees of done and closed plans, with their branches. A
worktree with uncommitted changes stays and is named, and bfc worktree prune
then fails.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			s, err := openPlans(cmd, forReading)
			if err != nil {
				return err
			}
			plans, err := loadPlans(ctx, s)
			if err != nil {
				return err
			}
			have, err := s.TaskWorktrees(ctx)
			if err != nil {
				return err
			}
			var kept []string
			removed := 0
			for _, w := range have {
				p, ok := planOf(w, plans)
				if !ok || (p.Status.State != core.StateDone && p.Status.State != core.StateClosed) {
					continue
				}
				switch err := removeWorktree(ctx, s, cmd.OutOrStdout(), w); {
				case errors.Is(err, errChanges):
					kept = append(kept, w.Path)
				case err != nil:
					return err
				default:
					removed++
				}
			}
			if len(kept) > 0 {
				return fmt.Errorf("%d worktree(s) of done or closed plans have uncommitted changes and stay; commit or discard them, then run bfc worktree prune again:\n  %s", len(kept), strings.Join(kept, "\n  "))
			}
			if removed == 0 {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "nothing to prune")
			}
			return nil
		},
	}
}
