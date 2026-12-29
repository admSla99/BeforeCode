package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// newRunCmd is bfc run, the runner of ADR 0037 (issue #222): it implements
// an approved or in-progress plan, dependency-ready Tasks each in their own
// worktree, and opens the pull request after the last one.
func newRunCmd() *cobra.Command {
	var background bool
	cmd := &cobra.Command{
		Use:   "run <id>",
		Short: "Implement an approved plan without a person watching (the runner)",
		Long: `Implements an approved or in-progress plan: as many Task
sessions run at once as the computer has room for, after their after: Tasks are
completed and merged; the others wait and start by themselves.
For each ready Task it claims the Task, starts Claude Code in the Task's worktree, waits for its
Handoff and merges the Task into the plan branch; after the last Task it
opens the pull request. A draft plan or one in review is refused.

A crewmate that bfc crew stop stopped stays stopped, and one that is stuck and
waits for the First mate stays stuck: bfc crew steer starts it again, not bfc
run. When the limit of the Claude subscription is used up, the plan is accepted
and waits: bfc crew resume starts it, not bfc run.

A Task whose agent asked the plan author and released it with a Handoff that
names the Question is Blocked: the runner skips it, runs the other Tasks and
takes it up again after bfc reply answers the Question.

There is one runner per clone, kept by a lock in .git/beforecode/run/, and it
works several plans at once. When a runner is alive, bfc run hands it the plan
and exits; the runner ends itself when it has nothing left to run. When there
is no room for all, the plans take turns, and the Change review, its fix
sessions and the session that opens the pull request wait for room too.

A runner that starts also goes on with every plan that the last one was running
or that was interrupted, and with the queued ones, but with none that bfc run
stop stopped.

--background starts the runner detached from the terminal. Each Task's output
goes to .git/beforecode/run/<Short ID>/T-<n>.log.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRun(cmd, args[0], background)
		},
	}
	cmd.Flags().BoolVar(&background, "background", false, "start the runner detached from the terminal and return at once")
	cmd.AddCommand(newRunStopCmd(), newRunStatusCmd(), newRunRetryCmd())
	return cmd
}

func runRun(cmd *cobra.Command, query string, background bool) error {
	if mark, _ := lookupEnv(cmd, runEnv); mark == firstmateMark && !background {
		return errors.New("the First mate starts the runner with --background so its turn can end")
	}
	su, err := newImplementSetup(cmd.Context(), cmd, query, true)
	if err != nil {
		return err
	}
	short := su.plan.ShortID
	if background {
		line, err := startRunner(cmd, su.run, short)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), line)
		for _, line := range append(su.run.waitingLines(su.plan), su.run.limitLine(short)) {
			if line != "" {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), line)
			}
		}
		return err
	}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
	defer stop()
	return runRunner(ctx, cmd, su.run, short, cmd.OutOrStdout())
}

// startRunner makes sure a runner works on the plan without waiting for it:
// it hands the plan to the runner that is alive, or starts a detached one.
func startRunner(cmd *cobra.Command, d runDir, short string) (string, error) {
	handed, line, err := handOverTo(d, short)
	if err != nil || handed {
		return line, err
	}
	// No runner is alive, or the one that was ended before it read the plan.
	if err := spawnRunner(cmd, d, short); err != nil {
		return "", err
	}
	return fmt.Sprintf("started a runner in the background for %s; its output is in %s, and bfc run status lists what it does.", short, d.runnerLog()), nil
}

// handOverTo gives the plan to the runner that is alive, if one is. It
// reports false when none is, or when the one that was ended before it could
// read the plan.
func handOverTo(d runDir, short string) (bool, string, error) {
	rec, alive, err := d.readLock(staleAfter)
	if err != nil || !alive {
		return false, "", err
	}
	d.clearStop(short)
	if err := d.handOver(short); err != nil {
		return false, "", err
	}
	if _, still, err := d.readLock(staleAfter); err != nil || !still {
		d.unqueue(short)
		return false, "", err
	}
	return true, fmt.Sprintf("handed %s to %s; bfc run status lists what it does.", short, describeHolder(rec)), nil
}

// spawnRunner starts bfc run <id> as a process that outlives this one, its
// output in runner.log.
func spawnRunner(cmd *cobra.Command, d runDir, short string) error {
	if err := spawnDetached(cmd, d, d.runnerLog(), "run", short); err != nil {
		return fmt.Errorf("starting the runner: %w", err)
	}
	return nil
}

// spawnDetached starts bfc with args as a process that outlives this one: its
// own session or process group, no terminal, its output in the file log.
func spawnDetached(cmd *cobra.Command, d runDir, log string, args ...string) error {
	exe, err := executable(cmd)
	if err != nil {
		return err
	}
	wd, err := workDir(cmd)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(string(d), 0o755); err != nil {
		return err
	}
	logf, err := os.OpenFile(log, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = logf.Close() }()
	c := exec.Command(exe, args...)
	c.Dir = wd
	// The detached process owns its sessions, and the runner writes its own
	// Claims and Handoffs; it is not a command inside the session that launched
	// it.
	c.Env = slices.DeleteFunc(append(os.Environ(), extraEnv(cmd)...), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return strings.EqualFold(name, agentEnv) || strings.EqualFold(name, runEnv) || strings.EqualFold(name, claude.StartedEnv)
	})
	c.Stdout, c.Stderr = logf, logf
	detach(c)
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}

// runRunner is the runner: it takes the lock of the clone and works the plan,
// the plans the last runner left unfinished and the plans handed to it, all at
// once, each with its dependency-ready
// sessions, and ends when none is left. When a runner is alive it hands the
// plan to it instead. It returns the failures of the plans it worked, joined.
func runRunner(ctx context.Context, cmd *cobra.Command, d runDir, short string, out io.Writer) error {
	if err := os.MkdirAll(d.queue(), 0o755); err != nil {
		return err
	}
	lock, holder, err := d.acquire(os.Getpid(), staleAfter)
	if err != nil {
		return err
	}
	if lock == nil {
		_, line, err := handOverTo(d, short)
		if err != nil {
			return err
		}
		if line == "" {
			return fmt.Errorf("the runner of this clone (process %d) ended while %s was handed over; run bfc run %s again", holder.PID, short, short)
		}
		_, err = fmt.Fprintln(out, line)
		return err
	}
	rctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	lock.keepAlive(rctx, heartbeat, func() { cancel(errLockLost) })

	// The plans write side by side, to out and to the warnings of bfc.
	var writing sync.Mutex
	out, warnings := &syncWriter{mu: &writing, w: out}, &syncWriter{mu: &writing, w: cmd.ErrOrStderr()}
	// state is shared by the plans (see implementWork.stateMu).
	state := &sync.Mutex{}

	type ended struct {
		short string
		err   error
	}
	done := make(chan ended)
	running := map[string]bool{}
	// start works a plan. It is taken off the queue as its run starts, so that
	// a hand-over that arrives later is told from the one that started it. Its
	// state says running before that: the run may wait for the git work of the
	// other plans before it writes one, and a runner killed meanwhile would
	// leave the plan to nobody.
	start := func(short string, left bool) {
		if lock.owns() {
			prev, _ := d.readState(short)
			_ = d.writeState(planState{Plan: prev.Plan, ShortID: short, State: runRunning})
		}
		d.unqueue(short)
		running[short] = true
		// What the plan writes names it: its Tasks have the IDs of any other's.
		c := &cobra.Command{}
		c.SetContext(cmd.Context())
		lines := &planLines{short: short, w: out}
		c.SetOut(lines)
		c.SetErr(&planLines{short: short, w: warnings})
		p := runnerPlan{short: short, left: left, owns: lock.owns}
		go func() { done <- ended{short, runPlan(rctx, c, d, p, state, lines)} }()
	}
	startQueued := func() {
		for _, q := range d.queued() {
			if !running[q] {
				start(q, false)
			}
		}
	}

	var errs []error
	d.clearStop(short)
	// Read before any plan of this runner writes its state.
	left := d.unfinished()
	start(short, false)
	for _, l := range left {
		if !running[l] {
			start(l, true)
		}
	}
	startQueued()
	tick := time.NewTicker(stopPoll)
	defer tick.Stop()
	for {
		for len(running) > 0 {
			select {
			case res := <-done:
				delete(running, res.short)
				if res.err != nil {
					errs = append(errs, &planError{short: res.short, err: res.err})
				}
				if rctx.Err() != nil {
					continue
				}
				// A plan handed over while it ran is the plan just worked: its
				// failure or stop is what the person was told, not a reason to
				// claim its Tasks again.
				if answeredWhileEnding(d, res.short) {
					start(res.short, false)
				} else {
					d.unqueue(res.short)
				}
			case <-tick.C:
				// A hand-over of a plan that runs stays for its run.
				if rctx.Err() == nil {
					startQueued()
				}
			}
		}
		// A lost lock or an interrupt ended all of them.
		if rctx.Err() != nil {
			lock.release()
			return errors.Join(append(errs, context.Cause(rctx))...)
		}
		if startQueued(); len(running) > 0 {
			continue
		}
		// Nothing is left. Release the lock first, then look once more: a
		// plan handed over while the runner was deciding to end is taken by
		// whichever runner holds the lock next.
		lock.release()
		if len(d.queued()) == 0 {
			return errors.Join(errs...)
		}
		again, _, err := d.acquire(os.Getpid(), staleAfter)
		if err != nil || again == nil {
			return errors.Join(append(errs, err)...)
		}
		lock = again
		lock.keepAlive(rctx, heartbeat, func() { cancel(errLockLost) })
		startQueued()
	}
}

// syncWriter writes one at a time; writers that share mu do not interleave.
type syncWriter struct {
	mu *sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

// planLines names its plan on each line written to it that does not begin
// with the Short ID. Each write is whole lines.
type planLines struct {
	short string
	w     io.Writer
}

func (p *planLines) Write(b []byte) (int, error) {
	if _, err := io.WriteString(p.w, namePlan(p.short, strings.TrimSuffix(string(b), "\n"))+"\n"); err != nil {
		return 0, err
	}
	return len(b), nil
}

// namePlan puts the Short ID before each line of text that lacks it there.
func namePlan(short, text string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if !strings.HasPrefix(l, short) {
			lines[i] = short + ": " + l
		}
	}
	return strings.Join(lines, "\n")
}

// planError is the failure of one plan of the runner.
type planError struct {
	short string
	err   error
}

func (e *planError) Error() string { return namePlan(e.short, e.err.Error()) }
func (e *planError) Unwrap() error { return e.err }

// answeredWhileEnding says whether a plan's run ended with Tasks Blocked, or
// waiting at the limit of the subscription, and
// the plan was handed to the runner again after its last look at them: a
// reply, a retry or words to a Crewmate that landed as the run ended. The plan is worked once more,
// so that the request is not lost; other hand-overs of a worked plan are dropped,
// as a person pressing run again on a plan the runner just reported on.
func answeredWhileEnding(d runDir, short string) bool {
	if !slices.Contains(d.queued(), short) {
		return false
	}
	st, ok := d.readState(short)
	if ok && (st.State == runAsking || st.State == runLimit) {
		return true
	}
	return d.hasRetry(short) || len(d.woken(short)) > 0
}

// stopPoll is how often the runner looks for a stop request.
const stopPoll = 200 * time.Millisecond

// runnerPlan is one plan as the runner takes it up.
type runnerPlan struct {
	short string
	// left says that the last runner left it unfinished; nobody asked for it
	// now.
	left bool
	// owns says whether the runner still holds its lock.
	owns func() bool
}

// lostLock says whether another runner took over the lock: the files of the
// plans are the new one's then.
func lostLock(ctx context.Context, owns func() bool) bool {
	return errors.Is(context.Cause(ctx), errLockLost) || !owns()
}

// noWork returns the plan when it has left the states in which it is
// implemented.
func noWork(ctx context.Context, cmd *cobra.Command, short string) (index.Plan, bool) {
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return index.Plan{}, false // newImplementSetup reports it
	}
	v, err := resolvePlan(ctx, s, short)
	return v, err == nil && !core.HasWork(v.Status.State)
}

// runPlan works one plan of the runner until it has nothing to run, and
// records how it ended in the plan's state file. A failed session is its
// error; the runner goes on with its other plans. state is what the plans
// share (implementWork.stateMu).
func runPlan(ctx context.Context, cmd *cobra.Command, d runDir, p runnerPlan, state *sync.Mutex, out io.Writer) error {
	short := p.short
	lost := func() bool { return lostLock(ctx, p.owns) }
	writeState := func(st planState) {
		if !lost() {
			_ = d.writeState(st)
		}
	}
	// interrupt marks st as stopped by the runner's own end, so that the next
	// runner goes on with the plan.
	interrupt := func(st *planState, cause error) {
		st.State, st.Interrupted = runStopped, true
		st.Message = "interrupted: " + cause.Error() + "; bfc run " + short + " continues it."
	}
	// Reading the plan may fetch, beside the git work of the other plans.
	state.Lock()
	if p.left {
		if v, idle := noWork(ctx, cmd, short); idle {
			state.Unlock()
			st := planState{Plan: v.ID.String(), ShortID: short, State: runIdle, Message: fmt.Sprintf("%s is %s: nothing to run.", short, v.Status.State)}
			d.clearStop(short)
			writeState(st)
			_, _ = fmt.Fprintln(out, st.Message)
			return nil
		}
	}
	su, err := newImplementSetup(ctx, cmd, short, true)
	var s *store.Store
	if err == nil {
		s, err = openPlans(cmd, forWriting)
	}
	state.Unlock()
	if err != nil {
		st := planState{ShortID: short, State: runFailed, Message: err.Error()}
		if ctx.Err() != nil {
			interrupt(&st, ctx.Err())
		}
		writeState(st)
		_, _ = fmt.Fprintf(out, "%s: %v\n", short, err)
		return err
	}
	st := planState{Plan: su.plan.ID.String(), ShortID: short}
	if d.stopRequested(short) {
		d.clearStop(short)
		st.State, st.Message = runStopped, short+" was stopped with bfc run stop before it started."
		writeState(st)
		_, _ = fmt.Fprintln(out, st.Message)
		return nil
	}
	st.State = runRunning
	writeState(st)

	pctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	go func() {
		t := time.NewTicker(stopPoll)
		defer t.Stop()
		for {
			select {
			case <-pctx.Done():
				return
			case <-t.C:
				if d.stopRequested(short) {
					cancel(errStopped)
					return
				}
			}
		}
	}()

	w := &implementWork{ctx: pctx, owns: p.owns, stateMu: state, cmd: cmd, s: s, su: su, dir: d, out: out}
	if err := w.useLog("plan"); err != nil {
		d.clearStop(short)
		st.State, st.Message = runFailed, err.Error()
		writeState(st)
		return err
	}
	runErr := w.run()
	w.closeLog()
	if lost() {
		return runErr
	}
	// An interrupt ends the plan whatever one of its Tasks ended in before; a
	// stop that was asked for stays a stop.
	interrupted := ctx.Err() != nil && runErr != nil && w.end != runFinished && !d.stopRequested(short)
	d.clearStop(short)

	st.State, st.Message = w.end, w.endMsg
	switch {
	case interrupted:
		interrupt(&st, runErr)
	case runErr != nil && w.end == "":
		st.State, st.Message = runStopped, "interrupted: "+runErr.Error()+"; bfc run "+short+" continues it."
	case st.State == "":
		st.State = runIdle
	}
	if st.State == runFinished {
		if err := d.setFinished(short); err != nil {
			runErr = errors.Join(runErr, err)
		}
	}
	writeState(st)
	return runErr
}

// newRunStopCmd is bfc run stop.
func newRunStopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop <id>",
		Short: "Stop the sessions of a plan; each running Task is released with a Handoff",
		Long: `Stops the runner's sessions on one plan. Each Task the runner is working on is
released with a Handoff that says it was stopped; its worktree and branch stay,
so that bfc run <id> takes it up again.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return runStop(cmd, args[0]) },
	}
}

