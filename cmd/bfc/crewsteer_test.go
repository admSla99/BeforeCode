package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// Issue #324, plan bfc-nkp3: bfc crew steer and bfc crew stop.

// crewRun is a runner of this process on a plan whose sessions are the fake
// Claude Code. A session of a Task does its work, then waits for the file gate
// of its Task when it was told to.
type crewRun struct {
	t       *testing.T
	dir     string
	short   string
	id      ulid.ULID
	argsLog string
	gates   string
	ended   chan struct{} // closed when the runner ended, with err
	err     error
}

// newCrewRun sets the plan up. The first session of each Task in gated runs a
// command that ends when open is called for the Task.
func newCrewRun(t *testing.T, gated ...string) *crewRun {
	t.Helper()
	r := &crewRun{t: t, gates: t.TempDir(), argsLog: filepath.Join(t.TempDir(), "args.log")}
	var record string
	r.dir, r.short, r.id, _, record = implementedRepo(t)
	setEnv(t, "FAKECLAUDE_ARGS_LOG", r.argsLog)
	gates := filepath.ToSlash(r.gates)
	wait := ""
	if len(gated) > 0 {
		wait = `case "$n" in ` + strings.Join(gated, "|") + `) touch '` + gates + `'/$n.began; until [ -f '` + gates + `'/$n ]; do sleep 0.05; done;; esac; `
	}
	setEnv(t, "FAKECLAUDE_EXEC", `n=$(basename "$PWD"); `+wait+sessionScript(t, record))
	return r
}

func (r *crewRun) start() {
	r.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done, ended := goRunner(ctx, r.t, r.dir, r.short), make(chan struct{})
	r.ended = ended
	go func() {
		r.err = <-done
		close(ended)
	}()
	r.t.Cleanup(func() {
		cancel()
		select {
		case <-ended:
		case <-time.After(20 * time.Second):
			r.t.Error("the runner did not end")
		}
	})
}

// crewTestWait is how long a test waits for the runner. Starting git is slow
// on a busy Windows machine, and only a broken runner takes all of it.
const crewTestWait = 3 * time.Minute

// eventually waits until cond holds.
func (r *crewRun) eventually(what string, cond func() bool) {
	r.t.Helper()
	for deadline := time.Now().Add(crewTestWait); !cond(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			log, _ := os.ReadFile(runDirIn(r.t, r.dir).taskLog(r.short, "T-1"))
			r.t.Fatalf("%s did not happen; the log of T-1:\n%s", what, log)
		}
	}
}

// began waits until the command of the Task runs.
func (r *crewRun) began(task string) {
	r.t.Helper()
	r.eventually("the command of "+task, func() bool { return isFile(filepath.Join(r.gates, task+".began")) })
}

func (r *crewRun) open(task string) {
	r.t.Helper()
	writeFile(r.t, filepath.Join(r.gates, task), "")
}

// wait waits for the end of the runner.
func (r *crewRun) wait() {
	r.t.Helper()
	select {
	case <-r.ended:
		if r.err != nil {
			r.t.Fatalf("the runner: %v", r.err)
		}
	case <-time.After(crewTestWait):
		r.t.Fatal("the runner did not end")
	}
}

func (r *crewRun) steer(task, text string) steerJSON {
	r.t.Helper()
	var out steerJSON
	if err := json.Unmarshal([]byte(mustStdin(r.t, r.dir, text, "crew", "steer", r.short+"/"+task, "--json")), &out); err != nil {
		r.t.Fatal(err)
	}
	if out.ID != r.short+"/"+task || out.Message == "" {
		r.t.Errorf("steer = %+v", out)
	}
	return out
}

func (r *crewRun) crewmate(task string) crewmateJSON {
	r.t.Helper()
	for _, c := range crewOf(r.t, r.dir) {
		if c.Task == task {
			return c
		}
	}
	r.t.Fatalf("no crewmate of %s", task)
	return crewmateJSON{}
}

// said are the texts of the words that the crewmate read.
func (r *crewRun) said(task string) []string {
	r.t.Helper()
	var out []string
	for _, e := range crewLogOf(r.t, r.dir, r.short+"/"+task).Entries {
		if e.Kind == agent.Read {
			out = append(out, e.From+": "+e.Text)
		}
	}
	return out
}

func (r *crewRun) starts(task string) []invocation {
	r.t.Helper()
	var out []invocation
	for _, i := range invocations(r.t, r.argsLog) {
		if strings.HasSuffix(filepath.ToSlash(i.dir), worktreeSuffix(r.short, task)) {
			out = append(out, i)
		}
	}
	return out
}

