package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is the process of a Crewmate for a question (ADR 0060): one turn
// of its session, with those that words and a missing report add, and then it
// ends. It is no work of the runner, which schedules the Tasks of plans.

func newCrewWorkCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "work <crew-ID>",
		Short:  "The process of a crewmate for a question; bfc crew spawn and steer start it",
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !store.IsCrewID(args[0]) {
				return fmt.Errorf("%q is not the ID of a crewmate for a question", args[0])
			}
			if !byPerson(cmd) {
				return errors.New("bfc crew work is started by bfc crew spawn and bfc crew steer")
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer stop()
			return workQuestion(ctx, cmd, args[0])
		},
	}
}

// workQuestion works on the question until its turn ended.
func workQuestion(ctx context.Context, cmd *cobra.Command, id string) error {
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return err
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return err
	}
	if _, ok := d.readQuestion(id); !ok {
		return noCrewmate(id)
	}
	// The process of the turn before may still be ending.
	var lock *runLock
	for deadline := time.Now().Add(staleAfter + heartbeat); lock == nil; {
		if lock, _, err = d.questionRun(id).acquire(os.Getpid(), staleAfter); err != nil {
			return err
		}
		if lock == nil {
			if time.Now().After(deadline) {
				return fmt.Errorf("another process works on %s", id)
			}
			time.Sleep(stopPoll / 2)
		}
	}
	defer lock.release()
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	lock.keepAlive(ctx, heartbeat, func() { cancel(errLockLost) })
	go func() {
		tick := time.NewTicker(stopPoll)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if isFile(d.halt(questionDir, id)) {
					cancel(errHalted)
					return
				}
			}
		}
	}()
	command, model, err := claudeSettings(s)
	if err != nil {
		return err
	}
	w := &implementWork{ctx: ctx, cmd: cmd, s: s, dir: d, out: cmd.OutOrStdout(), su: implementSetup{
		agent: claude.New(claude.Options{Command: command, Env: extraEnv(cmd)}), model: model, plan: index.Plan{ShortID: questionDir},
	}}
	if err := w.useLog(id); err != nil {
		return err
	}
	defer w.closeLog()
	w.token = lock.token
	defer func() { _ = errors.Join(d.leaveRoom(id), w.endTry(id)) }()
	for {
		held, err := w.waitAtLimit(id)
		if held {
			w.say("%s", d.limitLine(id))
			return nil
		}
		if err == nil {
			held, err = w.waitForRoom(id, w.token)
		}
		if w.ctx.Err() != nil {
			return w.questionInterrupted(id)
		}
		if err != nil {
			return err
		}
		if held {
			continue // the limit was reached meanwhile
		}
		w.limited = false
		if err := w.runQuestion(id); err != nil || !w.limited || !d.autoResume() {
			return err
		}
		// It waits for its turn again, with the room given back.
		if err := d.leaveRoom(id); err != nil {
			return err
		}
	}
}