// stopWait is how long bfc run stop waits for the runner to end the
// sessions of a plan it works on before it goes on.
const stopWait = 30 * time.Second

func runStop(cmd *cobra.Command, query string) error {
	ctx := cmd.Context()
	s, err := openPlans(cmd, forWriting)
	if err != nil {
		return err
	}
	v, err := resolvePlan(ctx, s, query)
	if err != nil {
		return err
	}
	if err := core.CheckPerson(insideAgent(cmd) != ""); err != nil {
		return err
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	stopped := planState{Plan: v.ID.String(), ShortID: v.ShortID, State: runStopped, Message: v.ShortID + " was stopped with bfc run stop."}
	var running []string
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		if _, ours := d.ours(v, t.ID); ours && t.State == core.TaskClaimed {
			running = append(running, t.ID)
		}
	}
	if err := d.requestStop(v.ShortID); err != nil {
		return err
	}
	// The runner ends the sessions of the plan it is working on, releases
	// their Tasks and clears the request. A plan it is not working on keeps
	// the request until the runner gets to it and skips the plan.
	if _, alive, _ := d.readLock(staleAfter); alive {
		if st, _ := d.readState(v.ShortID); st.State == runRunning {
			deadline := time.Now().Add(stopWait)
			for d.stopRequested(v.ShortID) && time.Now().Before(deadline) {
				time.Sleep(stopPoll / 2)
			}
		}
	} else {
		// Nor does the next runner take it from the queue, or go on with it as
		// unfinished. This comes before the Handoffs, whose push may fail.
		d.clearStop(v.ShortID)
		if err := d.writeState(stopped); err != nil {
			return err
		}
		d.unqueue(v.ShortID)
	}
	// What the runner released is Paused by now; a Claim still held belongs to
	// a runner that is gone.
	v, err = loadPlan(ctx, s, v.ID)
	if err != nil {
		return err
	}
	// One Task whose Handoff fails keeps none of the others claimed.
	var errs []error
	for _, task := range running {
		if v.Status.Tasks[task].State != core.TaskClaimed {
			continue
		}
		if err := handoffAndShare(ctx, cmd, s, v.ID, task, "The run was stopped with bfc run stop; its worktree and branch stay.", "", false, ""); err != nil {
			errs = append(errs, err)
			continue
		}
		d.dropRecord(v.ShortID, task)
	}
	if err := d.leaveLimit(func(id string) bool { return strings.HasPrefix(id, v.ShortID+"/") }); err != nil {
		errs = append(errs, err)
	}
	if !d.stopRequested(v.ShortID) {
		_ = d.writeState(stopped)
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	_, err = fmt.Fprintf(out, "stopped %s: %d running %s released with a Handoff that says so.\n", v.ShortID, len(running), plural(len(running), "Task"))
	return err
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// runDirOf is where the runner keeps its files in the clone of s.
func runDirOf(ctx context.Context, s *store.Store) (runDir, error) {
	common, err := s.CommonDir(ctx)
	if err != nil {
		return "", err
	}
	return runDir(strings.TrimSuffix(common, "/") + "/" + runDirName), nil
}

// statusJSON is the --json shape of bfc run status, documented in
// docs/design.md.
type statusJSON struct {
	Runner statusRunner `json:"runner"`
	Plans  []statusPlan `json:"plans"`
}

type statusRunner struct {
	Alive bool       `json:"alive"`
	PID   int        `json:"pid,omitempty"`
	Since *time.Time `json:"since,omitempty"`
	Log   string     `json:"log"`
}

type statusPlan struct {
	Plan    string       `json:"plan,omitempty"`
	ShortID string       `json:"short_id"`
	Title   string       `json:"title,omitempty"`
	State   string       `json:"state"`
	Message string       `json:"message,omitempty"`
	Tasks   []statusTask `json:"tasks"`
}

type statusTask struct {
	Task    string `json:"task"`
	State   string `json:"state"`
	Running bool   `json:"running"`
	Stopped bool   `json:"stopped,omitempty"`
	Stuck   bool   `json:"stuck,omitempty"`
	// Queued says why its Crewmate waits to start.
	Queued  *crewWait `json:"queued,omitempty"`
	Session string    `json:"session,omitempty"`
	Log     string    `json:"log,omitempty"`
}

func newRunStatusCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "List the plans and Tasks the runner works on",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			st, err := runStatus(cmd)
			if err != nil {
				return err
			}
			return printStatus(cmd.OutOrStdout(), st, asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the status as JSON")
	return cmd
}

// runStatus reads what the runner of this clone does: the lock, and for each
// plan it has a state for or was handed, the plan's Tasks with the session of
// each Task this runner claimed.
func runStatus(cmd *cobra.Command) (statusJSON, error) {
	ctx := cmd.Context()
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return statusJSON{}, err
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return statusJSON{}, err
	}
	out := statusJSON{Plans: []statusPlan{}, Runner: statusRunner{Log: d.runnerLog()}}
	if rec, alive, err := d.readLock(staleAfter); err != nil {
		return statusJSON{}, err
	} else if alive {
		out.Runner.Alive, out.Runner.PID = true, rec.PID
		started := rec.Started
		out.Runner.Since = &started
	}
	all, err := loadPlansWithDocuments(ctx, s)
	if err != nil {
		return statusJSON{}, err
	}
	out.Plans = runnerPlans(d, all)
	return out, nil
}

// runnerPlans lists the plans the runner of d has a state for or was handed,
// each with its Tasks and the session of each Task this runner claimed. all
// are the plans with their documents (loadPlansWithDocuments).
func runnerPlans(d runDir, all []index.Plan) []statusPlan {
	byShort := map[string]index.Plan{}
	for _, p := range all {
		byShort[p.ShortID] = p
	}
	shorts := d.stateShorts()
	for _, q := range d.queued() {
		if !slices.Contains(shorts, q) {
			shorts = append(shorts, q)
		}
	}
	plans, waiting := []statusPlan{}, d.waiting()
	for _, short := range shorts {
		sp := statusPlan{ShortID: short, State: runWaiting, Tasks: []statusTask{}}
		if st, ok := d.readState(short); ok {
			sp.State, sp.Message = st.State, st.Message
		}
		if p, ok := byShort[short]; ok {
			sp.Plan, sp.Title = p.ID.String(), p.Title
			for _, t := range core.TaskViews(p.Status, p.Plan) {
				rec, ours := d.ours(p, t.ID)
				_, stopped := d.stopped(p, t.ID)
				_, stuck := d.stuck(p, t.ID)
				task := statusTask{Task: t.ID, State: string(t.State), Running: ours && !stopped && !stuck && t.State == core.TaskClaimed, Stopped: stopped, Stuck: stuck, Session: rec.Session}
				if w, ok := d.queuedTask(waiting, p, t.ID); ok && !stopped && !stuck {
					task.Queued, task.Running = &w, false
				}
				if _, err := os.Stat(d.taskLog(short, t.ID)); err == nil {
					task.Log = d.taskLog(short, t.ID)
				}
				sp.Tasks = append(sp.Tasks, task)
			}
		}
		plans = append(plans, sp)
	}
	return plans
}

func printStatus(w io.Writer, st statusJSON, asJSON bool) error {
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(st)
	}
	if st.Runner.Alive {
		_, _ = fmt.Fprintf(w, "runner: alive (process %d)\n", st.Runner.PID)
	} else {
		_, _ = fmt.Fprintln(w, "runner: not running")
	}
	if len(st.Plans) == 0 {
		_, err := fmt.Fprintln(w, "no plans")
		return err
	}
	for _, p := range st.Plans {
		line := p.ShortID + " " + p.State
		if p.Title != "" {
			line += ": " + p.Title
		}
		_, _ = fmt.Fprintln(w, line)
		if p.Message != "" {
			_, _ = fmt.Fprintln(w, "  "+firstLine(p.Message))
		}
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		for _, t := range p.Tasks {
			run := ""
			if t.Running {
				run = "running"
			}
			if t.Stopped {
				run = "stopped"
			}
			if t.Stuck {
				run = "stuck"
			}
			if t.Queued != nil {
				run = "queued, " + t.Queued.text()
			}
			_, _ = fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", t.Task, t.State, run, t.Log)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	return nil
}