func resumes(i invocation) bool { return slices.Contains(i.opts, "--resume") }

// AC-1, AC-8, AC-9: words reach the session that works, once each and in
// order, with the rule, and the log has them.
func TestSteerReachesAWorkingCrewmate(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t, "T-1")
	stdin := filepath.Join(t.TempDir(), "stdin")
	setEnv(t, "FAKECLAUDE_STDIN_LOG", stdin)
	r.start()
	r.began("T-1")

	first := r.steer("T-1", "Use \"tabs\".\nAnd $HOME.")
	if first.State != steerWaiting {
		t.Errorf("during a command: %+v, want waiting", first)
	}
	log := crewLogOf(t, r.dir, r.short+"/T-1")
	if len(log.Unread) != 1 || log.Unread[0].ID != first.Words || log.Unread[0].Text != "Use \"tabs\".\nAnd $HOME." || log.Unread[0].From != "developer" || log.Unread[0].At.IsZero() {
		t.Errorf("unread = %+v", log.Unread)
	}
	if text := mustBfc(t, r.dir, "crew", "log", r.short+"/T-1"); !strings.Contains(text, `(not read yet) [the developer] Use "tabs".`) {
		t.Errorf("text of the log:\n%s", text)
	}
	told := make(chan steerJSON, 1)
	go func() { told <- r.steer("T-1", "No, spaces.") }()
	r.eventually("the second words", func() bool { return strings.Contains(readFile(t, stdin), "No, spaces.") })
	r.open("T-1")
	if second := <-told; second.State != steerRead {
		t.Errorf("as the command ended: %+v, want read", second)
	}
	r.wait()

	if got, want := r.said("T-1"), []string{"developer: Use \"tabs\".\nAnd $HOME.", "developer: No, spaces."}; !slices.Equal(got, want) {
		t.Errorf("said = %q, want %q", got, want)
	}
	if got := r.starts("T-1"); len(got) != 1 {
		t.Errorf("T-1 had %d processes, want one", len(got))
	} else if !strings.Contains(got[0].prompt, wordsRule("T-1")) {
		t.Errorf("the prompt of the Task lacks the rule:\n%s", got[0].prompt)
	}
	if got := strings.Count(readFile(t, stdin), "The developer says to you about T-1:"); got != 2 {
		t.Errorf("the session was told %d times who speaks, want 2", got)
	}
	if got := strings.Count(readFile(t, stdin), "do not widen it or change an acceptance criterion"); got != 4 { // two prompts, two words
		t.Errorf("the rule was given %d times, want 4", got)
	}
	log = crewLogOf(t, r.dir, r.short+"/T-1")
	for _, e := range log.Entries {
		if e.Kind == agent.Read && (e.At == nil || e.ID == "" || e.From != "developer") {
			t.Errorf("entry = %+v", e)
		}
	}
	if len(log.Unread) != 0 || taskStates(t, r.dir, r.id)["T-1"] != core.TaskCompleted {
		t.Errorf("unread = %+v, states %v", log.Unread, taskStates(t, r.dir, r.id))
	}
	if text := mustBfc(t, r.dir, "crew", "log", r.short+"/T-1"); !strings.Contains(text, "[the developer] No, spaces.") {
		t.Errorf("text of the log:\n%s", text)
	}
}

// sayAtTheEnd makes the last act of the first session of the Task write words
// for it, after the shell command before: faster than the runner looks for
// new ones.
func (r *crewRun) sayAtTheEnd(task, before string) {
	t := r.t
	t.Helper()
	m := crewWords{ID: ulid.Make().String(), From: fromFirstmate, Text: "One more thing.", At: time.Now()}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.ToSlash(filepath.Join(t.TempDir(), "words.json"))
	writeFile(t, src, string(data))
	target := filepath.ToSlash(runDirIn(t, r.dir).wordsFile(r.short, task, m.ID))
	setEnv(t, "FAKECLAUDE_EXEC", mustTestEnv(t, "FAKECLAUDE_EXEC")+`; case "$PWD" in */`+task+`) if [ ! -f '`+src+`.sent' ]; then touch '`+src+`.sent'; `+before+` mkdir -p "$(dirname '`+target+`')"; cp '`+src+`' '`+target+`'; fi;; esac`)
}

