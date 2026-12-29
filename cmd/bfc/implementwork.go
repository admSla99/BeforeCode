package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// errStopped is the cause of a plan's context when bfc run stop asked for
// its sessions to end.
var errStopped = errors.New("stopped with bfc run stop")

// implementWork schedules dependency-ready Tasks in isolated worktrees.
// State-changing operations are serialized; only agent sessions and waits
// overlap.
type implementWork struct {
	ctx context.Context
	// owns says whether the runner still holds its lock; nil for a Crewmate for
	// a question.
	owns func() bool
	// stateMu serializes Claims, worktrees, merges, writes to the plans ref,
	// pushes and the git work after the last Task, of all the plans the runner
	// works at once. It is never held during an agent turn or a wait. nil for a
	// Crewmate for a question.
	stateMu *sync.Mutex
	cmd     *cobra.Command
	s       *store.Store
	su      implementSetup
	dir     runDir
	// out gets each line of the result as it is said; nil prints nothing.
	out io.Writer
	log *os.File
	// end is the state the work on the plan ended in, with the line that
	// says why.
	end         string
	endMsg      string
	awaitsReply bool
	// isStuck says that the Crewmate waits for the First mate.
	isStuck bool
	// limited says that the Crewmate waits at the limit of the subscription.
	limited bool
	// question is that of a Crewmate without a Task, nil for a plan.
	question *crewQuestion
	// token is that of the lock of this process.
	token string
}

// idle releases stateMu, when the work has one and the caller holds it, for
// an agent turn or a wait: the other plans go on meanwhile. resume takes it
// again.
func (w *implementWork) idle() (resume func()) {
	if w.stateMu == nil {
		return func() {}
	}
	w.stateMu.Unlock()
	return w.stateMu.Lock
}