// runQuestion is runTask for a question: there is no Claim to take, nothing to
// merge and nobody to hand it to.
func (w *implementWork) runQuestion(id string) error {
	rec, _ := w.dir.readQuestion(id)
	state, _ := w.dir.questionState(id, rec, time.Now())
	if state != crewWorking {
		return nil // it was stopped or closed before its session began
	}
	w.question = rec.Question
	fetched := ""
	if rec.Worktree == "" {
		wt, note, err := w.questionWorktree(id, rec.Question.Plan)
		if err != nil {
			if w.ctx.Err() != nil {
				return w.questionInterrupted(id)
			}
			w.say("%s has no worktree: %v", id, err)
			_, err = w.endQuestion(id, crewReport{Kind: reportStuck, By: byBfc, Text: "bfc could not make its worktree: " + err.Error()}, true)
			return err
		}
		rec.Worktree, fetched = wt.Path, note
		if rec.Model == "" {
			rec.Model = w.su.model
		}
		if err := w.dir.writeRecord(questionDir, id, rec); err != nil {
			return err
		}
		w.say("%s works in %s %s", id, osPath(wt.Path), note)
	}
	task := questionTask("", id, rec.Model, filepath.FromSlash(rec.Worktree))
	fresh := func(more string) agent.Task {
		t := task
		where := fetched
		if where == "" {
			where = "with what an earlier session did there"
		}
		t.Prompt = questionPrompt(*rec.Question, where)
		for _, r := range w.dir.reports(questionDir, id, "") {
			t.Prompt += "\n\nAn earlier session reported " + r.Kind + ":\n" + r.Text
		}
		if more != "" {
			t.Prompt += "\n\n" + more
		}
		return t
	}
	seen := ""
	// turn is one turn of the session, or of a new one when it cannot go on.
	turn := func(prompt string) error {
		if last, ok := w.dir.newestReport(questionDir, id); ok {
			seen = last.ID
		}
		if r, _ := w.dir.readRecord(questionDir, id); r.Session != "" {
			t := task
			t.Session, t.Prompt = r.Session, prompt
			_, failed, err := w.session(t, id)
			if !failed {
				return err
			}
			w.say("%s could not resume its session (%v); starting a new one.", id, err)
		}
		_, _, err := w.session(fresh(prompt), id)
		return err
	}
	prompt := ""
	if len(w.dir.unread(questionDir, id)) == 0 && rec.Session != "" {
		prompt = "This session was interrupted before you reported. Go on where you left off with the same rules, and end the turn with one report: " + questionReports
	}
	sentBack := false
	for {
		err := turn(prompt)
		limit := limited(err)
		switch {
		case errors.Is(err, agent.ErrMaxCost):
			b, berr := budgetOf(w.ctx, w.s, w.dir, questionDir, id)
			if berr == nil {
				berr = w.dir.stopAtLimit(questionDir, id, id, b)
			}
			if berr == nil {
				w.say("%s reached its cost limit (%s): %s allows more.", id, b, allowCommand(id))
			}
			return berr
		case w.ctx.Err() != nil:
			return w.questionInterrupted(id)
		case errors.Is(err, agent.ErrSpendLimit):
			if err := w.dir.stopAtSpend(questionDir, id, id, limit); err != nil {
				return err
			}
			w.say("%s was refused: %s. Its credits are used up or a spending cap is reached; words start it again.", id, strings.TrimSuffix(limit.Message, "."))
			return nil
		case limit != nil:
			halted, err := w.atUsageLimit(questionDir, id, limit)
			if halted {
				_, _, err = w.dir.settleHalt(questionDir, id, id)
			}
			w.limited = !halted
			return err
		case errors.Is(err, errNoBudget):
			// No process may start: it is interrupted, and words start it again
			// once the file is right.
			w.say("%s does not go on: %v", id, err)
			return err
		}
		var rep crewReport
		for _, r := range w.dir.reports(questionDir, id, seen) {
			if r.By != byBfc {
				rep = r
				w.say("%s reports %s: %s", id, r.Kind, r.Text)
			}
		}
		switch {
		case err != nil:
			rep = crewReport{Kind: reportStuck, By: byBfc, Text: "The session ended with an error: " + err.Error()}
		case rep.Kind == "" && !sentBack:
			sentBack = true
			w.say("%s gets one more turn: its session ended without a report", id)
			prompt = "Your turn ended without a report, so nobody hears what you found. End this turn with one report: " + questionReports
			continue
		case rep.Kind == "":
			rep = crewReport{Kind: reportStuck, By: byBfc, Text: "The session ended without a report."}
		}
		words, eerr := w.endQuestion(id, rep, err != nil)
		if eerr != nil || !words {
			return eerr
		}
		w.say("%s reads the words that came as its turn ended", id)
		prompt, sentBack = "", false
	}
}

// questionInterrupted ends the work after a stop, which keeps everything, or
// after the end of this process, which leaves the Crewmate interrupted.
func (w *implementWork) questionInterrupted(id string) error {
	if !errors.Is(context.Cause(w.ctx), errHalted) {
		line := w.dir.waitsInterrupted(id, id)
		if line == "" {
			line = id + " is interrupted; words start it again."
		}
		w.say("%s", line)
		return context.Cause(w.ctx)
	}
	st, stopped, err := w.dir.settleHalt(questionDir, id, id)
	if err == nil && stopped {
		w.say("%s was stopped by %s; its session and its worktree stay.", id, senderName(st.By))
	}
	return err
}