// AC-2: words that nobody read when a session gave its Task back are for the
// next one, which the same run starts.
func TestWordsAtTheEndOfAPausedSessionStartTheNext(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	r.sayAtTheEnd("T-1", `BFC_RUN= '`+filepath.ToSlash(bfcBinary(t))+`' handoff `+r.short+` T-1 -m 'Halfway.' >/dev/null;`)
	r.start()
	r.wait()

	starts := r.starts("T-1")
	if len(starts) < 2 || !strings.Contains(starts[len(starts)-1].prompt, "One more thing.") || !strings.Contains(starts[len(starts)-1].prompt, "Halfway.") {
		// The runner may have passed them on in time, to the same session.
		if len(starts) != 1 {
			t.Errorf("starts = %+v", starts)
		}
	}
	if got := r.said("T-1"); !slices.Equal(got, []string{"firstmate: One more thing."}) {
		t.Errorf("said = %q", got)
	}
}

// AC-2: words that nobody read when the session ended get one more turn of it
// before the merge; both answers are in the Handoff.
func TestWordsAtTheEndGetOneMoreTurnBeforeTheMerge(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	s, err := store.Open(r.dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	d := runDirIn(t, r.dir)
	r.sayAtTheEnd("T-1", "")
	r.start()
	r.wait()

	starts := r.starts("T-1")
	if len(starts) == 2 {
		if !resumes(starts[1]) || !strings.Contains(starts[1].prompt, "The First mate says to you about T-1:\n\nOne more thing.") {
			t.Errorf("the second start = %+v, want the session resumed with the words", starts[1])
		}
	} else if len(starts) != 1 { // the runner may have passed them on in time
		t.Errorf("T-1 had %d processes", len(starts))
	}
	if got := r.said("T-1"); !slices.Equal(got, []string{"firstmate: One more thing."}) {
		t.Errorf("said = %q", got)
	}
	hs, err := readHandoffs(t.Context(), s, r.id)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hs {
		if h.Task == "T-1" && strings.TrimSpace(h.Note) != "hi\n\nhi" {
			t.Errorf("Handoff of T-1 = %q, want the answers of both turns", h.Note)
		}
	}
	if len(d.unread(r.short, "T-1")) != 0 {
		t.Error("words were accepted and dropped")
	}
}

// AC-2: the merge and new words exclude each other.
func TestNoWordsOnceTheMergeBegan(t *testing.T) {
	t.Parallel()
	dir, short, id, _ := workingCrewmate(t)
	d := runDirIn(t, dir)
	crew := short + "/T-1"
	if begun, err := d.beginMerge(short, "T-1"); err != nil || !begun {
		t.Fatalf("beginMerge = %v, %v", begun, err)
	}
	for _, args := range [][]string{{"crew", "steer", crew, "-m", "Wait."}, {"crew", "stop", crew}} {
		if out, err := bfcIn(t, dir, args...); err == nil || !strings.Contains(err.Error(), "being merged") {
			t.Errorf("%v: %v\n%s", args, err, out)
		}
	}
	if len(d.unread(short, "T-1")) != 0 || isFile(d.halt(short, "T-1")) {
		t.Error("a refused command wrote something")
	}
	d.endTurn(short, "T-1")
	// Words first: then the merge does not begin.
	if err := d.addWords(short, "T-1", crewWords{ID: ulid.Make().String(), Text: "x"}); err != nil {
		t.Fatal(err)
	}
	if begun, err := d.beginMerge(short, "T-1"); err != nil || begun {
		t.Errorf("beginMerge with unread words = %v, %v", begun, err)
	}
	if got := taskStates(t, dir, id)["T-1"]; got != core.TaskClaimed {
		t.Errorf("T-1 is %s", got)
	}
}

// AC-3, AC-4, AC-5, AC-10, AC-12: a stopped crewmate keeps its Claim, session
// and changes, the other Task goes on, nothing but words starts it again, and
// these resume its session in the same worktree.
func TestStopKeepsTheCrewmateUntilWordsStartItAgain(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t, "T-1", "T-2")
	doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,\n  behind the setting.", "- T-2: Separate.\n  after: none", 1)
	writeRef(t, r.dir, "independent Tasks", map[string][]byte{core.PlanDir(r.id) + "/plan.md": []byte(doc)})
	as(t, r.dir, janaP)
	mustBfc(t, r.dir, "approve", r.short)
	as(t, r.dir, adaP)
	crew := r.short + "/T-1"
	r.start()
	r.began("T-1")
	r.began("T-2")
	worktree := r.starts("T-1")[0].dir
	writeFile(t, filepath.Join(worktree, "half.txt"), "half")

	began := time.Now()
	var out steerJSON
	if err := json.Unmarshal([]byte(mustBfc(t, r.dir, "crew", "stop", crew, "--json")), &out); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(began); out.State != crewStopped || !strings.Contains(out.Message, "bfc crew steer "+crew) || took > 10*time.Second {
		t.Errorf("stop = %+v after %s", out, took)
	}
	if c := r.crewmate("T-1"); c.State != crewStopped || c.StoppedBy == nil || *c.StoppedBy != "developer" || c.End != nil || c.LastReport != nil {
		t.Errorf("crewmate = %+v", c)
	}
	if text := mustBfc(t, r.dir, "crew", "status"); !strings.Contains(text, "stopped") || !strings.Contains(text, "by the developer") {
		t.Errorf("status:\n%s", text)
	}
	if p := planWork(t, r.dir, r.short); p.Phase == nil || p.Phase.Name != core.PhaseWorking || strings.Contains(p.Phase.Message, "T-1") {
		t.Errorf("phase while T-2 goes on = %+v", p.Phase)
	}
	if _, err := bfcIn(t, r.dir, "crew", "stop", crew); err == nil || !strings.Contains(err.Error(), "stopped already") {
		t.Errorf("a second stop: %v", err)
	}
	r.open("T-2")
	r.wait()

	kept := func(when string) {
		t.Helper()
		if got := taskStates(t, r.dir, r.id); got["T-1"] != core.TaskClaimed || got["T-2"] != core.TaskCompleted {
			t.Errorf("%s: states = %v", when, got)
		}
		if n := len(r.starts("T-1")); n != 1 {
			t.Errorf("%s: T-1 had %d sessions, want 1", when, n)
		}
		if readFile(t, filepath.Join(worktree, "half.txt")) != "half" {
			t.Errorf("%s: the uncommitted change is gone", when)
		}
		if st, _ := runDirIn(t, r.dir).readState(r.short); st.State != runStopped || !strings.Contains(st.Message, crew+" stays stopped by the developer") || !strings.Contains(st.Message, "bfc crew steer "+crew) {
			t.Errorf("%s: state = %+v", when, st)
		}
		if isFile(runDirIn(t, r.dir).taskLog(r.short, "change-review")) || isFile(runDirIn(t, r.dir).taskLog(r.short, "pull-request")) {
			t.Errorf("%s: a Change review or a pull request began", when)
		}
	}
	kept("after the runner ended")
	if out := mustBfc(t, r.dir, "run", r.short); !strings.Contains(out, crew+" stays stopped by the developer") {
		t.Errorf("bfc run does not say so:\n%s", out)
	}
	kept("after bfc run")
	p := planWork(t, r.dir, r.short)
	if p.Phase == nil || p.Phase.Name != core.PhaseStopped || p.Phase.Command != "bfc crew steer "+crew || len(p.Phase.WaitsOn) != 1 || !strings.Contains(p.Phase.Message, "T-1 was stopped by the developer") {
		t.Errorf("phase = %+v", p.Phase)
	}
	usage := readFile(t, filepath.Join(filepath.Dir(string(runDirIn(t, r.dir))), "usage.jsonl"))
	if !strings.Contains(usage, `"task":"T-1","duration_ms":7,"reported":true`) {
		t.Errorf("the usage log lacks the stopped session:\n%s", usage)
	}
	for _, e := range crewLogOf(t, r.dir, crew).Entries {
		if e.Kind == agent.Error {
			t.Errorf("a stop is no error: %+v", e)
		}
	}

	// Words, without a runner alive: they take the mark away.
	writeFile(t, filepath.Join(worktree, ".gitignore"), "half.txt\n.gitignore\n")
	r.open("T-1")
	steerInProcess(t, r, "T-1", "Go on, with tabs.")
	r.wait()
	starts := r.starts("T-1")
	if len(starts) != 2 || !resumes(starts[1]) || starts[1].dir != worktree || !strings.Contains(starts[1].prompt, "Go on, with tabs.") {
		t.Fatalf("starts = %+v, want the session resumed in %s with the words", starts, worktree)
	}
	if got := taskStates(t, r.dir, r.id); got["T-1"] != core.TaskCompleted || claimsOf(t, r.dir, r.id)["T-1"] != 1 {
		t.Errorf("states = %v, claims %v", got, claimsOf(t, r.dir, r.id))
	}
	var kinds []string
	for _, e := range crewLogOf(t, r.dir, crew).Entries {
		if e.Kind != "bfc" {
			kinds = append(kinds, strings.TrimSpace(string(e.Kind)+" "+e.Text))
		}
	}
	if want := []string{"words Go on, with tabs.", "text hi", "result hi"}; !slices.Equal(kinds, want) {
		t.Errorf("the log has %q, want %q: the words before the answer", kinds, want)
	}
}