// useLog makes the log of the next lines <Short ID>/<name>.log.
func (w *implementWork) useLog(name string) error {
	if err := os.MkdirAll(w.dir.plan(w.su.plan.ShortID), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(w.dir.plan(w.su.plan.ShortID), name+".log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	w.closeLog()
	w.log = f
	return nil
}

func (w *implementWork) closeLog() {
	if w.log != nil {
		_ = w.log.Close()
		w.log = nil
	}
}

// say adds a line to the log of the Task being worked and to the runner's
// output.
func (w *implementWork) say(format string, a ...any) {
	line := fmt.Sprintf(format, a...)
	if w.log != nil {
		writeLogLine(w.log, agent.Event{Kind: "bfc", Text: line})
	}
	if w.out != nil {
		_, _ = fmt.Fprintln(w.out, line)
	}
}

// atStep writes into the plan's state that the runner began a step after the
// last Task, for bfc work. A failure to write it stops nothing. A runner that
// lost its lock writes nothing: the next one would go on with a plan that says
// running, even one that was stopped.
func (w *implementWork) atStep(step string) {
	if lostLock(w.ctx, w.owns) {
		return
	}
	v := w.su.plan
	_ = w.dir.writeState(planState{Plan: v.ID.String(), ShortID: v.ShortID, State: runRunning, Step: step})
}

// stop ends the work on the plan in state, with the line that says why.
func (w *implementWork) stop(state, format string, a ...any) {
	w.end, w.endMsg = state, fmt.Sprintf(format, a...)
	w.say("%s", w.endMsg)
}

// run works the Tasks of the plan until none is left to run. It returns the
// error that ended it, nil when the plan is finished or waits (see end).
func (w *implementWork) run() error {
	type outcome struct {
		task, end, message string
		awaitsReply, stuck bool
		limited            bool
		err                error
	}
	done := make(chan outcome)
	attempted := map[string]bool{}
	// asked are the Tasks this run left Blocked: once their Questions are
	// answered they are claimed again, which attempted would forbid.
	asked := map[string]bool{}
	// stuck are the Tasks this run left to the First mate. When it cannot help,
	// bfc firstmate makes them Blocked, beside this process.
	stuck := map[string]bool{}
	said := map[string]bool{}
	inLine := map[string]bool{} // the Tasks that were said to wait for room
	active := 0
	// running are the Tasks whose session has not ended. Words may wake one
	// that was just stopped or gave its Task back; it is taken up only after
	// that, so that a worktree never has two sessions.
	running := map[string]bool{}
	var errs []error
	// ended are the outcomes that stopped a Task, oldest first, one per Task: a
	// Task this run takes up again leaves only what its latest session ended
	// in, and nothing once it is completed (issue #292).
	var ended []outcome
	record := func(res outcome) {
		ended = slices.DeleteFunc(ended, func(o outcome) bool { return o.task == res.task })
		if res.end != "" {
			ended = append(ended, res)
		}
	}
	// stopped are the Tasks of ended seen not completed after their stop. When
	// one is completed later, by a person, its branch is still to be merged;
	// a completed Task whose merge failed is not among them.
	stopped := map[string]bool{}
	poll := time.NewTicker(stopPoll)
	defer poll.Stop()
	// line are the Crewmates that wait for room on this computer: their Tasks
	// are not claimed for it yet, so another clone may still take them.
	var line []string
	// held are those that wait at the limit of the subscription. They wait also
	// after this run, for bfc crew resume.
	var held []string
	lock, _, err := w.dir.readLock(staleAfter)
	if err != nil {
		return err
	}
	w.token = lock.Token
	saidLimit := ""
	watch, stopWatching := context.WithCancel(w.ctx)
	problems := make(chan string)
	go w.watchRoom(watch, lock.Token, problems)
	defer func() {
		stopWatching()
		_ = w.dir.stayInLine(lock.Token, w.su.plan.ShortID, nil)
		// However the run ended, the runner lives on, and something else tries.
		if err := w.endTryOfPlan(); err != nil {
			w.say("%v", err)
		}
	}()
	for {
		w.stateMu.Lock()
		v, err := loadPlan(w.ctx, w.s, w.su.plan.ID)
		if err != nil || !core.HasWork(v.Status.State) || w.ctx.Err() != nil {
			// Sessions may take a moment to end; a try that waits for room ends now.
			for _, id := range line {
				errs = append(errs, w.endTry(id))
			}
			w.stateMu.Unlock()
			for active > 0 {
				res := <-done
				active--
				errs = append(errs, res.err)
			}
			if w.ctx.Err() != nil {
				return w.interrupted("")
			}
			if err != nil {
				return errors.Join(append(errs, err)...)
			}
			w.stop(runIdle, "%s is %s: nothing to run.", v.ShortID, v.Status.State)
			return errors.Join(errs...)
		}
		blocked, err := w.blocked(v)
		if err != nil {
			errs = append(errs, err)
		}
		for id := range stuck {
			if _, still := w.dir.stuck(v, id); still {
				continue
			}
			delete(stuck, id)
			delete(said, id)
			if waits, err := w.namesQuestion(v, id); err != nil {
				errs = append(errs, err)
			} else if waits {
				asked[id] = true
			}
		}
		for id := range asked {
			if len(blocked[id]) == 0 {
				delete(asked, id)
				delete(attempted, id)
				delete(said, id)
			}
		}
		// Recover completed branches before considering their dependents.
		for _, t := range core.TaskViews(v.Status, v.Plan) {
			if t.State != core.TaskCompleted {
				stopped[t.ID] = slices.ContainsFunc(ended, func(o outcome) bool { return o.task == t.ID })
				continue
			}
			if attempted[t.ID] && !stopped[t.ID] {
				continue
			}
			delete(stopped, t.ID)
			wt, have, e := w.worktreeOf(t.ID)
			if e != nil {
				errs = append(errs, e)
				attempted[t.ID] = true
				continue
			}
			if have {
				w.end, w.endMsg = "", ""
				stop, _, e := w.mergeAndHandOff(t.ID, wt, false, "", "")
				if stop || e != nil {
					attempted[t.ID] = true
					record(outcome{task: t.ID, end: w.end, message: w.endMsg})
					errs = append(errs, e)
					continue
				}
			}
			record(outcome{task: t.ID})
		}
		line, held = nil, nil
		for _, t := range core.TaskViews(v.Status, v.Plan) {
			if running[t.ID] {
				continue
			}
			retry := t.State == core.TaskPaused && w.dir.retryPending(v.ShortID, t.ID)
			if w.dir.takeWake(v.ShortID, t.ID) || retry {
				delete(attempted, t.ID)
				delete(said, t.ID)
			}
			if attempted[t.ID] || t.State == core.TaskCompleted || !core.DependenciesCompleted(v.Status, t.Task) {
				continue
			}
			// A Blocked Task waits for its answer; the Tasks around it go on.
			if len(blocked[t.ID]) > 0 && !retry {
				if !said[t.ID] {
					said[t.ID] = true
					w.say("%s is Blocked: %s", t.ID, awaitsAnswer(blocked[t.ID]))
				}
				continue
			}
			ready := true
			for _, id := range t.Prerequisites() {
				_, have, e := w.worktreeOf(id)
				if e != nil {
					errs = append(errs, e)
				}
				if e != nil || have {
					ready = false
					break
				}
			}
			if !ready {
				continue
			}
			if w.dir.waitsForWords(v, t.ID) {
				if !said[t.ID] {
					said[t.ID] = true
					w.say("%s", staysWaiting(w.dir, v, t.ID))
				}
				continue
			}
			_, ours := w.dir.ours(v, t.ID)
			if !t.State.Free() && !ours {
				w.say("%s is claimed by %s, not by this runner: it runs elsewhere, and its holder releases it with bfc handoff.", t.ID, t.Holder.Email)
				continue
			}
			if ours && w.dir.taskStopRequested(v.ShortID, t.ID) {
				// It has its Claim, but waits for room: no turn has to end.
				attempted[t.ID] = true
				w.releaseStopped(t.ID)
				w.dir.clearTaskStop(v.ShortID, t.ID)
				continue
			}
			id := crewName(v.ShortID, t.ID)
			if atLimit, err := w.dir.holdAtLimit(id, w.token); err != nil {
				errs = append(errs, err)
				attempted[t.ID] = true
				continue
			} else if atLimit {
				held = append(held, id)
				delete(inLine, t.ID)
				continue
			}
			if starts, err := w.dir.askRoom(id, lock.Token); err != nil {
				errs = append(errs, err)
				attempted[t.ID] = true
				continue
			} else if !starts {
				line = append(line, id)
				if !inLine[t.ID] {
					inLine[t.ID] = true
					w.say("%s %s.", t.ID, waitsForRoom)
				}
				continue
			}
			delete(inLine, t.ID)
			attempted[t.ID] = true
			record(outcome{task: t.ID})
			delete(stopped, t.ID)
			active++
			running[t.ID] = true
			child := *w
			child.log, child.end, child.endMsg = nil, "", ""
			child.awaitsReply, child.isStuck, child.limited = false, false, false
			taskCtx, cancelTask := context.WithCancelCause(w.ctx)
			child.ctx = taskCtx
			stopWatch := make(chan struct{})
			go func(task string) {
				tick := time.NewTicker(stopPoll)
				defer tick.Stop()
				for {
					select {
					case <-stopWatch:
						return
					case <-child.ctx.Done():
						return
					case <-tick.C:
						if w.dir.taskStopRequested(v.ShortID, task) {
							cancelTask(errStopped)
							return
						}
						// The mark is there when the stop came just before
						// this runner took the Task up.
						if _, marked := w.dir.stopped(v, task); marked || isFile(w.dir.halt(v.ShortID, task)) {
							cancelTask(errHalted)
							return
						}
					}
				}
			}(t.ID)
			go func(v index.Plan, t core.TaskView, resume bool) {
				child.stateMu.Lock()
				_, e := child.runTask(v, t, resume)
				child.closeLog()
				close(stopWatch)
				// Before cancelTask: it asks how the context of the Task ended.
				e = errors.Join(e, child.endTry(crewName(v.ShortID, t.ID)))
				cancelTask(nil)
				w.dir.clearTaskStop(v.ShortID, t.ID)
				w.dir.endTurn(v.ShortID, t.ID)
				e = errors.Join(e, w.dir.leaveRoom(crewName(v.ShortID, t.ID)))
				child.stateMu.Unlock()
				done <- outcome{task: t.ID, end: child.end, message: child.endMsg, err: e, awaitsReply: child.awaitsReply, stuck: child.isStuck, limited: child.limited}
			}(v, t, ours)
		}
		// One that tries again after the limit is in the line or runs.
		stay := slices.Concat(held, line)
		for id := range running {
			stay = append(stay, crewName(v.ShortID, id))
		}
		if err := w.dir.stayInLine(lock.Token, v.ShortID, line); err != nil {
			errs = append(errs, err)
		}
		// An interrupt during this pass may have hidden a Task that waits.
		if w.ctx.Err() == nil {
			if err := w.dir.staysAtLimit(v.ShortID, stay); err != nil {
				errs = append(errs, err)
			}
		}
		auto := len(held) > 0 && w.dir.autoResume()
		if auto {
			if s := w.dir.limitLine(v.ShortID); s != saidLimit {
				saidLimit = s
				w.say("%s", s)
			}
		}
		w.stateMu.Unlock()
		if active == 0 && len(line) == 0 && !auto {
			var last outcome
			if len(ended) > 0 {
				last = ended[len(ended)-1]
			}
			lines := w.dir.waitingLines(v)
			if len(held) > 0 {
				all := []string{w.dir.limitLine(v.ShortID)}
				if len(blocked) > 0 {
					all = append(all, blockedSummary(v.ShortID, blocked))
				}
				if all = append(all, lines...); last.message != "" {
					all = append(all, last.message)
				}
				w.stop(runLimit, "%s", strings.Join(all, " "))
				return errors.Join(errs...)
			}
			if len(blocked) > 0 && last.end != runFailed {
				w.stop(runAsking, "%s", strings.Join(append([]string{blockedSummary(w.su.plan.ShortID, blocked)}, lines...), " "))
				return errors.Join(errs...)
			}
			if len(lines) > 0 && last.end != runFailed {
				if last.message != "" {
					lines = append(lines, last.message)
				}
				w.stop(runStopped, "%s", strings.Join(lines, " "))
				return errors.Join(errs...)
			}
			if last.end != "" {
				w.end, w.endMsg = last.end, last.message
				return errors.Join(errs...)
			}
			// What waits after the last Task reads the computer itself.
			stopWatching()
			return errors.Join(append(errs, w.finish())...)
		}
		for waiting := true; waiting; {
			select {
			case res := <-done:
				active--
				delete(running, res.task)
				errs = append(errs, res.err)
				record(res)
				if res.end == runAsking || res.awaitsReply {
					asked[res.task] = true
				}
				if res.stuck {
					stuck[res.task] = true
				}
				if res.limited {
					delete(attempted, res.task)
				}
				waiting = false
			case <-poll.C:
				// Replies and person-requested retries wake this scheduler;
				// attempted still prevents an ordinary hand-over from rerunning work.
				if (len(blocked) > 0 || len(stuck) > 0 || w.dir.hasRetry(w.su.plan.ShortID)) && slices.Contains(w.dir.queued(), w.su.plan.ShortID) {
					w.dir.unqueue(w.su.plan.ShortID)
					waiting = false
				}
				if w.ctx.Err() != nil || w.dir.roomFor(line) || w.dir.lifted(held) || auto != (len(held) > 0 && w.dir.autoResume()) || slices.ContainsFunc(slices.Concat(line, held), func(id string) bool {
					_, task, _ := strings.Cut(id, "/")
					return w.dir.taskStopRequested(w.su.plan.ShortID, task)
				}) {
					waiting = false
				}
				if slices.ContainsFunc(w.dir.woken(w.su.plan.ShortID), func(task string) bool { return !running[task] }) {
					waiting = false
				}
			case problem := <-problems:
				w.stateMu.Lock()
				w.say("%s", unreadRoom(problem))
				w.stateMu.Unlock()
			}
		}
	}
}

// blocked returns the Blocked Tasks of v with their open Questions.
func (w *implementWork) blocked(v index.Plan) (map[string][]core.Message, error) {
	return blockedOf(w.ctx, w.s, v)
}

// interrupted ends the work when the context ended while a Task was claimed
// (task) or between Tasks (""). A stop releases the Task with a Handoff that
// says so; any other end, such as the runner's own interrupt, keeps the
// Claim and the session, so that the next run continues them (ADR 0037).
func (w *implementWork) interrupted(task string) error {
	if task != "" && errors.Is(context.Cause(w.ctx), errHalted) {
		return w.halted(task)
	}
	if errors.Is(context.Cause(w.ctx), errStopped) {
		if task != "" {
			w.releaseStopped(task)
		}
		w.stop(runStopped, "%s was stopped with bfc run stop.", w.su.plan.ShortID)
		return nil
	}
	if task != "" {
		line := w.dir.waitsInterrupted(task, crewName(w.su.plan.ShortID, task))
		if line == "" {
			line = fmt.Sprintf("%s is interrupted; `bfc run %s` continues it in the same worktree.", task, w.su.plan.ShortID)
		}
		w.say("%s", line)
	}
	return w.ctx.Err()
}

// halted keeps the Task of a Crewmate that bfc crew stop stopped: its Claim,
// its session and its worktree stay, and nothing takes it up until words come
// for it.
func (w *implementWork) halted(task string) error {
	v, err := loadPlan(context.WithoutCancel(w.ctx), w.s, w.su.plan.ID)
	if err != nil {
		return err
	}
	// Without a request the mark was there before this turn.
	st, stopped, err := w.dir.settleHalt(v.ShortID, task, v.Status.Tasks[task].Claim.Event.String())
	if err != nil {
		return err
	}
	if stopped {
		w.say("%s was stopped by %s; its session and its worktree stay.", task, senderName(st.By))
	}
	return nil
}

// staysStopped says who stopped the Crewmate of the Task and what starts it
// again.
func staysStopped(d runDir, v index.Plan, task string) string {
	st, _ := d.stopped(v, task)
	if st.By == byLimit {
		id := v.ShortID + "/" + task
		return fmt.Sprintf("%s reached its cost limit (%s) and stays stopped: %s allows more.", id, st.Cost, allowCommand(id))
	}
	return fmt.Sprintf("%s/%s stays stopped by %s; only words start it again: %s.", v.ShortID, task, senderName(st.By), steerCommand(v.ShortID, task))
}

// claimFailed handles a claimTask that returned an error. The Claim may be
// written in this clone all the same (its push was rejected, or a stop
// cancelled it): that Claim is the runner's, so the record keeps it. A run
// that was ended (a stop, an interrupt, a lost lock) goes the way interrupted
// says; any other failure releases the Task with a Handoff that names it.
func (w *implementWork) claimFailed(v index.Plan, task string, rec taskRecord, cause error) (bool, error) {
	ctx := context.WithoutCancel(w.ctx)
	ended := w.ctx.Err() != nil
	if after, err := loadPlan(ctx, w.s, v.ID); err == nil {
		ts := after.Status.Tasks[task]
		me, uerr := currentUser(ctx, w.s)
		if ts.State == core.TaskClaimed && uerr == nil && ts.Claim.Holder == me && ts.Claim.Event.Time() >= uint64(rec.Claimed.UnixMilli()) {
			rec.Event = ts.Claim.Event.String()
			if err := w.dir.writeRecord(v.ShortID, task, rec); err != nil {
				return true, err
			}
			if ended {
				return true, w.interrupted(task)
			}
			w.release(task, "The Claim could not be shared: "+cause.Error())
			w.stop(runFailed, "%s could not be claimed: %v. It is released with a Handoff that names the failure.", task, cause)
			return true, fmt.Errorf("%s: %w", task, cause)
		}
	}
	w.dir.dropRecord(v.ShortID, task)
	if ended {
		return true, w.interrupted("")
	}
	w.stop(runFailed, "%s could not be claimed: %v", task, cause)
	return true, fmt.Errorf("%s: %w", task, cause)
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

// runTask claims the Task (or, when resuming, takes up the Claim this runner
// made), runs a session on it in its worktree and finishes it by what the
// session left.
func (w *implementWork) runTask(v index.Plan, t core.TaskView, resuming bool) (stop bool, err error) {
	task := t.ID
	if err := w.useLog(task); err != nil {
		return true, err
	}
	if _, err := budgetOf(w.ctx, w.s, w.dir, v.ShortID, task); err != nil {
		w.stop(runFailed, "%s does not start: %v", task, err)
		return true, fmt.Errorf("%s: %w", task, err)
	}
	rec, have := w.dir.readRecord(v.ShortID, task)
	if !resuming || !have {
		rec = taskRecord{Claimed: time.Now().UTC()}
	}
	if !resuming {
		w.dir.dropMarks(v.ShortID, task)
		// The record comes first: a crash after the Claim must leave a Claim
		// that bfc run stop still knows as this runner's.
		if err := w.dir.writeRecord(v.ShortID, task, rec); err != nil {
			return true, err
		}
		after, _, err := claimTask(w.ctx, w.cmd, v.ShortID, task)
		if err != nil {
			return w.claimFailed(v, task, rec, err)
		}
		rec.Event = after.Status.Tasks[task].Claim.Event.String()
		if err := w.dir.writeRecord(v.ShortID, task, rec); err != nil {
			return true, err
		}
		w.say("claimed %s: %s", task, firstLine(t.Text))
	}
	// A session runs only in a worktree Claude Code can write in (ADR 0048).
	if moved, err := w.s.MoveLegacyTaskWorktree(w.ctx, v.ShortID, task); err != nil {
		w.release(task, "bfc could not move the worktree of "+task+" out of the git directory: "+err.Error())
		w.stop(runFailed, "%s: %v", task, err)
		return true, err
	} else if moved {
		w.say("moved the worktree of %s out of the git directory, where Claude Code cannot write", task)
	}
	wt, ok, err := w.worktreeOf(task)
	if err != nil {
		return true, err
	}
	if !ok {
		out := worktreeJSON{Plan: v.ID.String(), ShortID: v.ShortID, Task: task}
		if err := addWorktree(w.cmd, w.s, v, &out); err != nil {
			w.release(task, "bfc could not make the worktree of "+task+": "+err.Error())
			w.stop(runFailed, "%s: no worktree: %v", task, err)
			return true, err
		}
		wt = store.TaskWorktree{Path: out.Path, ShortID: v.ShortID, Task: task, Branch: out.Branch}
	}
	if w.dir.retryPending(v.ShortID, task) {
		if err := os.Rename(w.dir.retryPath(v.ShortID, task, true), w.dir.retryPath(v.ShortID, task, false)); err != nil {
			return true, err
		}
		rec.Session = ""
		resuming = false
	}
	m, err := w.dir.readModel(v.ShortID, task, false)
	if err != nil {
		return true, err
	}
	if rec.Model == "" {
		rec.Model = w.su.model
	}
	if m.Model != "" {
		rec.Model = m.Model
	}
	rec.Worktree = wt.Path
	if err := w.dir.writeRecord(v.ShortID, task, rec); err != nil {
		return true, err
	}
	w.say("%s works in %s on %s", task, osPath(wt.Path), wt.Branch)

	st := w.su.sessionTask(task, wt.Path)
	st.Model = rec.Model
	st.Env = append(st.Env, sessionModelEnv+"="+rec.Model)
	fresh := func() agent.Task {
		t := st
		t.Prompt = w.retryPrompt(st.Prompt, task)
		if last, ok := w.dir.newestReport(v.ShortID, task); ok && last.Claim == rec.Event && last.Kind != reportDone {
			t.Prompt += "\n\nAn earlier session on " + task + " could not go on, and its conversation is gone; the worktree holds what it did. Its last report:\n" + last.Text
		}
		if rec, _ := w.dir.readRecord(v.ShortID, task); rec.Conflict != nil {
			t.Prompt += "\n\n" + w.conflictPrompt(task, rec.Conflict.Files)
		}
		return t
	}
	var result string
	var sessErr error
	// seen is the last report before the turn that runs.
	seen := ""
	look := func() {
		if last, ok := w.dir.newestReport(v.ShortID, task); ok {
			seen = last.ID
		}
	}
	started := false
	if resuming && rec.Session != "" {
		resume := st
		resume.Session, resume.Prompt = rec.Session, resumePrompt(v.ShortID, task)
		if rec.Conflict != nil {
			resume.Prompt += "\n\n" + w.conflictPrompt(task, rec.Conflict.Files)
		}
		w.say("%s resumes the session %s", task, rec.Session)
		var failed bool
		look()
		result, failed, sessErr = w.session(resume, task)
		started = !failed
		if failed {
			w.say("%s could not resume it (%v); starting a new session with its Handoffs.", task, sessErr)
			sessErr = nil
			rec.Session = ""
			_ = w.dir.writeRecord(v.ShortID, task, rec)
		}
	}
	if !started {
		look()
		result, _, sessErr = w.session(fresh(), task)
	}
	// more is one more turn of the session with the prompt and the words that
	// wait.
	more := func(prompt string) {
		t := st
		if r, ok := w.dir.readRecord(v.ShortID, task); ok {
			t.Session, t.Prompt = r.Session, prompt
		}
		look()
		answer, failed, err := w.session(t, task)
		if failed {
			w.say("%s could not resume its session (%v); starting a new one.", task, err)
			t = fresh()
			if !strings.Contains(t.Prompt, prompt) { // a merge conflict is in it already
				t.Prompt += "\n\n" + prompt
			}
			answer, _, err = w.session(t, task)
		}
		sessErr = err
		result = joinAnswers(result, answer)
	}
	for {
		if w.ctx.Err() != nil {
			return true, w.interrupted(task)
		}
		after, err := loadPlan(w.ctx, w.s, v.ID)
		if err != nil {
			return true, err
		}
		state := after.Status.Tasks[task].State
		if errors.Is(sessErr, agent.ErrMaxCost) {
			if state == core.TaskClaimed {
				return true, w.atLimit(after, task)
			}
			sessErr = nil // somebody took its Task back: there is nothing to stop
		}
		if limit := limited(sessErr); limit != nil {
			if state == core.TaskClaimed {
				return true, w.refused(after, task, limit)
			}
			sessErr = nil // as above
		}
		if errors.Is(sessErr, errNoBudget) {
			w.stop(runFailed, "%s does not go on: %v. Its worktree %s stays.", task, sessErr, osPath(wt.Path))
			return true, fmt.Errorf("%s: %w", task, sessErr)
		}
		switch {
		case sessErr != nil && state != core.TaskClaimed:
			w.stop(runFailed, "%s failed after its Task was given back: %v.", task, sessErr)
			return true, fmt.Errorf("%s: %w", task, sessErr)
		case state == core.TaskPaused:
			return w.givenBack(after, task, wt)
		case state != core.TaskClaimed && state != core.TaskCompleted:
			return true, fmt.Errorf("%s of %s is %s after its session", task, v.ShortID, state)
		}
		noChecks := ""
		if state == core.TaskClaimed {
			rep, p, err := w.turnResult(after, task, wt, seen, sessErr)
			if err != nil {
				return true, err
			}
			if p != nil && p.sendBack != "" && w.takeSendBack(v.ShortID, task) {
				w.say("%s gets one more turn: %s", task, p.why)
				more(p.sendBack)
				continue
			}
			if p != nil {
				rep = crewReport{Kind: reportStuck, By: byBfc, Text: p.why}
			}
			if rep.Kind != reportDone {
				words, err := w.stuck(after, task, wt, rep, p, sessErr)
				if !words {
					return true, err
				}
				w.say("%s reads the words that came as its turn ended", task)
				more("")
				continue
			}
			noChecks = rep.NoChecks
		}
		// Words that came as the turn ended get one more turn of the session
		// before anything is merged.
		begun, err := w.dir.beginMerge(v.ShortID, task)
		if err != nil {
			return true, err
		}
		if !begun {
			if isFile(w.dir.halt(v.ShortID, task)) {
				return true, w.halted(task)
			}
			w.say("%s reads the words that came as its turn ended", task)
			more("")
			continue
		}
		stop, conflicts, err := w.mergeAndHandOff(task, wt, state == core.TaskClaimed, result, noChecks)
		if len(conflicts) == 0 {
			return stop, err
		}
		// The Crewmate takes words again: its work is not merged.
		_ = os.Remove(w.dir.merging(v.ShortID, task))
		again, err := w.noteConflict(v.ShortID, task, conflicts)
		if err != nil {
			return true, err
		}
		if !again {
			w.say("%s conflicts with %s in %s; its session resolves it.", task, w.su.branch.name, strings.Join(conflicts, ", "))
			more(w.conflictPrompt(task, conflicts))
			continue
		}
		p := w.conflictProblem(task, wt, conflicts, "")
		words, err := w.stuck(after, task, wt, crewReport{Kind: reportStuck, By: byBfc, Text: p.why}, p, nil)
		if !words {
			return true, err
		}
		w.say("%s reads the words that came as its turn ended", task)
		more("")
	}
}

// atLimit stops the Crewmate of the Task, which used up its cost limit, with
// everything it has: that is no failure, and nothing starts it again until the
// developer allows more.
func (w *implementWork) atLimit(v index.Plan, task string) error {
	b, err := budgetOf(w.ctx, w.s, w.dir, v.ShortID, task)
	if err == nil {
		err = w.dir.stopAtLimit(v.ShortID, task, v.Status.Tasks[task].Claim.Event.String(), b)
	}
	if err != nil {
		return fmt.Errorf("%s reached its cost limit and could not be stopped: %w", task, err)
	}
	w.say("%s", staysStopped(w.dir, v, task))
	return nil
}

// refused keeps the Crewmate of the Task whose session a limit of the account
// refused, with everything it has: it waits for the reset, or it is stopped
// when a person has to help.
func (w *implementWork) refused(v index.Plan, task string, limit *agent.LimitError) error {
	if errors.Is(limit, agent.ErrSpendLimit) {
		if err := w.dir.stopAtSpend(v.ShortID, task, v.Status.Tasks[task].Claim.Event.String(), limit); err != nil {
			return fmt.Errorf("%s was refused and could not be stopped: %w", task, err)
		}
		w.say("%s", staysStopped(w.dir, v, task))
		return nil
	}
	halted, err := w.atUsageLimit(v.ShortID, task, limit)
	switch {
	case err != nil:
		return fmt.Errorf("%s is at the limit of the subscription, which could not be noted: %w", task, err)
	case halted:
		return w.halted(task)
	}
	w.limited = true
	return nil
}

// noteConflict keeps the merge conflict of the Task. again says that it is not
// the first one under this Claim.
func (w *implementWork) noteConflict(short, task string, files []string) (again bool, err error) {
	rec, _ := w.dir.readRecord(short, task)
	again = rec.Conflict != nil
	rec.Conflict = &mergeConflict{ID: ulid.Make().String(), Files: files}
	return again, w.dir.writeRecord(short, task, rec)
}

// conflictPrompt is what a session is told whose work conflicts with the plan
// branch.
func (w *implementWork) conflictPrompt(task string, files []string) string {
	plan := w.su.branch.name
	return "Your work on " + task + " is not merged yet: it conflicts with the plan branch " + plan + " in " + strings.Join(files, ", ") + ". " +
		"Run `git merge " + plan + "` in this worktree, resolve the files so that both changes keep what they do, and commit. " +
		"Then run the checks of " + task + " again with `bfc evidence run --task " + task + " -- <command>`: only a reading made after this conflict counts, or `--no-checks \"<reason>\"` with the report when there is no check to run. " +
		"End the turn with one report: " + reportCommands
}

// conflictProblem is a merge conflict that the Crewmate did not resolve.
func (w *implementWork) conflictProblem(task string, wt store.TaskWorktree, files []string, why string) *problem {
	plan, names, where := w.su.branch.name, strings.Join(files, ", "), osPath(wt.Path)
	return &problem{
		why: why + "Merging " + wt.Branch + " into " + plan + " conflicts in: " + names + ". The worktree " + where + " stays: run `git merge " + plan + "` there, resolve the files and commit.",
		say: task + " conflicts with " + plan + " in " + names + "; its worktree " + where + " stays.",
	}
}

// checkedSince reports whether the Task has a reading made after the conflict.
func (w *implementWork) checkedSince(short, task string, c *mergeConflict) (bool, error) {
	id, err := ulid.ParseStrict(c.ID)
	if err != nil {
		return false, err
	}
	dir, err := evidenceDir(w.ctx, w.s, short, task)
	if err != nil {
		return false, err
	}
	readings, err := readingsSince(dir, id)
	return len(readings) > 0, err
}

// givenBack ends the work on a Task that somebody released while its session
// ran.
func (w *implementWork) givenBack(v index.Plan, task string, wt store.TaskWorktree) (stop bool, err error) {
	w.dir.dropRecord(v.ShortID, task)
	// An answer can arrive between the Handoff and this read; the scheduler must
	// reconsider the Task even if its Question is already answered.
	if w.awaitsReply, err = w.namesQuestion(v, task); err != nil {
		return true, err
	}
	blocked, err := w.blocked(v)
	if err != nil {
		return true, err
	}
	if qs := blocked[task]; len(qs) > 0 {
		w.stop(runAsking, "%s is Blocked: %s Its worktree %s stays.", task, awaitsAnswer(qs), osPath(wt.Path))
		return true, nil
	}
	if len(w.dir.unread(v.ShortID, task)) > 0 {
		// Its last words came too late for this session: the next one
		// gets them.
		if err := os.WriteFile(w.dir.wake(v.ShortID, task), nil, 0o600); err != nil {
			return true, err
		}
	}
	w.stop(runStopped, "%s is Paused: it was handed off without --done. Its worktree %s stays; bfc show %s has the Handoff.", task, osPath(wt.Path), v.ShortID)
	return true, nil
}

// namesQuestion reports whether the latest Handoff of a Paused Task names a
// Question, open or answered.
func (w *implementWork) namesQuestion(v index.Plan, task string) (bool, error) {
	ts := v.Status.Tasks[task]
	if ts.State != core.TaskPaused {
		return false, nil
	}
	hs, err := readHandoffs(w.ctx, w.s, v.ID)
	if err != nil {
		return false, err
	}
	msgs, err := readMessages(w.ctx, w.s, v.ID)
	if err != nil {
		return false, err
	}
	hs = slices.DeleteFunc(hs, func(h core.Handoff) bool { return h.ID.String() != ts.Handoff })
	return len(core.TaskQuestions(task, hs, msgs)) > 0, nil
}

// problem is why the work of a turn cannot be merged.
type problem struct {
	// why is the text of the report that bfc writes, say the line of the run.
	why, say string
	// sendBack is what the session is told once, "" when it is not asked again.
	sendBack string
}

// turnResult is what a turn of a claimed Task ended with: its last report,
// written to the log, or the problem that keeps it from the merge. seen is the
// last report before the turn, failed the error of the session.
func (w *implementWork) turnResult(v index.Plan, task string, wt store.TaskWorktree, seen string, failed error) (rep crewReport, p *problem, err error) {
	claim := v.Status.Tasks[task].Claim.Event.String()
	reported := false
	for _, r := range w.dir.reports(v.ShortID, task, seen) {
		if r.Claim == claim && r.By != byBfc {
			rep, reported = r, true
			w.say("%s reports %s: %s", task, r.Kind, r.Text)
		}
	}
	if failed != nil {
		return rep, &problem{why: "The session ended with an error: " + failed.Error() + ". Its worktree " + osPath(wt.Path) + " stays."}, nil
	}
	if reported && rep.Kind != reportDone {
		return rep, nil, nil
	}
	p, err = w.unfinished(task, wt, true)
	if err != nil {
		return rep, nil, err
	}
	if p == nil && reported {
		// The resolved work is not what was checked before.
		if rec, _ := w.dir.readRecord(v.ShortID, task); rec.Conflict != nil && rep.NoChecks == "" {
			checked, err := w.checkedSince(v.ShortID, task, rec.Conflict)
			if err != nil {
				return rep, nil, err
			}
			if !checked {
				p = w.conflictProblem(task, wt, rec.Conflict.Files, "The session reported done without a reading of `bfc evidence run` made after the merge conflict, so its work is not merged again. ")
			}
		}
		return rep, p, nil
	}
	if !reported {
		if p == nil {
			p = &problem{say: task + " is Paused: its session ended without a report."}
		}
		p.why = strings.TrimSpace("The session ended without a report. " + p.why)
	}
	p.sendBack = p.why + " bfc merges nothing yet. Finish what is missing, then end this turn with one report: " + reportCommands
	return rep, p, nil
}

// takeSendBack reports whether the session may be sent back for what is
// missing, once for each Claim.
func (w *implementWork) takeSendBack(short, task string) bool {
	rec, ok := w.dir.readRecord(short, task)
	if !ok || rec.SentBack {
		return false
	}
	rec.SentBack = true
	return w.dir.writeRecord(short, task, rec) == nil
}

// stuck ends the turn of a Crewmate that cannot go on. It waits for the First
// mate, with everything it has, when there is one that did not help under this
// Claim; else its Task is Blocked at once. words says that someone said
// something to it first, so that it goes on instead. p is what bfc found, nil
// for the Crewmate's own report, and failed the error of the session.
func (w *implementWork) stuck(v index.Plan, task string, wt store.TaskWorktree, rep crewReport, p *problem, failed error) (words bool, err error) {
	short, claim := v.ShortID, v.Status.Tasks[task].Claim.Event.String()
	halted := false
	err = w.dir.locked(short, task, func() error {
		if halted = isFile(w.dir.halt(short, task)); halted {
			return nil
		}
		// A session that failed may fail on the words too: they stay for the
		// next one.
		if words = failed == nil && len(w.dir.unread(short, task)) > 0; words {
			return nil
		}
		if rep.By == byBfc {
			rep.Claim = claim
			var err error
			if rep, err = w.dir.addReport(short, task, rep); err != nil {
				return err
			}
		}
		if w.isStuck = w.dir.hasFirstmate() && !w.dir.helpUsed(short, task, claim); w.isStuck {
			return writeJSON(w.dir.stuckMark(short, task), rep)
		}
		return blockTask(w.ctx, w.cmd, w.s, w.dir, v, task, rep)
	})
	switch {
	case err != nil:
		w.stop(runFailed, "%s is stuck and could not be given back: %v", task, err)
		return false, fmt.Errorf("%s: %w", task, err)
	case halted:
		return false, w.halted(task)
	case words:
		return true, nil
	case w.isStuck:
		w.say("%s", staysWaiting(w.dir, v, task))
		return false, nil
	}
	if err := shareHandoff(w.ctx, w.cmd, w.s, task); err != nil {
		w.say("%v", err)
	}
	switch {
	case failed != nil:
		w.stop(runFailed, "%s failed: %v. It is released with a Handoff that names the failure; other dependency-ready Tasks keep running.", task, failed)
		return false, fmt.Errorf("%s: %w", task, failed)
	case rep.Kind == reportDecision:
		after, err := loadPlan(w.ctx, w.s, v.ID)
		if err != nil {
			return false, err
		}
		return false, second(w.givenBack(after, task, wt))
	case p != nil && p.say != "":
		w.stop(runStopped, "%s", p.say)
	default:
		w.stop(runStopped, "%s is Blocked: %s Its worktree %s stays.", task, firstLine(rep.Text), osPath(wt.Path))
	}
	return false, nil
}

func second(_ bool, err error) error { return err }

// joinAnswers is the note of a session with more than one last answer: the
// words that began the later turns may be all that the later answers are about.
func joinAnswers(a, b string) string {
	if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
		return a + b
	}
	return a + "\n\n" + b
}

// awaitsAnswer says which open Questions a Blocked Task waits for.
func awaitsAnswer(qs []core.Message) string {
	var ids []string
	for _, q := range qs {
		ids = append(ids, q.ID.String())
	}
	return "its session asked the plan author and waits for the answer to " + plural(len(qs), "Question") + " " + strings.Join(ids, ", ") + "; bfc reply answers it and the runner takes the Task up again."
}

// blockedSummary is the line of a plan whose Tasks all wait: the Blocked
// Tasks and the Questions they wait for.
func blockedSummary(short string, blocked map[string][]core.Message) string {
	tasks := slices.Collect(maps.Keys(blocked))
	slices.SortFunc(tasks, core.CompareTaskIDs)
	var lines []string
	for _, t := range tasks {
		lines = append(lines, t+" "+awaitsAnswer(blocked[t]))
	}
	return short + " waits for the plan author: " + strings.Join(lines, " ")
}

// resumePrompt is what a resumed session is told: it kept its conversation,
// so it needs only to carry on.
func resumePrompt(shortID, task string) string {
	return "This session was interrupted before " + task + " of the plan " + shortID + " was finished. " +
		"Continue where you left off with the same rules: check `git status` and `git log` in this worktree, finish " + task + ", " +
		"and commit. End the turn with one report: " + reportCommands + " " +
		"End your answer with a short summary of what you did and what you checked."
}

// retryPrompt adds to the prompt of a new session the Handoffs the Task
// already has, so that a session that starts again knows what an earlier one
// did and why it stopped, and the Questions those Handoffs name with the
// answers the plan author gave (issue #224).
func (w *implementWork) retryPrompt(prompt, task string) string {
	hs, err := readHandoffs(w.ctx, w.s, w.su.plan.ID)
	if err != nil {
		return prompt
	}
	var own []core.Handoff
	var notes []string
	for _, h := range hs {
		if h.Task == task {
			own = append(own, h)
			notes = append(notes, "- "+strings.ReplaceAll(strings.TrimSpace(h.Note), "\n", "\n  "))
		}
	}
	if len(notes) == 0 {
		return prompt
	}
	prompt += "\n\nEarlier sessions on " + task + " left these Handoffs, oldest first; the conversation that wrote them is gone, and the worktree holds what they did:\n" + strings.Join(notes, "\n")
	msgs, err := readMessages(w.ctx, w.s, w.su.plan.ID)
	if err != nil {
		return prompt
	}
	var asked []string
	for _, q := range core.TaskQuestions(task, own, msgs) {
		question, answer := questionLines(q)
		asked = append(asked, question+"\n  "+answer)
	}
	if len(asked) > 0 {
		prompt += "\n\nThose Handoffs name these Questions to the plan author. Follow the answers; do not ask the same Question again:\n" + strings.Join(asked, "\n")
	}
	return prompt
}

// questionLines is a Question that a Handoff names and its answer as the
// prompt of a new session of the Task prints them. The further lines of each
// text are indented.
func questionLines(q core.AnsweredQuestion) (question, answer string) {
	indent := func(s string) string { return strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n  ") }
	question = "- Question " + q.Question.ID.String() + ": " + indent(q.Question.Body)
	if !q.Answered {
		return question, "Not answered yet."
	}
	return question, "Answer from " + q.Answer.Author.Email + ": " + indent(q.Answer.Body)
}

// session runs one agent Task and returns its final answer, writing every
// Event to the log. For a Task of the plan (task not empty) it keeps the
// session ID as soon as the agent names it, for a later resume. resumeFailed
// says that a resumed session failed before it did anything, so that the
// caller may start a new one; the error is then why.
func (w *implementWork) session(t agent.Task, task string) (result string, resumeFailed bool, err error) {
	// The caller holds stateMu through Claims, worktree creation, merging and
	// the push. Release it for the agent turn, then reacquire before state reads.
	defer w.idle()()
	what := work{role: roleTask, plan: w.su.plan.ShortID, task: task}
	switch {
	case w.question != nil:
		what = work{role: roleCrewmate, plan: w.question.Plan, crewmate: task}
	case task == "":
		what.role = rolePullRequest
	}
	heard := &hearing{w: w, task: task}
	short := w.su.plan.ShortID
	if task != "" {
		b, err := budgetOf(w.ctx, w.s, w.dir, short, task)
		if err != nil {
			return "", false, err
		}
		if b.used() {
			return "", false, agent.ErrMaxCost
		}
		if b.Max > 0 {
			t.MaxCostUSD = b.left()
			t.Prompt = strings.TrimSpace(t.Prompt + "\n\n" + budgetPrompt)
		}
		if err := heard.begin(&t); err != nil {
			return "", false, err
		}
		over := make(chan struct{})
		defer close(over)
		go heard.pass(over)
	}
	events, err := sessionsOf(w.ctx, w.s).start(w.ctx, w.su.agent, what, t)
	if err != nil {
		return "", false, fmt.Errorf("starting %s: %w", w.su.agent.CommandLine(t)[0], err)
	}
	limitID := crewName(short, task)
	if task == "" {
		limitID = short + "/" + core.StepPullRequest
	}
	answered := w.answers(limitID)
	var runErr error
	acted, kept := false, t.Session
	refused := false // what it says then is of Claude Code, not an answer
	for e := range events {
		switch e.Kind {
		case agent.Limit:
			refused = true
		case agent.ToolUse, agent.Result:
			refused = false
		}
		answered(e)
		if e.Kind == agent.Read {
			heard.read(e.WordsID, e.Session)
			continue
		}
		// The words in the prompt go into the log before what it says to them.
		if e.Kind == agent.Text && !refused || e.Kind == agent.ToolUse || e.Kind == agent.Result {
			heard.readPrompt(e.Session)
		}
		// What Claude Code prints of a turn that was stopped is no failure.
		if w.log != nil && (e.Kind != agent.Error || !errors.Is(context.Cause(w.ctx), errHalted)) {
			writeLogLine(w.log, e)
		}
		if e.Usage != nil && task != "" {
			// At once, so that a runner that dies forgets no turn that ended.
			cost := 0.0
			for _, m := range e.Usage.Models {
				cost += m.CostUSD
			}
			if err := w.dir.addCost(short, task, cost); err != nil {
				runErr = fmt.Errorf("%w: %w", errNoBudget, err)
			}
		}
		if e.Session != "" && e.Session != kept && task != "" {
			kept = e.Session
			if rec, ok := w.dir.readRecord(w.su.plan.ShortID, task); ok {
				rec.Session = kept
				_ = w.dir.writeRecord(w.su.plan.ShortID, task, rec)
			}
		}
		switch e.Kind {
		case agent.Text, agent.ToolUse:
			acted = acted || !refused
		case agent.Result:
			result = joinAnswers(result, e.Text)
		case agent.Error:
			switch {
			case errors.Is(runErr, errNoBudget):
			case errors.Is(e.Err, agent.ErrMaxCost), limited(e.Err) != nil:
				runErr = e.Err
			case runErr == nil:
				runErr = fmt.Errorf("%s", firstLine(e.Text))
			}
		}
	}
	// Only a resume that failed before the agent did anything starts a new
	// session; otherwise its work would be done twice.
	atLimit := errors.Is(runErr, agent.ErrMaxCost) || errors.Is(runErr, errNoBudget) || limited(runErr) != nil
	return result, t.Session != "" && runErr != nil && !atLimit && !acted && w.ctx.Err() == nil, runErr
}

// hearing passes the words for the Crewmate of a Task to one session of it.
type hearing struct {
	w     *implementWork
	task  string
	words chan agent.Words
	// prompted are the words in the prompt of the session. It has read them
	// once it does anything.
	prompted []crewWords
	// given are the IDs of the words that the session got.
	given map[string]bool
}

// begin puts the words that wait into the prompt of t and opens it for more.
func (h *hearing) begin(t *agent.Task) error {
	short := h.w.su.plan.ShortID
	h.words, h.given = make(chan agent.Words), map[string]bool{}
	t.Words = h.words
	return h.w.dir.locked(short, h.task, func() error {
		// Words that came after a stop which is still to follow need the
		// wake: they start the Crewmate again after it (settleHalt).
		if !isFile(h.w.dir.halt(short, h.task)) {
			h.w.dir.takeWake(short, h.task)
		}
		h.prompted = h.w.dir.unread(short, h.task)
		for _, m := range h.prompted {
			h.given[m.ID] = true
			t.Prompt = strings.TrimSpace(t.Prompt + "\n\n" + m.prompt(h.task))
		}
		return nil
	})
}

// pass gives each of the later words to the session, in their order, until it
// is over.
func (h *hearing) pass(over <-chan struct{}) {
	short := h.w.su.plan.ShortID
	tick := time.NewTicker(stopPoll)
	defer tick.Stop()
	for {
		select {
		case <-over:
			return
		case <-tick.C:
		}
		// Words that wake a Crewmate are for its next session: this one gave
		// its Task back or was stopped.
		if isFile(h.w.dir.wake(short, h.task)) {
			continue
		}
		for _, m := range h.w.dir.unread(short, h.task) {
			if h.given[m.ID] {
				continue
			}
			select {
			case <-over:
				return
			case h.words <- agent.Words{ID: m.ID, Text: m.prompt(h.task)}:
				h.given[m.ID] = true
			}
		}
	}
}

// read writes to the log that the session read the words, then forgets them.
func (h *hearing) read(id, session string) {
	short := h.w.su.plan.ShortID
	for _, m := range h.w.dir.unread(short, h.task) {
		if m.ID != id {
			continue
		}
		if h.w.log != nil {
			writeWordsLine(h.w.log, m, session)
		}
		h.w.dir.dropWords(short, h.task, id)
	}
}

func (h *hearing) readPrompt(session string) {
	for _, m := range h.prompted {
		h.read(m.ID, session)
	}
	h.prompted = nil
}

// unfinished says why the worktree of the Task has nothing to merge yet: it has
// uncommitted changes or, while the Task is claimed, no commit. nil when it
// has.
func (w *implementWork) unfinished(task string, wt store.TaskWorktree, claimed bool) (*problem, error) {
	plan, where := w.su.branch.name, osPath(wt.Path)
	changes, err := w.s.HasChanges(w.ctx, wt)
	if err != nil {
		return nil, err
	}
	if changes {
		return &problem{
			why: "The session left uncommitted changes in " + where + "; commit them, then run it again.",
			say: task + " has uncommitted changes in " + where + ": commit or discard them, then run bfc run " + w.su.plan.ShortID + " again.",
		}, nil
	}
	if !claimed {
		return nil, nil
	}
	empty, err := w.s.IsAncestor(w.ctx, "refs/heads/"+wt.Branch, "refs/heads/"+plan)
	if err != nil || !empty {
		return nil, err
	}
	return &problem{
		why: "The session made no commit on " + wt.Branch + "; there is nothing to merge into " + plan + ".",
		say: task + " is Paused: its session made no commit on " + wt.Branch + ".",
	}, nil
}

// mergeAndHandOff merges the commits of the Task's worktree into the plan
// branch. While the Task is claimed (claimed), bfc then hands it off as
// completed, with note and why it has no reading (noChecks), and removes the
// worktree; for one that conflicts with the plan branch it only returns the
// files. A completed Task has no session to resolve them, so its conflict ends
// the work on it, and a merge that waits for a checkout leaves it completed and
// unmerged.
func (w *implementWork) mergeAndHandOff(task string, wt store.TaskWorktree, claimed bool, note, noChecks string) (stop bool, conflicts []string, err error) {
	plan := w.su.branch.name
	if !claimed {
		if p, err := w.unfinished(task, wt, false); err != nil {
			return true, nil, err
		} else if p != nil {
			w.stop(runStopped, "%s", p.say)
			return true, nil, nil
		}
	}
	v, err := loadPlan(w.ctx, w.s, w.su.plan.ID)
	if err != nil {
		return true, nil, err
	}
	text := ""
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		if t.ID == task {
			text = firstLine(t.Text)
		}
	}
	res, err := w.s.MergeBranch(w.ctx, plan, wt.Branch, "Merge "+task+" of "+v.ShortID+": "+text)
	if err != nil {
		return true, nil, err
	}
	switch {
	case res.HeldBy != "":
		if claimed {
			if err := w.handoff(task, note, noChecks, true); err != nil {
				return true, nil, err
			}
		}
		w.dir.dropRecord(w.su.plan.ShortID, task)
		w.stop(runIdle, "%s is completed but not merged: %s has %s checked out. Switch it to another branch, then run bfc run %s again.", task, osPath(res.HeldBy), plan, w.su.plan.ShortID)
		return true, nil, nil
	case len(res.Conflicts) > 0:
		if claimed {
			return true, res.Conflicts, nil
		}
		w.stop(runStopped, "%s", w.conflictProblem(task, wt, res.Conflicts, "").say)
		return true, nil, nil
	}
	if claimed {
		if err := w.handoff(task, note, noChecks, true); err != nil {
			return true, nil, err
		}
	}
	if _, err := w.s.RemoveTaskWorktree(w.ctx, wt); err != nil {
		return true, nil, err
	}
	w.dir.dropRecord(w.su.plan.ShortID, task)
	w.say("%s merged into %s", task, plan)
	return false, nil, nil
}

// handoff hands the Task off as the git author for its session, completed
// when done (noChecks is why there is no reading), else released and Paused, and shares it.
func (w *implementWork) handoff(task, note, noChecks string, done bool) error {
	if strings.TrimSpace(note) == "" {
		note = "Implemented in a worktree and merged into " + w.su.branch.name + "; the session gave no summary."
	}
	return handoffAndShare(w.ctx, w.cmd, w.s, w.su.plan.ID, task, note, noChecks, done, claude.Name)
}

// handoffAndShare writes the Handoff of a Task as the git author, for the
// runner and for bfc run stop, and pushes it. agent is the harness whose
// session ended, "" for a person's stop: only a Handoff with an agent leaves
// a Blocked Task in the Inbox (core.BlockedItems). It ignores a cancelled
// ctx: a stop must still release what it stopped.
func handoffAndShare(ctx context.Context, cmd *cobra.Command, s *store.Store, plan ulid.ULID, task, note, noChecks string, done bool, agent string) error {
	ctx = context.WithoutCancel(ctx)
	v, err := loadPlan(ctx, s, plan)
	if err != nil {
		return err
	}
	if _, _, err := handoffTask(ctx, cmd, s, v, task, note, done, agent, handoffFlags{noChecks: noChecks, noReading: "the session recorded no reading with bfc evidence run"}); err != nil {
		return err
	}
	return shareHandoff(ctx, cmd, s, task)
}

// shareHandoff pushes the Handoff of a Task, unless sync is off.
func shareHandoff(ctx context.Context, cmd *cobra.Command, s *store.Store, task string) error {
	if set, err := syncSettings(s); err != nil || set.local {
		return err
	} else if _, err := s.Push(ctx, set.remote); err != nil {
		return fmt.Errorf("the Handoff of %s is written in this clone but not shared; run bfc push to share it: %w", task, syncError(cmd, s, err))
	}
	return nil
}

// release hands a Task off without --done, so that it is Paused with the
// reason in its Handoff. A failure to do that is logged, not returned: the
// caller is already reporting the reason.
func (w *implementWork) release(task, why string) {
	if err := w.handoff(task, why, "", false); err != nil {
		w.say("%s could not be released: %v", task, err)
		return
	}
	w.dir.dropRecord(w.su.plan.ShortID, task)
}

// releaseStopped releases a Task that a person stopped with bfc run stop: a
// Handoff without an agent, so the Task is Paused and not Blocked.
func (w *implementWork) releaseStopped(task string) {
	if err := handoffAndShare(w.ctx, w.cmd, w.s, w.su.plan.ID, task, "The run was stopped with bfc run stop; its worktree and branch stay.", "", false, ""); err != nil {
		w.say("%s could not be released: %v", task, err)
		return
	}
	w.dir.dropRecord(w.su.plan.ShortID, task)
}

// finish ends a run that has no Task left to take: when every Task is
// completed and merged, it pushes the plan branch and has one more session
// open the pull request.
func (w *implementWork) finish() error {
	w.stateMu.Lock()
	defer w.stateMu.Unlock()
	v, err := loadPlan(w.ctx, w.s, w.su.plan.ID)
	if err != nil {
		return err
	}
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		if t.State != core.TaskCompleted {
			w.stop(runIdle, "%s is %s, so no pull request is opened.", t.ID, t.State)
			return nil
		}
		// git may have failed to merge a completed Task; the pull request must
		// not lack its work. A merged Task whose worktree is still there, such
		// as one a terminal keeps open, is fine.
		wt, have, err := w.worktreeOf(t.ID)
		if err != nil {
			return err
		}
		if !have {
			continue
		}
		if merged, err := w.s.IsAncestor(w.ctx, "refs/heads/"+wt.Branch, "refs/heads/"+w.su.branch.name); err != nil {
			return err
		} else if !merged {
			w.stop(runFailed, "%s is completed but not merged into %s, so no pull request is opened; its worktree %s stays.", t.ID, w.su.branch.name, osPath(wt.Path))
			return nil
		}
	}
	if stop, err := w.changeReview(); err != nil || stop {
		return err
	}
	plan := w.su.branch.name
	if w.su.remote == "" {
		w.end, w.endMsg = runFinished, "every Task is merged into "+plan
		w.say("Every Task is merged into %s. Sync is off, so it is not pushed and no pull request is opened.", plan)
		return nil
	}
	if err := w.useLog("pull-request"); err != nil {
		return err
	}
	if stop, err := w.stepAtLimit(core.StepPullRequest); err != nil || stop {
		return err
	}
	w.atStep(core.StepPullRequest)
	if err := w.s.PushBranch(w.ctx, w.su.remote, plan); err != nil {
		w.stop(runFailed, "pushing %s failed: %v", plan, err)
		return fmt.Errorf("pushing %s: %w", plan, err)
	}
	w.say("pushed %s to %s", plan, w.su.remote)
	var result string
	for again := true; again; {
		leave, held, werr := w.waitForStep(core.StepPullRequest)
		switch {
		case w.ctx.Err() != nil:
			// The stop may have come while the step got its room.
			if leave != nil {
				leave()
			}
			return w.interrupted("")
		case held:
			w.stop(runLimit, "%s", w.dir.limitLine(v.ShortID))
			return nil
		case werr != nil:
			return werr
		}
		result, _, err = w.session(pullRequestTask(v.ShortID, plan, w.su.model, w.su.root), "")
		leave()
		if w.ctx.Err() != nil {
			return w.interrupted("")
		}
		limit := limited(err)
		if again = limit != nil; again {
			if again, err = w.stepRefused(core.StepPullRequest, "opening the pull request", limit); !again {
				return err
			}
		}
	}
	if err != nil {
		w.stop(runFailed, "opening the pull request failed: %v", err)
		return fmt.Errorf("opening the pull request: %w", err)
	}
	w.end, w.endMsg = runFinished, lastLine(result)
	w.say("%s", lastLine(result))
	w.autoCheck()
	return nil
}

// changeReview is the one call the runner makes to the Change review (ADR
// 0040): it runs after the last Task is merged and before the plan branch is
// pushed, and the pull request follows only when it passes. A review that
// already passed the plan branch as it stands, which a run that failed to
// push left, is not run again. stop says the run of the plan ends here, with
// the state and the line that end and endMsg hold.
func (w *implementWork) changeReview() (stop bool, err error) {
	if err := w.useLog("change-review"); err != nil {
		return true, err
	}
	v, err := loadPlan(w.ctx, w.s, w.su.plan.ID)
	if err != nil {
		return true, err
	}
	rigor := rigorOf(w.s, v)
	if !rigor.Level.ReviewsChange() {
		w.say("The rigor of %s is %s, so no Change review runs.", v.ShortID, rigor)
		return false, nil
	}
	su, err := newReviewSetup(w.ctx, w.cmd, w.su.plan.ShortID, "")
	if err != nil {
		w.stop(runFailed, "the Change review could not start: %v", err)
		return true, err
	}
	if done, err := passedAtHead(w.ctx, su); err != nil {
		return true, err
	} else if done {
		w.say("The Change review passed %s as it stands.", su.branch)
		return false, nil
	}
	if stop, err := w.stepAtLimit(core.StepChangeReview); err != nil || stop {
		return true, err
	}
	w.atStep(core.StepChangeReview)
	id := su.plan.ShortID + "/" + core.StepChangeReview
	run := &changeReviewRun{
		ctx: w.ctx, cmd: w.cmd, setup: su, say: w.say,
		mayStart: func() (func(), error) {
			leave, held, err := w.waitForStep(core.StepChangeReview)
			if held {
				err = errHeld
			}
			return leave, err
		},
		answers: func() func(agent.Event) { return w.answers(id) },
		idle:    w.idle,
	}
	res, err := run.run()
	for limit := limited(err); limit != nil && w.ctx.Err() == nil; limit = limited(err) {
		if again, err := w.stepRefused(core.StepChangeReview, "the Change review", limit); !again {
			return true, err
		}
		res, err = run.run()
	}
	if terr := w.endTry(id); terr != nil {
		w.say("%v", terr)
	}
	switch {
	case w.ctx.Err() != nil:
		return true, w.interrupted("")
	case errors.Is(err, errHeld):
		w.stop(runLimit, "%s", w.dir.limitLine(su.plan.ShortID))
		return true, nil
	case err != nil:
		w.stop(runFailed, "the Change review failed: %v", err)
		return true, err
	case res.Stopped != "":
		w.stop(runStopped, "the Change review stopped: %s", res.Stopped)
		return true, nil
	case res.Blocked:
		last := res.Rounds[len(res.Rounds)-1]
		w.stop(runBlocked, "%v. Its last findings:\n%s", blockedError(su.plan.ShortID, res), findingLines(last.Blocking()))
		return true, nil
	}
	return false, nil
}

// passedAtHead reports whether the newest Change review of the plan passed
// the plan branch at its tip.
func passedAtHead(ctx context.Context, su reviewSetup) (bool, error) {
	rs, err := readReviews(ctx, su.s, su.plan.ID)
	if err != nil || len(rs) == 0 {
		return false, err
	}
	head, err := su.s.Commit(ctx, "refs/heads/"+su.branch)
	last := rs[len(rs)-1]
	return err == nil && last.Verdict == core.VerdictPass && last.Head == head, err
}

// autoCheck runs the plan check of the pull requests the run opened when the
// config says check.run: auto (ADR 0035). This is the point where the pull
// requests exist; a check that cannot run is said, and does not fail a plan
// whose Tasks are all merged.
func (w *implementWork) autoCheck() {
	cfg, _, err := readConfig(w.s)
	if err != nil || !cfg.AutoCheck() {
		return
	}
	if w.dir.readLimit().usedUp(time.Now()) {
		w.say("the plan check was not started: the limit of the Claude subscription is used up; bfc check run %s starts it.", w.su.plan.ShortID)
		return
	}
	env := extraEnv(w.cmd)
	v, err := loadPlan(w.ctx, w.s, w.su.plan.ID)
	if err != nil {
		w.say("the plan check was not started: %v", err)
		return
	}
	prs, err := pendingChecks(w.ctx, env, w.s, v)
	if err != nil {
		w.say("the plan check was not started: %v", err)
		return
	}
	for _, pr := range prs {
		turn, err := newCheckTurn(w.ctx, env, w.s, v, pr)
		if err != nil {
			w.say("the plan check of pull request %d was not started: %v", pr, err)
			continue
		}
		w.say("plan check of pull request %d, log %s", pr, turn.Log)
		resume := w.idle()
		result, err := turn.run(w.ctx, nil)
		resume()
		if err != nil {
			w.say("the plan check of pull request %d failed: %v", pr, err)
			continue
		}
		w.say("plan check of pull request %d: %s", pr, lastLine(result))
	}
}

// osPath returns a path with forward slashes as the system spells it.
func osPath(p string) string { return strings.ReplaceAll(p, "/", string(os.PathSeparator)) }

func pullRequestTask(short, branch, model, dir string) agent.Task {
	return agent.Task{Prompt: pullRequestPrompt(short, branch), AllowedTools: pullRequestTools, Model: model, Dir: dir, Env: []string{runMark(short, pullRequestWork)}}
}
