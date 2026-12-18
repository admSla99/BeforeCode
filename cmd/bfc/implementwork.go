package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// implementWork is one run of `i` on a plan (ADR 0036): it takes each open
// or Paused Task in the order of plan.md, runs a session on it in the
// Task's worktree, merges the Task's commits into the plan branch in memory
// and removes the worktree. A Task that cannot go on, because it was
// Paused, conflicts or waits for the plan branch, ends the run; the next
// run takes up from the worktrees and Handoffs. After the last Task the
// plan branch is pushed and one more session opens the pull request
// (ADR 0021).
type implementWork struct {
	ctx   context.Context
	cmd   *cobra.Command
	s     *store.Store
	su    implementSetup
	log   *os.File
	lines []string
}

// say adds a line to the run's result, which the tasks tab shows, and to
// its log.
func (w *implementWork) say(format string, a ...any) {
	line := fmt.Sprintf(format, a...)
	w.lines = append(w.lines, line)
	writeLogLine(w.log, agent.Event{Kind: "bfc", Text: line})
}

func (w *implementWork) summary() string { return strings.Join(w.lines, "\n") }

// run works the Tasks of the plan and returns the result of the run: one
// line for each step, the last the pull request's URL or why the run
// stopped.
func (w *implementWork) run() (string, error) {
	for {
		if err := w.ctx.Err(); err != nil {
			return w.summary(), err
		}
		v, err := loadPlan(w.ctx, w.s, w.su.plan.ID)
		if err != nil {
			return w.summary(), err
		}
		if !core.HasWork(v.Status.State) {
			break
		}
		if stop, err := w.mergeCompleted(v); err != nil || stop {
			return w.summary(), err
		}
		next, ok := firstFree(v)
		if !ok {
			break
		}
		if stop, err := w.runTask(v, next); err != nil || stop {
			return w.summary(), err
		}
	}
	return w.finish()
}

// firstFree returns the first Task of plan.md, in its order, that is open
// or Paused.
func firstFree(v index.Plan) (core.TaskView, bool) {
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		if t.State.Free() {
			return t, true
		}
	}
	return core.TaskView{}, false
}

// worktreeOf returns the worktree bfc made for the Task, if there is one.
func (w *implementWork) worktreeOf(task string) (store.TaskWorktree, bool, error) {
	have, err := w.s.TaskWorktrees(w.ctx)
	if err != nil {
		return store.TaskWorktree{}, false, err
	}
	for _, t := range have {
		if t.ShortID == w.su.plan.ShortID && t.Task == task {
			return t, true, nil
		}
	}
	return store.TaskWorktree{}, false, nil
}

// mergeCompleted merges the Tasks that are completed but whose worktree
// still stands: an earlier run left them because the plan branch was held
// by a checkout. It stops the run when one still cannot be merged.
func (w *implementWork) mergeCompleted(v index.Plan) (stop bool, err error) {
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		if t.State != core.TaskCompleted {
			continue
		}
		wt, ok, err := w.worktreeOf(t.ID)
		if err != nil || !ok {
			if err != nil {
				return true, err
			}
			continue
		}
		if stop, err := w.mergeAndHandOff(t.ID, wt, false, ""); err != nil || stop {
			return true, err
		}
	}
	return false, nil
}

// runTask claims the Task, runs a session on it in its worktree and
// finishes it by what the session left.
func (w *implementWork) runTask(v index.Plan, t core.TaskView) (stop bool, err error) {
	task := t.ID
	if _, _, err := claimTask(w.ctx, w.cmd, v.ShortID, task); err != nil {
		return true, err
	}
	w.say("claimed %s: %s", task, firstLine(t.Text))
	wt, ok, err := w.worktreeOf(task)
	if err != nil {
		return true, err
	}
	if !ok {
		out := worktreeJSON{Plan: v.ID.String(), ShortID: v.ShortID, Task: task}
		if err := addWorktree(w.cmd, w.s, v, &out); err != nil {
			w.release(task, "bfc could not make the worktree of "+task+": "+err.Error())
			return true, err
		}
		wt = store.TaskWorktree{Path: out.Path, ShortID: v.ShortID, Task: task, Branch: out.Branch}
	}
	w.say("%s works in %s on %s", task, osPath(wt.Path), wt.Branch)
	result, sessErr := w.session(w.su.sessionTask(task, wt.Path))
	if sessErr != nil {
		w.release(task, "The session ended with an error: "+sessErr.Error()+". Its worktree "+osPath(wt.Path)+" stays.")
		return true, fmt.Errorf("%s: %w", task, sessErr)
	}
	after, err := loadPlan(w.ctx, w.s, v.ID)
	if err != nil {
		return true, err
	}
	switch state := after.Status.Tasks[task].State; state {
	case core.TaskPaused:
		w.say("%s is Paused: its session handed it off without --done. Its worktree %s stays; bfc show %s has the Handoff.", task, osPath(wt.Path), v.ShortID)
		return true, nil
	case core.TaskClaimed:
		return w.mergeAndHandOff(task, wt, true, result)
	case core.TaskCompleted:
		return w.mergeAndHandOff(task, wt, false, result)
	default:
		return true, fmt.Errorf("%s of %s is %s after its session", task, v.ShortID, state)
	}
}

// session runs one agent Task and returns its final answer, writing every
// Event to the log.
func (w *implementWork) session(t agent.Task) (string, error) {
	events, err := w.su.agent.Run(w.ctx, t)
	if err != nil {
		return "", fmt.Errorf("starting %s: %w", w.su.agent.CommandLine(t)[0], err)
	}
	var result string
	var runErr error
	for e := range events {
		writeLogLine(w.log, e)
		switch e.Kind {
		case agent.Result:
			result = e.Text
		case agent.Error:
			if runErr == nil {
				runErr = fmt.Errorf("%s", e.Text)
			}
		}
	}
	return result, runErr
}