// steerInProcess steers a crewmate that no runner works on. The runner that
// the command would start is one of this process, so that the test sees it end.
func steerInProcess(t *testing.T, r *crewRun, task, text string) {
	t.Helper()
	d := runDirIn(t, r.dir)
	l, _, err := d.acquire(4242, staleAfter)
	if err != nil || l == nil {
		t.Fatalf("acquire: %v", err)
	}
	l.keepAlive(t.Context(), heartbeat, func() {})
	out := r.steer(task, text)
	l.release()
	if out.State != steerStarting || !slices.Contains(d.queued(), r.short) {
		t.Errorf("steer = %+v, queue %v; want it starting", out, d.queued())
	}
	d.unqueue(r.short)
	r.start()
}

// AC-5: a runner that is alive takes the stopped Task up again, although it
// tried it in this run; the words said before the stop are not lost.
func TestWordsStartAStoppedCrewmateInTheSameRun(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t, "T-1", "T-2")
	doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,\n  behind the setting.", "- T-2: Separate.\n  after: none", 1)
	writeRef(t, r.dir, "independent Tasks", map[string][]byte{core.PlanDir(r.id) + "/plan.md": []byte(doc)})
	as(t, r.dir, janaP)
	mustBfc(t, r.dir, "approve", r.short)
	as(t, r.dir, adaP)
	r.start()
	r.began("T-1")
	r.began("T-2")
	if got := r.steer("T-1", "First."); got.State != steerWaiting {
		t.Errorf("steer = %+v", got)
	}
	mustBfc(t, r.dir, "crew", "stop", r.short+"/T-1")
	r.open("T-1")

	if got := r.steer("T-1", "Second."); got.State != steerStarting {
		t.Errorf("steer = %+v, want starting", got)
	}
	r.eventually("T-1 completed", func() bool { return taskStates(t, r.dir, r.id)["T-1"] == core.TaskCompleted })
	if got := taskStates(t, r.dir, r.id)["T-2"]; got != core.TaskClaimed {
		t.Errorf("T-2 is %s, want the same run still at work on it", got)
	}
	if got := r.said("T-1"); !slices.Equal(got, []string{"developer: First.", "developer: Second."}) {
		t.Errorf("said = %q", got)
	}
	r.open("T-2")
	r.wait()
}