// endQuestion ends the turn with the report: the Crewmate answered or is stuck.
// words says that someone said something to it first, so that it goes on; a
// session that failed may fail on them too.
func (w *implementWork) endQuestion(id string, rep crewReport, failed bool) (words bool, err error) {
	halted := false
	err = w.dir.locked(questionDir, id, func() error {
		if halted = isFile(w.dir.halt(questionDir, id)); halted {
			return nil
		}
		if words = !failed && len(w.dir.unread(questionDir, id)) > 0; words {
			return nil
		}
		if rep.By == byBfc {
			rep.Claim = id
			if rep, err = w.dir.addReport(questionDir, id, rep); err != nil {
				return err
			}
		}
		w.dir.takeWake(questionDir, id)
		if rep.Kind == reportAnswer {
			return writeJSON(w.dir.answeredMark(questionDir, id), rep)
		}
		return writeJSON(w.dir.stuckMark(questionDir, id), rep)
	})
	if halted {
		_, _, err = w.dir.settleHalt(questionDir, id, id)
		return false, err
	}
	return words, err
}

// fetchWait is how long the fetch before a question may take.
const fetchWait = time.Minute

// questionWorktree makes the worktree of the question: at the newest commit of
// the plan's branch, or of the default branch as the remote has it. where says
// that in the prompt, also when the remote could not be asked.
func (w *implementWork) questionWorktree(id, plan string) (wt store.CrewWorktree, where string, err error) {
	git := repoGit{w.ctx, w.s.Root(), append(w.s.Environ(), "GIT_TERMINAL_PROMPT=0")}
	name, ref := git.defaultBranch()
	stale := ""
	remote := ""
	if rest, ok := strings.CutPrefix(ref, "refs/remotes/"); ok {
		remote = strings.TrimSuffix(rest, "/"+name)
		ctx, cancel := context.WithTimeout(w.ctx, fetchWait)
		defer cancel()
		if _, err := (repoGit{ctx, git.dir, git.env}).git("fetch", "--quiet", remote); err != nil {
			if w.ctx.Err() != nil {
				return wt, "", w.ctx.Err()
			}
			w.say("the fetch from %s failed: %v", remote, err)
			stale = "; bfc could not fetch from " + remote + ", so it may be behind"
		}
	}
	if ref == "" {
		return wt, "", errors.New("this repository has no default branch")
	}
	what := "the default branch " + name
	if plan != "" {
		v, err := resolvePlan(w.ctx, w.s, plan)
		if err != nil {
			return wt, "", err
		}
		b, err := planBranch(w.ctx, w.s, v, remote)
		if err != nil {
			return wt, "", err
		}
		if b.kind == newBranch {
			what += ", because the plan " + plan + " has no branch yet"
		} else {
			what = "the branch " + b.name + " of the plan " + plan
			if ref, err = w.newest("refs/heads/"+b.name, "refs/remotes/"+remote+"/"+b.name); err != nil {
				return wt, "", err
			}
		}
	}
	commit, err := w.s.Commit(w.ctx, ref)
	if err != nil {
		return wt, "", err
	}
	wt, err = w.s.AddCrewWorktree(w.ctx, id, commit)
	return wt, "at " + short(commit) + " of " + what + stale, err
}

// newest returns the one of the two refs that has the other's commits: that
// of the remote, unless the local one is ahead of it or the only one.
func (w *implementWork) newest(local, remote string) (string, error) {
	have := slices.DeleteFunc([]string{remote, local}, func(ref string) bool {
		_, err := w.s.Commit(w.ctx, ref)
		return err != nil
	})
	switch len(have) {
	case 0:
		return "", fmt.Errorf("neither %s nor %s exists", local, remote)
	case 1:
		return have[0], nil
	}
	if ahead, err := w.s.IsAncestor(w.ctx, remote, local); err != nil || ahead {
		return local, err
	}
	return remote, nil
}