// mergeAndHandOff merges the commits of the Task's worktree into the plan
// branch. While the Task is claimed (claimed), bfc then hands it off as
// completed, with note, and removes the worktree; a session that made no
// commit, left uncommitted changes or conflicts with the plan branch
// releases it with a Handoff that says why, and its worktree stays. A
// completed Task cannot be released, so it only reports the same, and a
// merge that waits for a checkout leaves it completed and unmerged.
func (w *implementWork) mergeAndHandOff(task string, wt store.TaskWorktree, claimed bool, note string) (stop bool, err error) {
	plan, where := w.su.branch.name, osPath(wt.Path)
	stuck := func(why, say string) (bool, error) {
		w.say("%s", say)
		if claimed {
			w.release(task, why)
		}
		return true, nil
	}
	changes, err := w.s.HasChanges(w.ctx, wt)
	if err != nil {
		return true, err
	}
	if changes {
		return stuck("The session left uncommitted changes in "+where+"; commit them, then run it again.",
			task+" has uncommitted changes in "+where+": commit or discard them, then press i again.")
	}
	if claimed {
		if empty, err := w.s.IsAncestor(w.ctx, "refs/heads/"+wt.Branch, "refs/heads/"+plan); err != nil {
			return true, err
		} else if empty {
			return stuck("The session made no commit on "+wt.Branch+"; there is nothing to merge into "+plan+".",
				task+" is Paused: its session made no commit on "+wt.Branch+".")
		}
	}
	v, err := loadPlan(w.ctx, w.s, w.su.plan.ID)
	if err != nil {
		return true, err
	}
	text := ""
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		if t.ID == task {
			text = firstLine(t.Text)
		}
	}
	res, err := w.s.MergeBranch(w.ctx, plan, wt.Branch, "Merge "+task+" of "+v.ShortID+": "+text)
	if err != nil {
		return true, err
	}
	switch {
	case res.HeldBy != "":
		if claimed {
			if err := w.handoff(task, note, true); err != nil {
				return true, err
			}
		}
		w.say("%s is completed but not merged: %s has %s checked out. Switch it to another branch, then press i again.", task, osPath(res.HeldBy), plan)
		return true, nil
	case len(res.Conflicts) > 0:
		files := strings.Join(res.Conflicts, ", ")
		return stuck("Merging "+wt.Branch+" into "+plan+" conflicts in: "+files+". The worktree "+where+" stays: run `git merge "+plan+"` there, resolve the files and commit.",
			task+" conflicts with "+plan+" in "+files+"; its worktree "+where+" stays.")
	}
	if claimed {
		if err := w.handoff(task, note, true); err != nil {
			return true, err
		}
	}
	if _, err := w.s.RemoveTaskWorktree(w.ctx, wt); err != nil {
		return true, err
	}
	w.say("%s merged into %s", task, plan)
	return false, nil
}

// handoff hands the Task off as the git author for its session, completed
// when done, else released and Paused, and shares it.
func (w *implementWork) handoff(task, note string, done bool) error {
	ctx := context.WithoutCancel(w.ctx)
	v, err := loadPlan(ctx, w.s, w.su.plan.ID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(note) == "" {
		note = "Implemented in a worktree and merged into " + w.su.branch.name + "; the session gave no summary."
	}
	if _, _, err := handoffTask(ctx, w.cmd, w.s, v, task, note, done, claude.Name, handoffFlags{noReading: "the session recorded no reading with bfc evidence run"}); err != nil {
		return err
	}
	if set, err := syncSettings(w.s); err != nil || set.local {
		return err
	} else if _, err := w.s.Push(ctx, set.remote); err != nil {
		return fmt.Errorf("the Handoff of %s is written in this clone but not shared; run bfc push to share it: %w", task, syncError(w.cmd, w.s, err))
	}
	return nil
}

// release hands a Task off without --done, so that it is Paused with the
// reason in its Handoff. A failure to do that is logged, not returned: the
// caller is already reporting the reason.
func (w *implementWork) release(task, why string) {
	if err := w.handoff(task, why, false); err != nil {
		w.say("%s could not be released: %v", task, err)
	}
}

// finish ends a run that has no Task left to take: when every Task is
// completed and merged, it pushes the plan branch and has one more session
// open the pull request.
func (w *implementWork) finish() (string, error) {
	v, err := loadPlan(w.ctx, w.s, w.su.plan.ID)
	if err != nil {
		return w.summary(), err
	}
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		if t.State != core.TaskCompleted {
			w.say("%s is %s, so no pull request is opened.", t.ID, t.State)
			return w.summary(), nil
		}
	}
	plan := w.su.branch.name
	if w.su.remote == "" {
		w.say("Every Task is merged into %s. Sync is off, so it is not pushed and no pull request is opened.", plan)
		return w.summary(), nil
	}
	if err := w.s.PushBranch(w.ctx, w.su.remote, plan); err != nil {
		return w.summary(), fmt.Errorf("pushing %s: %w", plan, err)
	}
	w.say("pushed %s to %s", plan, w.su.remote)
	result, err := w.session(agent.Task{
		Prompt: pullRequestPrompt(v.ShortID, plan), AllowedTools: pullRequestTools,
		Model: w.su.model, Dir: w.su.root,
	})
	if err != nil {
		return w.summary(), fmt.Errorf("opening the pull request: %w", err)
	}
	w.say("%s", lastLine(result))
	return w.summary(), nil
}

// osPath returns a path with forward slashes as the system spells it.
func osPath(p string) string { return strings.ReplaceAll(p, "/", string(os.PathSeparator)) }