// AC-5: when the session cannot be resumed, a new one gets the Task and the
// words. An interrupted crewmate needs no stop before.
func TestWordsStartAnInterruptedCrewmateWithoutItsSession(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	interruptedRun(t, r.dir, r.short)
	if c := r.crewmate("T-1"); c.State != crewInterrupted {
		t.Fatalf("crewmate = %+v", c)
	}
	// A stop only marks it.
	mustBfc(t, r.dir, "crew", "stop", r.short+"/T-1")
	if c := r.crewmate("T-1"); c.State != crewStopped {
		t.Fatalf("crewmate = %+v", c)
	}
	setEnv(t, "FAKECLAUDE_RESUME_FIXTURE", claudeFixture("badresume.jsonl"))
	setEnv(t, "FAKECLAUDE_RESUME_EXIT", "1")
	setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in "This session was interrupted"*) exit 0;; esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))

	steerInProcess(t, r, "T-1", "Use tabs.")
	r.wait()

	starts := r.starts("T-1")
	if len(starts) != 3 || !resumes(starts[1]) || resumes(starts[2]) {
		t.Fatalf("starts = %+v, want one, a failed resume and a new session", starts)
	}
	if p := starts[2].prompt; !strings.HasPrefix(p, "Implement the Task T-1") || !strings.Contains(p, "Use tabs.") {
		t.Errorf("the new session was told:\n%s", p)
	}
	if got := r.said("T-1"); !slices.Equal(got, []string{"developer: Use tabs."}) {
		t.Errorf("said = %q, want the words once", got)
	}
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted {
		t.Errorf("T-1 is %s", got)
	}
}

