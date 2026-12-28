package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is the Change review of ADR 0040 (issue #231): bfc review, and
// the one call the runner makes in finish(). Its reviewer is a role preset
// of the First mate's ADR 0044 (decision 7): reviewTools, reviewPrompt and
// the model of the strongest entry of claude.models fill its agent.Task here,
// beside the code that runs it.

// reviewTools are the only tools of the reviewer (ADR 0040): it reads files
// and the git history, and `bfc show` for the plan with its Handoffs and
// Evidence. It edits nothing and runs no other command; a headless session
// cannot ask, so what is not listed is refused (judgeMode).
var reviewTools = []string{
	"Read", "Grep", "Glob",
	"Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)", "Bash(git range-diff:*)",
	"Bash(bfc show:*)",
}

// reviewPrompt is the prompt of one round of the reviewer. prev is the
// previous round's review when the plan has been fixed since: the reviewer
// then reads what changed since the commit that review read.
func reviewPrompt(shortID string, head, base string, prev *core.ChangeReview) string {
	var b strings.Builder
	b.WriteString("You review the change of the plan " + shortID + " before its pull request exists. " +
		"You did not write it and have not seen it before; judge it from what you read, not from what the author says.\n\n")
	b.WriteString("Your working directory is a read-only checkout of the plan branch at " + head + ". Read in this order:\n")
	b.WriteString("1. `bfc show " + shortID + "`: plan.md with its acceptance criteria (AC-1, AC-2, …), and the Handoffs of the Tasks with their Evidence, the checks that were run.\n")
	b.WriteString("2. `RTK_DISABLED=1 git diff " + base + " " + head + "`: the whole change. `RTK_DISABLED=1 git log --stat " + base + ".." + head + "` lists its commits. Read the files in the checkout with Read, Grep and Glob.\n")
	if prev != nil {
		b.WriteString("3. This is round " + fmt.Sprint(prev.Round+1) + ". The previous round read " + prev.Head + " and found these blocking Review findings; a fix session answered them since:\n")
		b.WriteString(findingLines(prev.Blocking()))
		b.WriteString("Read what changed since: `RTK_DISABLED=1 git range-diff " + base + " " + prev.Head + " " + head + "` and `RTK_DISABLED=1 git diff " + prev.Head + " " + head + "`. " +
			"Check that each blocking finding is fixed, and look at the new code as you looked at the first.\n")
	}
	b.WriteString("\nJudge whether the change does what the acceptance criteria say, whether it is correct, and whether the checks of the Evidence cover it. " +
		"A Review finding is `blocking` when a criterion is not met, the code is wrong, a check that should exist is missing or the change breaks something; " +
		"everything else you notice is `advice`. Give a file and a line where you can. Report only what you found in the change: no praise, no repeated findings.\n\n")
	b.WriteString("Change no file and run no command except `git diff`, `git log`, `git show`, `git range-diff` and `bfc show`; do not run `bfc review`. " + wholeOutput + " " +
		"End your answer with one ```json fence that holds only this object, and nothing after it:\n\n")
	b.WriteString("```json\n{\"verdict\": \"pass\" or \"blocking\", \"summary\": \"<two or three sentences>\", \"findings\": [{\"severity\": \"blocking\" or \"advice\", \"file\": \"<path>\", \"line\": <number>, \"text\": \"<what is wrong and why>\"}]}\n```\n\n")
	b.WriteString("The verdict is `blocking` exactly when a finding is blocking. `file` and `line` may be left out.")
	return b.String()
}

// findingLines lists Review findings, one per line.
func findingLines(fs []core.ReviewFinding) string {
	var b strings.Builder
	for _, f := range fs {
		b.WriteString("- " + findingPlace(f) + f.Text + "\n")
	}
	return b.String()
}

func findingPlace(f core.ReviewFinding) string {
	switch {
	case f.File != "" && f.Line > 0:
		return fmt.Sprintf("%s:%d: ", f.File, f.Line)
	case f.File != "":
		return f.File + ": "
	}
	return ""
}

// fixPrompt is the prompt of the fix session that answers the blocking
// Review findings of a round, on the branch of the review's worktree.
func fixPrompt(shortID string, round int, branch, planBranch string, fs []core.ReviewFinding) string {
	return "A Change review of the plan " + shortID + " found problems in its change. Fix them.\n\n" +
		"Your working directory is a worktree on the branch " + branch + ", made from the plan branch " + planBranch + ", which holds the change. Work only there. " +
		"Run `bfc show " + shortID + "` when you need the plan and its acceptance criteria.\n\n" +
		"These are the blocking Review findings of round " + fmt.Sprint(round) + ":\n" + findingLines(fs) + "\n" +
		"Fix each one, run the checks that cover the code you changed, and commit on " + branch + " with `git add` and `git commit`; " +
		"do not push, switch branches or change files outside this directory. Change nothing the findings do not ask for. " +
		"Do not run `bfc claim`, `bfc handoff` or `bfc review`, and never take a Gate (submit, approve, request-changes, withdraw, close, done) or acknowledge. " +
		"bfc merges your commits into the plan branch and reviews it again. End your answer with a short summary of what you changed."
}

// reviewSetup is what a Change review needs: the plan, its branch and the
// settings of the two kinds of session.
type reviewSetup struct {
	s       *store.Store
	plan    index.Plan
	branch  string // the plan branch, local
	remote  string
	agent   claude.Agent
	command string
	// fixModel runs the fix sessions, the model of the Tasks; reviewModel
	// the reviewer, the strongest of claude.models (ADR 0040, ADR 0041).
	fixModel, reviewModel string
	run                   runDir
	base                  string // the ref the change is reviewed against
}

// newReviewSetup resolves the plan and checks that it has a local plan
// branch to review. base names the ref to review against, "" for the
// default branch.
func newReviewSetup(ctx context.Context, cmd *cobra.Command, query, base string) (reviewSetup, error) {
	s, err := openPlans(cmd, forWriting)
	if err != nil {
		return reviewSetup{}, err
	}
	v, err := resolvePlan(ctx, s, query)
	if err != nil {
		return reviewSetup{}, err
	}
	if err := core.CheckWritable(v.Status); err != nil {
		return reviewSetup{}, err
	}
	remote, err := syncRemote(s, "", false)
	if err != nil {
		remote = "" // local mode has no remote
	}
	b, err := planBranch(ctx, s, v, remote)
	if err != nil {
		return reviewSetup{}, err
	}
	if b.kind != localBranch {
		return reviewSetup{}, fmt.Errorf("%s has no local branch with its change; bfc start %s switches to it, or bfc run %s makes it", v.ShortID, v.ShortID, v.ShortID)
	}
	cfg, found, err := readConfig(s)
	if err != nil {
		return reviewSetup{}, err
	}
	command := config.DefaultClaudeCommand
	var fixModel, reviewModel string
	if found {
		command, fixModel, reviewModel = cfg.Command(), cfg.Model(), cfg.StrongestModel()
	}
	if base == "" {
		if base, err = s.BaseBranch(ctx, remote); err != nil {
			return reviewSetup{}, err
		}
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return reviewSetup{}, err
	}
	return reviewSetup{
		s: s, plan: v, branch: b.name, remote: remote, command: command,
		// The reviewer must start from inside Claude Code too: bfc review is
		// what the pasted prompt's agent runs.
		agent:    claude.New(claude.Options{Command: command, Env: extraEnv(cmd), Unset: []string{agentEnv}}),
		fixModel: fixModel, reviewModel: reviewModel, run: d, base: base,
	}, nil
}

// reviewResult is how a Change review ended.
type reviewResult struct {
	// Rounds are the reviews this call wrote, oldest first.
	Rounds []core.ChangeReview
	// Passed: the newest round has no blocking Review findings.
	Passed bool
	// Blocked: blocking Review findings remain and no fix round is left, or
	// the call was asked to leave the fixing to the caller.
	Blocked bool
	// FixesLeft is false when the last round was the final one.
	FixesLeft bool
	// Stopped says why the review could not go on, "" when it ended by
	// itself; the work it leaves is named in it.
	Stopped string
}

// changeReviewRun is one call of the Change review: rounds until a pass, the
// last round or a stop.
type changeReviewRun struct {
	ctx   context.Context
	cmd   *cobra.Command
	setup reviewSetup
	// noFix leaves the blocking Review findings to the caller: it reviews
	// once and writes the round.
	noFix bool
	// mayStart is asked before each session, nil for a review by hand. It waits
	// until the session may start; done gives back what it took, when the
	// session ended. Its error ends the call.
	mayStart func() (done func(), err error)
	// answers makes what gets each Event of a session, nil for a review by hand.
	answers func() func(agent.Event)
	// say gets each line of progress; nil prints nothing.
	say func(format string, a ...any)
	// idle releases what the caller holds while a session runs, and resume
	// takes it again; nil for a review by hand.
	idle func() (resume func())
}

// session runs the turn with what the caller holds released.
func (r *changeReviewRun) session(turn checkTurn, progress func(agent.Event)) (string, error) {
	if r.idle != nil {
		defer r.idle()()
	}
	return turn.run(r.ctx, progress)
}

func (r *changeReviewRun) tell(format string, a ...any) {
	if r.say != nil {
		r.say(format, a...)
	}
}

// reviewWorktree is the worktree of the review, beside the worktrees of the
// plan's Tasks (ADR 0040, ADR 0048).
func (r *changeReviewRun) reviewWorktree() (store.TaskWorktree, error) {
	p, err := r.setup.s.TaskWorktreePath(r.ctx, r.setup.plan.ShortID, store.ReviewWorktree)
	if err != nil {
		return store.TaskWorktree{}, err
	}
	return store.TaskWorktree{Path: p, ShortID: r.setup.plan.ShortID, Task: store.ReviewWorktree, Branch: core.ReviewBranchName(r.setup.branch)}, nil
}

// freshWorktree makes the review's worktree at the tip of the plan branch.
// One that an earlier call left is removed when it has no changes and
// nothing the plan branch lacks; otherwise it holds work that must not be
// lost, and the call stops (stopped is why).
func (r *changeReviewRun) freshWorktree() (wt store.TaskWorktree, stopped string, err error) {
	s := r.setup.s
	if _, err := s.MoveLegacyTaskWorktree(r.ctx, r.setup.plan.ShortID, store.ReviewWorktree); err != nil {
		return wt, "", err
	}
	wt, err = r.reviewWorktree()
	if err != nil {
		return wt, "", err
	}
	has, err := s.HasBranch(r.ctx, wt.Branch)
	if err != nil {
		return wt, "", err
	}
	if has {
		if stop, err := r.leftoverWork(wt); err != nil || stop != "" {
			return wt, stop, err
		}
		if _, err := s.RemoveTaskWorktree(r.ctx, wt); err != nil {
			return wt, "", err
		}
	}
	if _, err := s.AddTaskWorktree(r.ctx, r.setup.plan.ShortID, store.ReviewWorktree, wt.Branch, r.setup.branch); err != nil {
		return wt, "", err
	}
	return wt, "", nil
}

// leftoverWork says why the review's worktree and branch cannot be removed:
// uncommitted changes, or commits the plan branch does not have.
func (r *changeReviewRun) leftoverWork(wt store.TaskWorktree) (string, error) {
	changes, err := r.setup.s.HasChanges(r.ctx, wt)
	if err != nil {
		return "", err
	}
	if changes {
		return "the review worktree " + osPath(wt.Path) + " has uncommitted changes: commit or discard them, then run bfc review " + r.setup.plan.ShortID + " again.", nil
	}
	merged, err := r.setup.s.IsAncestor(r.ctx, "refs/heads/"+wt.Branch, "refs/heads/"+r.setup.branch)
	if err != nil {
		return "", err
	}
	if !merged {
		return "the branch " + wt.Branch + " holds commits that " + r.setup.branch + " lacks: merge them (git merge " + wt.Branch + " on the plan branch), then run bfc review " + r.setup.plan.ShortID + " again.", nil
	}
	return "", nil
}

// dropWorktree removes the review's worktree and branch when they hold
// nothing the plan branch lacks. It never loses work: a failure leaves them.
func (r *changeReviewRun) dropWorktree() {
	ctx := context.WithoutCancel(r.ctx)
	wt, err := r.reviewWorktree()
	if err != nil {
		return
	}
	if has, err := r.setup.s.HasBranch(ctx, wt.Branch); err != nil || !has {
		return
	}
	probe := *r
	probe.ctx = ctx
	if stop, err := probe.leftoverWork(wt); err != nil || stop != "" {
		return
	}
	_, _ = r.setup.s.RemoveTaskWorktree(ctx, wt)
}

// run reviews the plan branch and, while blocking Review findings remain and
// a fix round is left, has a fix session answer them and reviews again.
func (r *changeReviewRun) run() (reviewResult, error) {
	var res reviewResult
	defer r.dropWorktree()
	if !r.noFix {
		if stopped, err := r.goOn(); err != nil || stopped != "" {
			res.Stopped = stopped
			return res, err
		}
	}
	for {
		round, prev, err := r.nextRound()
		if err != nil {
			return res, err
		}
		wt, stopped, err := r.freshWorktree()
		if err != nil || stopped != "" {
			res.Stopped = stopped
			return res, err
		}
		review, err := r.reviewOnce(round, prev, wt)
		if review.ID != (ulid.ULID{}) {
			res.Rounds = append(res.Rounds, review)
		}
		if err != nil {
			return res, err
		}
		if review.Verdict == core.VerdictPass {
			res.Passed = true
			return res, nil
		}
		res.FixesLeft = core.FixAllowed(round)
		// The recorded reviews set the round, but readReviews skips a file it
		// cannot parse; counting this call's own rounds ends the loop anyway.
		if r.noFix || !res.FixesLeft || len(res.Rounds) > core.MaxFixRounds {
			res.Blocked = true
			return res, nil
		}
		r.tell("round %d of %s has %d blocking Review findings; a fix session answers them.", round, r.setup.plan.ShortID, len(review.Blocking()))
		if res.Stopped, err = r.fix(review, wt, ""); err != nil || res.Stopped != "" {
			return res, err
		}
	}
}

// nextRound returns the round of the next review and the previous round's
// review when the plan has been fixed since it.
func (r *changeReviewRun) nextRound() (int, *core.ChangeReview, error) {
	rs, err := readReviews(r.ctx, r.setup.s, r.setup.plan.ID)
	if err != nil {
		return 0, nil, err
	}
	round := core.NextReviewRound(rs)
	if round == 1 {
		return 1, nil, nil
	}
	for i := len(rs) - 1; i >= 0; i-- {
		if rs[i].Verdict == core.VerdictBlocking {
			prev := rs[i]
			return round, &prev, nil
		}
	}
	return round, nil, nil
}

// reviewOnce runs the reviewer on the plan branch and writes the round. An
// answer that cannot be read is a failed round: it is written as such and
// returned with the error.
func (r *changeReviewRun) reviewOnce(round int, prev *core.ChangeReview, wt store.TaskWorktree) (core.ChangeReview, error) {
	s, short := r.setup.s, r.setup.plan.ShortID
	head, err := s.Commit(r.ctx, "refs/heads/"+r.setup.branch)
	if err != nil {
		return core.ChangeReview{}, err
	}
	base, err := s.MergeBase(r.ctx, r.setup.base, head)
	if err != nil {
		return core.ChangeReview{}, fmt.Errorf("the base %s and %s have no common commit: %w", r.setup.base, r.setup.branch, err)
	}
	v, err := loadPlan(r.ctx, s, r.setup.plan.ID)
	if err != nil {
		return core.ChangeReview{}, err
	}
	blob, err := s.ObjectID(r.ctx, core.PlanDir(v.ID)+"/plan.md")
	if err != nil {
		return core.ChangeReview{}, fmt.Errorf("%s has no plan.md to review against: %w", short, err)
	}
	r.tell("round %d: reviewing %s (%s) against %s on %s", round, r.setup.branch, head[:min(len(head), 10)], r.setup.base, modelName(r.setup.reviewModel))
	turn := checkTurn{
		agent:    r.setup.agent,
		task:     changeReviewTask(short, head, base, prev, r.setup.reviewModel, wt.Path),
		work:     work{role: roleReview, plan: short},
		sessions: sessionsOf(r.ctx, s),
		Log:      r.log(fmt.Sprintf("review-%d", round)),
	}
	done, err := r.allowed()
	if err != nil {
		return core.ChangeReview{}, err
	}
	result, runErr := r.session(turn, r.heard())
	done()
	if r.ctx.Err() != nil {
		return core.ChangeReview{}, r.ctx.Err()
	}
	if limited(runErr) != nil {
		return core.ChangeReview{}, runErr // nobody reviewed: that is no round
	}
	rev := core.ChangeReview{
		Agent: claude.Name, Model: r.setup.reviewModel, Round: round,
		Head: head, Base: base, PlanBlob: blob,
	}
	var answer core.ReviewAnswer
	if runErr == nil {
		answer, runErr = core.ParseReviewAnswer(result)
		if runErr != nil {
			runErr = fmt.Errorf("the reviewer's answer cannot be read: %w", runErr)
		}
	} else {
		runErr = fmt.Errorf("the reviewer failed: %w", runErr)
	}
	if runErr != nil {
		rev.Verdict, rev.Summary = core.VerdictFailed, runErr.Error()
		stored, err := r.record(v, rev)
		if err != nil {
			return core.ChangeReview{}, errors.Join(runErr, err)
		}
		r.tell("round %d failed: %v; its log is %s", round, runErr, turn.Log)
		return stored, fmt.Errorf("%s: round %d of the Change review failed: %w", short, round, runErr)
	}
	rev.Verdict, rev.Summary, rev.Findings = answer.Verdict, answer.Summary, answer.Findings
	stored, err := r.record(v, rev)
	if err != nil {
		return core.ChangeReview{}, err
	}
	r.tell("round %d: %s, %d blocking and %d advice", round, stored.Verdict, len(stored.Blocking()), len(stored.Findings)-len(stored.Blocking()))
	return stored, nil
}

func modelName(m string) string {
	if m == "" {
		return "the default model"
	}
	return m
}

// log is the log file of a session of this review, beside the runner's logs.
func (r *changeReviewRun) log(name string) string {
	return filepath.Join(r.setup.run.plan(r.setup.plan.ShortID), name+".log")
}

// record writes the round as reviews/<ULID>.md in one commit, as the git
// author, and shares it. A round that cannot be shared is written all the
// same, and the error says to run bfc push.
func (r *changeReviewRun) record(v index.Plan, rev core.ChangeReview) (core.ChangeReview, error) {
	s := r.setup.s
	ctx := context.WithoutCancel(r.ctx)
	actor, err := currentUser(ctx, s)
	if err != nil {
		return core.ChangeReview{}, err
	}
	now := time.Now()
	ids, err := eventIDs(ctx, s, v.ID, now)
	if err != nil {
		return core.ChangeReview{}, err
	}
	rev.ID, rev.Author, rev.At = ids.Next(), actor, now
	files := map[string][]byte{core.ReviewPath(v.ID, rev.ID): core.EncodeChangeReview(rev)}
	if _, err := s.Write(ctx, fmt.Sprintf("bfc review %s round %d", v.ShortID, rev.Round), files); err != nil {
		return core.ChangeReview{}, err
	}
	afterWrite(ctx)
	if set, err := syncSettings(s); err != nil || set.local {
		return rev, err
	} else if _, err := s.Push(ctx, set.remote); err != nil {
		return rev, fmt.Errorf("the review is written in this clone but not shared; run bfc push to share it: %w", syncError(r.cmd, s, err))
	}
	return rev, nil
}

// fix runs the fix session on the first model in the review's worktree and
// merges its commits into the plan branch in memory, as a Task's are
// (ADR 0036). stopped says why it could not.
// session is that of a fix session which a limit refused, "" to start one.
func (r *changeReviewRun) fix(rev core.ChangeReview, wt store.TaskWorktree, session string) (stopped string, err error) {
	s, short, plan := r.setup.s, r.setup.plan.ShortID, r.setup.branch
	turn := checkTurn{
		agent:    r.setup.agent,
		task:     reviewFixTask(short, rev.Round, wt.Branch, plan, rev.Blocking(), r.setup.fixModel, wt.Path),
		work:     work{role: roleReviewFix, plan: short},
		sessions: sessionsOf(r.ctx, s),
		Log:      r.log(fmt.Sprintf("review-fix-%d", rev.Round)),
	}
	refused := waitingFix{Review: rev.ID.String(), Session: session}
	began, acted := false, false
	var heard func(agent.Event)
	look := func(e agent.Event) {
		if e.Session != "" {
			refused.Session = e.Session
		}
		if heard != nil {
			heard(e)
		}
		acted = acted || e.Kind == agent.ToolUse || e.Kind == agent.Result
	}
	r.tell("fix round %d on %s in %s", rev.Round, wt.Branch, osPath(wt.Path))
	var done func()
	if done, err = r.allowed(); err == nil {
		began, heard = true, r.heard()
		first := turn
		if session != "" {
			first.task.Session = session
			first.task.Prompt = "This session was interrupted before the Review findings were fixed. Continue where you left off with the same rules: check `git status` and `git log`, fix what is left, run the checks and commit."
		}
		_, err = r.session(first, look)
		done()
		if session != "" && err != nil && limited(err) == nil && !acted && r.ctx.Err() == nil {
			r.tell("the fix session could not be resumed (%v); starting a new one", err)
			if done, err = r.allowed(); err == nil {
				_, err = r.session(turn, look)
				done()
			}
		}
	}
	if limited(err) != nil || errors.Is(err, errHeld) {
		// The next call goes on with this session and what it changed.
		return "", errors.Join(err, writeJSON(r.waitingFixFile(), refused))
	}
	if err != nil && r.ctx.Err() != nil {
		if !began || isFile(r.waitingFixFile()) {
			// Interrupted while it waited or went on: it is not finished yet.
			_ = writeJSON(r.waitingFixFile(), refused)
		}
		return "", r.ctx.Err()
	}
	_ = os.Remove(r.waitingFixFile())
	if err != nil {
		return "", fmt.Errorf("the fix session of round %d failed: %w; its worktree %s stays", rev.Round, err, osPath(wt.Path))
	}
	changes, err := s.HasChanges(r.ctx, wt)
	if err != nil {
		return "", err
	}
	if changes {
		return "the fix session left uncommitted changes in " + osPath(wt.Path) + ": commit or discard them, then run bfc review " + short + " again.", nil
	}
	if empty, err := s.IsAncestor(r.ctx, "refs/heads/"+wt.Branch, "refs/heads/"+plan); err != nil {
		return "", err
	} else if empty {
		return "the fix session made no commit on " + wt.Branch + ", so the blocking Review findings of round " + fmt.Sprint(rev.Round) + " stand.", nil
	}
	res, err := s.MergeBranch(r.ctx, plan, wt.Branch, "Merge the fixes of round "+fmt.Sprint(rev.Round)+" of the Change review of "+short)
	switch {
	case err != nil:
		return "", err
	case res.HeldBy != "":
		return plan + " is checked out in " + osPath(res.HeldBy) + ", so the fixes stay on " + wt.Branch + ": switch that checkout to another branch or run git merge " + wt.Branch + " there, then run bfc review " + short + " again.", nil
	case len(res.Conflicts) > 0:
		return "the fixes on " + wt.Branch + " conflict with " + plan + " in " + strings.Join(res.Conflicts, ", ") + "; their worktree " + osPath(wt.Path) + " stays.", nil
	}
	r.tell("the fixes of round %d are merged into %s", rev.Round, plan)
	return "", nil
}

func (r *changeReviewRun) heard() func(agent.Event) {
	if r.answers == nil {
		return nil
	}
	return r.answers()
}

func (r *changeReviewRun) allowed() (done func(), err error) {
	if r.mayStart == nil {
		return func() {}, nil
	}
	return r.mayStart()
}

// waitingFix is a fix session that a limit refused: the review whose findings
// it answers, and its session, "" when none began.
type waitingFix struct {
	Review  string `json:"review"`
	Session string `json:"session,omitempty"`
}

func (r *changeReviewRun) waitingFixFile() string {
	return filepath.Join(r.setup.run.plan(r.setup.plan.ShortID), "review-fix.json")
}

// goOn ends the fix session that a limit refused, with the changes it left. It
// does nothing without one, or when its review is not the newest any more.
func (r *changeReviewRun) goOn() (stopped string, err error) {
	data, err := os.ReadFile(r.waitingFixFile())
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	var fix waitingFix
	if err == nil {
		err = json.Unmarshal(data, &fix)
	}
	if err != nil {
		return "", err
	}
	rs, err := readReviews(r.ctx, r.setup.s, r.setup.plan.ID)
	if err != nil {
		return "", err
	}
	if len(rs) == 0 || rs[len(rs)-1].ID.String() != fix.Review {
		return "", os.Remove(r.waitingFixFile())
	}
	wt, err := r.reviewWorktree()
	if err != nil {
		return "", err
	}
	// Without a change the worktree went with the call before.
	if has, err := r.setup.s.HasBranch(r.ctx, wt.Branch); err != nil {
		return "", err
	} else if !has {
		if wt, stopped, err = r.freshWorktree(); err != nil || stopped != "" {
			return stopped, err
		}
	}
	return r.fix(rs[len(rs)-1], wt, fix.Session)
}

// readReviews returns the Change reviews of a plan in ULID order. A file
// that cannot be read as a review is skipped.
func readReviews(ctx context.Context, s *store.Store, plan ulid.ULID) ([]core.ChangeReview, error) {
	files, err := readPlanFiles(ctx, s, plan, "reviews", ".md")
	if err != nil {
		return nil, err
	}
	var rs []core.ChangeReview
	for _, f := range files {
		if r, err := core.ParseChangeReview(f.id, f.data); err == nil {
			rs = append(rs, r)
		}
	}
	return rs, nil
}

// reviewJSON is the --json shape of a Change review, documented in
// docs/design.md.
type reviewJSON struct {
	ID       string               `json:"id"`
	Plan     string               `json:"plan"`
	ShortID  string               `json:"short_id"`
	Round    int                  `json:"round"`
	Verdict  string               `json:"verdict"`
	Author   core.Person          `json:"author"`
	At       string               `json:"at"`
	Agent    string               `json:"agent,omitempty"`
	Model    string               `json:"model,omitempty"`
	Head     string               `json:"head_sha"`
	Base     string               `json:"base_sha"`
	Findings []core.ReviewFinding `json:"findings"`
	Summary  string               `json:"summary"`
}

func toReviewJSON(v index.Plan, r core.ChangeReview) reviewJSON {
	fs := r.Findings
	if fs == nil {
		fs = []core.ReviewFinding{}
	}
	return reviewJSON{
		ID: r.ID.String(), Plan: v.ID.String(), ShortID: v.ShortID, Round: r.Round, Verdict: r.Verdict, Author: r.Author,
		At: r.At.UTC().Format(time.RFC3339), Agent: r.Agent, Model: r.Model, Head: r.Head, Base: r.Base, Findings: fs, Summary: r.Summary,
	}
}

// writeReviews prints the Change reviews of a plan for bfc show: each round
// with its verdict and its Review findings.
func writeReviews(b *strings.Builder, rs []core.ChangeReview) {
	if len(rs) == 0 {
		return
	}
	b.WriteString("\n--- Change reviews ---\n")
	for _, r := range rs {
		who := orDash(r.Model)
		fmt.Fprintf(b, "Round %d  %s  %s  %s  %s\n", r.Round, r.Verdict, r.ID, who, r.At.UTC().Format("2006-01-02 15:04"))
		for _, line := range strings.Split(r.Summary, "\n") {
			b.WriteString(strings.TrimRight("  "+line, " ") + "\n")
		}
		for _, f := range r.Findings {
			fmt.Fprintf(b, "  %s  %s%s\n", f.Severity, findingPlace(f), firstLine(f.Text))
		}
	}
}

// reviewOutputJSON is the --json shape of bfc review.
type reviewOutputJSON struct {
	Plan    string       `json:"plan"`
	ShortID string       `json:"short_id"`
	Result  string       `json:"result"` // pass, blocking, stopped or failed
	Stopped string       `json:"stopped,omitempty"`
	Rounds  []reviewJSON `json:"rounds"`
}

func newChangeReviewCmd() *cobra.Command {
	var asJSON, noFix bool
	var base string
	cmd := &cobra.Command{
		Use:   "review <id> [--no-fix] [--base <ref>] [--json]",
		Short: "Review the change of a plan with a reviewer that never saw it (Change review)",
		Long: `Runs a Change review of the plan branch (ADR 0040): a new Claude Code session
on the strongest model of claude.models, which never saw the work. It reads
plan.md with its acceptance criteria, the Handoffs with their Evidence and the
diff of the plan branch against its base (the default branch, or --base), with
Read, Grep, Glob and the read-only git commands only. bfc writes its verdict
and its Review findings, each blocking or advice, to reviews/<ULID>.md of the
plan, and shares it.

A review without blocking Review findings passes, and the command ends
successfully. With blocking findings, a fix session on the first model works in
~/.beforecode/worktrees/<clone>/<Short ID>/review on the branch <plan branch>--review;
bfc merges its commits into the plan branch and reviews again, which reads what
changed since the previous round. After 3 fix rounds the plan is Blocked and the
command fails with the last round's findings. --no-fix reviews once and leaves the
fixing to you: the command fails when a finding is blocking. An answer that
cannot be read is a failed round.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runChangeReview(cmd, args[0], base, noFix, asJSON)
		},
	}
	cmd.Flags().BoolVar(&noFix, "no-fix", false, "review once; do not start a fix session for blocking Review findings")
	cmd.Flags().StringVar(&base, "base", "", "the ref the change is reviewed against (default: the default branch)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the result as JSON for scripts and agents")
	return cmd
}

func runChangeReview(cmd *cobra.Command, query, base string, noFix, asJSON bool) error {
	ctx := cmd.Context()
	su, err := newReviewSetup(ctx, cmd, query, base)
	if err != nil {
		return err
	}
	progress := cmd.ErrOrStderr()
	r := &changeReviewRun{ctx: ctx, cmd: cmd, setup: su, noFix: noFix, say: func(format string, a ...any) {
		_, _ = fmt.Fprintf(progress, format+"\n", a...)
	}}
	res, runErr := r.run()
	if asJSON {
		if err := printReviewJSON(cmd.OutOrStdout(), su, res, runErr); err != nil {
			return err
		}
	} else {
		printReview(cmd.OutOrStdout(), su.plan.ShortID, res)
	}
	switch {
	case runErr != nil:
		return runErr
	case res.Stopped != "":
		return errors.New(res.Stopped)
	case res.Blocked:
		return blockedError(su.plan.ShortID, res)
	}
	return nil
}

// blockedError is the error of a review that ended with blocking Review
// findings.
func blockedError(short string, res reviewResult) error {
	last := res.Rounds[len(res.Rounds)-1]
	if res.FixesLeft {
		return fmt.Errorf("%s has %d blocking Review findings in round %d; fix them and run bfc review %s again", short, len(last.Blocking()), last.Round, short)
	}
	return fmt.Errorf("%s is Blocked: round %d of the Change review still has %d blocking Review findings after %d fix rounds, and a person decides", short, last.Round, len(last.Blocking()), core.MaxFixRounds)
}

func reviewResultName(res reviewResult, runErr error) string {
	switch {
	case runErr != nil:
		return core.VerdictFailed
	case res.Stopped != "":
		return "stopped"
	case res.Passed:
		return core.VerdictPass
	}
	return core.VerdictBlocking
}

func printReviewJSON(w io.Writer, su reviewSetup, res reviewResult, runErr error) error {
	out := reviewOutputJSON{Plan: su.plan.ID.String(), ShortID: su.plan.ShortID, Result: reviewResultName(res, runErr), Stopped: res.Stopped, Rounds: []reviewJSON{}}
	for _, r := range res.Rounds {
		out.Rounds = append(out.Rounds, toReviewJSON(su.plan, r))
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func printReview(w io.Writer, short string, res reviewResult) {
	var b strings.Builder
	for _, r := range res.Rounds {
		fmt.Fprintf(&b, "Round %d of %s: %s (%s)\n", r.Round, short, r.Verdict, r.ID)
		for _, line := range strings.Split(r.Summary, "\n") {
			b.WriteString(strings.TrimRight("  "+line, " ") + "\n")
		}
		for _, f := range r.Findings {
			fmt.Fprintf(&b, "  %s  %s%s\n", f.Severity, findingPlace(f), firstLine(f.Text))
		}
	}
	if len(res.Rounds) == 0 {
		b.WriteString("No round was run.\n")
	}
	_, _ = io.WriteString(w, b.String())
}

func changeReviewTask(short, head, base string, prev *core.ChangeReview, model, dir string) agent.Task {
	return agent.Task{Prompt: reviewPrompt(short, head, base, prev), AllowedTools: reviewTools, PermissionMode: judgeMode, Model: model, Dir: dir}
}

func reviewFixTask(short string, round int, branch, plan string, findings []core.ReviewFinding, model, dir string) agent.Task {
	return agent.Task{Prompt: fixPrompt(short, round, branch, plan, findings), AllowedTools: implementTools, PermissionMode: implementMode, Model: model, Dir: dir, Env: []string{runMark(short, roleReviewFix)}}
}