// AC-5: words to a paused crewmate claim its Task again, with its Handoffs and
// the words, by the runner that is alive too.
func TestWordsClaimAPausedTaskAgain(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t, "T-2")
	doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,\n  behind the setting.", "- T-2: Separate.\n  after: none", 1)
	writeRef(t, r.dir, "independent Tasks", map[string][]byte{core.PlanDir(r.id) + "/plan.md": []byte(doc)})
	as(t, r.dir, janaP)
	mustBfc(t, r.dir, "approve", r.short)
	as(t, r.dir, adaP)
	// The first session of T-1 is stuck. No First mate ran in the clone, so its
	// Task is Paused.
	once := filepath.ToSlash(filepath.Join(r.gates, "once"))
	setEnv(t, "FAKECLAUDE_EXEC", `case "$PWD" in */T-1) if [ ! -f '`+once+`' ]; then touch '`+once+`'; '`+filepath.ToSlash(bfcBinary(t))+`' crew report stuck -m 'It made no commit.' >/dev/null; exit 0; fi;; esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	r.start()
	r.eventually("T-1 paused", func() bool { return taskStates(t, r.dir, r.id)["T-1"] == core.TaskPaused })

	if got := r.steer("T-1", "Commit it."); got.State != steerStarting {
		t.Errorf("steer = %+v, want starting", got)
	}
	r.eventually("T-1 completed", func() bool { return taskStates(t, r.dir, r.id)["T-1"] == core.TaskCompleted })
	r.open("T-2")
	r.wait()

	starts := r.starts("T-1")
	if len(starts) != 2 || resumes(starts[1]) || !strings.Contains(starts[1].prompt, "made no commit") || !strings.Contains(starts[1].prompt, "Commit it.") {
		t.Errorf("starts = %+v, want a new session with the Handoff and the words", starts)
	}
	if got := claimsOf(t, r.dir, r.id)["T-1"]; got != 2 {
		t.Errorf("T-1 has %d Claims, want 2", got)
	}
}

// AC-5: words that come while the runner still follows a stop win over it. They
// start the crewmate again once its turn ended, never beside it.
func TestWordsDuringAPendingStop(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	setEnv(t, "FAKECLAUDE_HANG", "deaf-once") // the turn ends only by the kill after 5 seconds
	r.start()
	waitSession(t, r.dir, r.short, "T-1")
	d := runDirIn(t, r.dir)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		_, _ = bfcIn(t, r.dir, "crew", "stop", r.short+"/T-1")
	}()
	r.eventually("the stop", func() bool { return isFile(d.halt(r.short, "T-1")) })

	if got := r.steer("T-1", "Use tabs."); got.State != steerStarting {
		t.Errorf("steer = %+v, want starting", got)
	}
	for isFile(d.halt(r.short, "T-1")) {
		if n := len(r.starts("T-1")); n != 1 {
			t.Fatalf("%d sessions of T-1 while the first still ends", n)
		}
		time.Sleep(100 * time.Millisecond)
	}
	<-stopped
	r.wait()

	starts := r.starts("T-1")
	if len(starts) != 2 || !resumes(starts[1]) || !strings.Contains(starts[1].prompt, "Use tabs.") {
		t.Errorf("starts = %+v, want the session resumed once with the words", starts)
	}
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted || claimsOf(t, r.dir, r.id)["T-1"] != 1 {
		t.Errorf("T-1 is %s with %d Claims", got, claimsOf(t, r.dir, r.id)["T-1"])
	}
	if got := r.said("T-1"); !slices.Equal(got, []string{"developer: Use tabs."}) {
		t.Errorf("said = %q", got)
	}
}

// AC-4: a stop after words wins over them too, also while an earlier stop is
// still pending. The words stay for the next start.
func TestAStopAfterWordsDuringAPendingStop(t *testing.T) {
	t.Parallel()
	dir, short, id, _ := workingCrewmate(t)
	d, crew := runDirIn(t, dir), short+"/T-1"
	if err := writeJSON(d.halt(short, "T-1"), crewStop{By: fromFirstmate}); err != nil {
		t.Fatal(err)
	}
	mustBfc(t, dir, "crew", "steer", crew, "-m", "Use tabs.")
	if !slices.Equal(d.woken(short), []string{"T-1"}) {
		t.Fatalf("woken = %v", d.woken(short))
	}
	stop := make(chan error, 1)
	go func() {
		_, err := bfcIn(t, dir, "crew", "stop", crew)
		stop <- err
	}()
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if req, _ := readStop(d.halt(short, "T-1")); req.By == fromDeveloper {
			break
		}
	}

	_, stopped, err := d.settleHalt(short, "T-1", claimEvents(t, dir, id)[0].ID.String())

	if err != nil || !stopped {
		t.Errorf("stopped = %v, %v; want the last stop to win", stopped, err)
	}
	if err := <-stop; err != nil {
		t.Errorf("bfc crew stop: %v", err)
	}
	if got := d.unread(short, "T-1"); len(got) != 1 {
		t.Errorf("unread = %+v, want the words kept", got)
	}
}

// AC-5: words to a crewmate that gave its Task back, but whose session is still
// running, are for the next session, which begins after it.
func TestWordsWhileAPausedSessionStillRuns(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	once, gate := filepath.ToSlash(filepath.Join(r.gates, "once")), filepath.Join(r.gates, "gate")
	setEnv(t, "FAKECLAUDE_EXEC", `case "$PWD" in */T-1) if [ ! -f '`+once+`' ]; then touch '`+once+`'; BFC_RUN= '`+filepath.ToSlash(bfcBinary(t))+`' handoff `+r.short+` T-1 -m 'Halfway.' >/dev/null; until [ -f '`+filepath.ToSlash(gate)+`' ]; do sleep 0.05; done; exit 0; fi;; esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	r.start()
	r.eventually("T-1 paused", func() bool { return taskStates(t, r.dir, r.id)["T-1"] == core.TaskPaused })

	if got := r.steer("T-1", "Use tabs."); got.State != steerStarting {
		t.Errorf("steer = %+v, want starting", got)
	}
	for range 15 { // many looks of the runner, which has a free slot
		if n := len(r.starts("T-1")); n != 1 {
			t.Fatalf("%d sessions of T-1 while the first still runs", n)
		}
		time.Sleep(stopPoll)
	}
	writeFile(t, gate, "")
	r.wait()

	starts := r.starts("T-1")
	if len(starts) != 2 || resumes(starts[1]) || !strings.Contains(starts[1].prompt, "Use tabs.") || !strings.Contains(starts[1].prompt, "Halfway.") {
		t.Errorf("starts = %+v, want a new session with the Handoff and the words", starts)
	}
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted || claimsOf(t, r.dir, r.id)["T-1"] != 2 {
		t.Errorf("T-1 is %s with %d Claims", got, claimsOf(t, r.dir, r.id)["T-1"])
	}
}

// AC-6: whoever cannot use the words refuses them, says what to do instead,
// and nothing is written.
func TestSteerRefuses(t *testing.T) {
	t.Parallel()
	refused := func(t *testing.T, dir, short, id, text, want string) {
		t.Helper()
		d := runDirIn(t, dir)
		before := treeOf(t, string(d))
		out, err := bfcStdin(t, dir, text, "crew", "steer", id)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("steer %s: %v, want %q\n%s", id, err, want, out)
		}
		if after := treeOf(t, string(d)); !slices.Equal(before, after) {
			t.Errorf("steer %s wrote something:\n%q\n%q", id, before, after)
		}
	}
	t.Run("working", func(t *testing.T) {
		t.Parallel()
		dir, short, _, _ := workingCrewmate(t)
		refused(t, dir, short, short+"/T-1", " \n", "the text is empty")
		refused(t, dir, short, short+"/T-2", "x", "bfc crew status")
		refused(t, dir, short, "bfc-zzzz/T-1", "x", "bfc crew status")
		refused(t, dir, short, "../T-1", "x", "bfc crew status")
	})
	t.Run("completed", func(t *testing.T) {
		t.Parallel()
		dir, short, _ := claimedPlan(t)
		crewLog(t, dir, short, "T-1", agent.Event{Kind: agent.Text, Text: "Reading."})
		mustBfc(t, dir, "handoff", short, "T-1", "--done", "--no-checks", "none", "-m", "Done.")
		refused(t, dir, short, short+"/T-1", "x", "an edit of the plan: bfc edit "+short)
		if _, err := bfcIn(t, dir, "crew", "stop", short+"/T-1"); err == nil || !strings.Contains(err.Error(), "is completed") {
			t.Errorf("stop: %v", err)
		}
	})
	t.Run("blocked", func(t *testing.T) {
		t.Parallel()
		dir, short, _, question := pausedOnQuestion(t)
		crewLog(t, dir, short, "T-1", agent.Event{Kind: agent.Text, Text: "Which format?"})
		refused(t, dir, short, short+"/T-1", "x", question+" (“Which format does the export use?”)")
	})
}

// A runner that cannot be started gets no words, and the crewmate stays
// stopped.
func TestSteerTakesTheWordsBackWithoutARunner(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	d := runDirIn(t, dir)
	if err := d.writeRecord(short, "T-1", taskRecord{Event: claimEvents(t, dir, id)[0].ID.String(), Session: "s"}); err != nil {
		t.Fatal(err)
	}
	mustBfc(t, dir, "crew", "stop", short+"/T-1")
	ctx := withPlace(context.Background(), place{dir: dir, env: envOf(t), configDir: noConfigDir, executable: filepath.Join(t.TempDir(), "no-bfc")})
	root := newRootCmd("dev")
	root.SetArgs([]string{"crew", "steer", short + "/T-1", "-m", "Go on."})
	root.SetOut(new(strings.Builder))
	root.SetErr(new(strings.Builder))

	if err := root.ExecuteContext(ctx); err == nil || !strings.Contains(err.Error(), "was not told") {
		t.Errorf("err = %v", err)
	}

	if c := oneCrewmate(t, dir); c.State != crewStopped || len(d.unread(short, "T-1")) != 0 || len(d.woken(short)) > 0 {
		t.Errorf("crewmate = %+v, unread %v", c, d.unread(short, "T-1"))
	}
}

// AC-7: only the developer and the First mate in its own session may.
func TestOnlyTheDeveloperAndTheFirstmateSteer(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := workingCrewmate(t)
	d := runDirIn(t, dir)
	set := func(in, run, started string) {
		setEnv(t, agentEnv, in)
		setEnv(t, runEnv, run)
		setEnv(t, claude.StartedEnv, started)
	}
	for name, env := range map[string][3]string{
		"a crewmate":                      {"1", short + "/T-1", "1"},
		"a Grill inside the First mate":   {"1", firstmateMark, "1"},
		"the developer's own Claude Code": {"1", "", ""},
	} {
		set(env[0], env[1], env[2])
		for _, args := range [][]string{{"crew", "steer", short + "/T-1", "-m", "x"}, {"crew", "stop", short + "/T-1"}} {
			if _, err := bfcIn(t, dir, args...); err == nil || !strings.Contains(err.Error(), "only the developer and their First mate") {
				t.Errorf("%s, %v: %v", name, args, err)
			}
		}
	}
	if len(d.unread(short, "T-1")) != 0 || isFile(d.halt(short, "T-1")) {
		t.Fatal("a refused session wrote something")
	}
	set("1", firstmateMark, firstmateMark)
	mustBfc(t, dir, "crew", "steer", short+"/T-1", "-m", "Use tabs.")
	if got := d.unread(short, "T-1"); len(got) != 1 || got[0].From != "firstmate" {
		t.Errorf("unread = %+v", got)
	}
}

// AC-4, AC-7: bfc run stop and x still give the Task of a stopped crewmate
// back, also while the runner works on another Task.
func TestGivingAStoppedTaskBack(t *testing.T) {
	t.Parallel()
	for name, release := range map[string]func(t *testing.T, dir, short string) error{
		"bfc run stop": func(t *testing.T, dir, short string) error {
			_, err := bfcIn(t, dir, "run", "stop", short)
			return err
		},
		"x": func(t *testing.T, dir, short string) error {
			runs, err := (&tuiPlans{cmd: implementIn(t, dir).cmd}).TaskRuns(t.Context(), short)
			if err != nil || len(runs) != 1 || !runs[0].Running || !runs[0].Stopped {
				t.Errorf("runs = %+v, %v", runs, err)
			}
			return stopOneTask(implementIn(t, dir).cmd, short, "T-1")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, short, id := claimedPlan(t)
			d := runDirIn(t, dir)
			if err := d.writeRecord(short, "T-1", taskRecord{Event: claimEvents(t, dir, id)[0].ID.String()}); err != nil {
				t.Fatal(err)
			}
			mustBfc(t, dir, "crew", "stop", short+"/T-1")
			if name == "x" {
				liveRunner(t, dir)
			}
			if err := release(t, dir, short); err != nil {
				t.Fatal(err)
			}
			if got := taskStates(t, dir, id)["T-1"]; got != core.TaskPaused || isFile(d.mark(short, "T-1")) {
				t.Errorf("T-1 is %s, mark %v", got, isFile(d.mark(short, "T-1")))
			}
		})
	}
}

// mustTestEnv is a variable that the test set with setEnv.
func mustTestEnv(t *testing.T, name string) string {
	t.Helper()
	for _, kv := range envOf(t) {
		if v, ok := strings.CutPrefix(kv, name+"="); ok {
			return v
		}
	}
	t.Fatalf("%s is not set", name)
	return ""
}

// treeOf lists the files beneath dir.
func treeOf(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, e os.DirEntry, err error) error {
		if err == nil && !strings.HasSuffix(p, "lock") {
			out = append(out, p)
		}
		return err
	})
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return out
}
