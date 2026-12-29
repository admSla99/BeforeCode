package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/room"
)

// Plan bfc-ayas T-2: one runner works several plans at once.

// twoPlans is a clone with two approved plans, a and b, whose Tasks write the
// same files, and a runner on a. Each session of the fake Claude Code says in
// gate that it started, as <Short ID>/<Task or step>.started, and waits while
// the file .hold of the same name is there; with .fail there it ends with an
// error.
type twoPlans struct {
	t          *testing.T
	dir        string
	a, b       string
	idA, idB   ulid.ULID
	gate       string
	d          runDir // resolved once: until polls, and git may not read a config that is being written
	ctx        context.Context
	done       chan error
	out        bytes.Buffer // read it only after wait
	hasStarted bool
	hasEnded   bool
}

func newTwoPlans(t *testing.T) *twoPlans {
	t.Helper()
	dir, _, _ := twoClones(t)
	commit(t, dir)
	p := &twoPlans{t: t, dir: dir, gate: t.TempDir(), d: runDirIn(t, dir)}
	p.a, p.idA = approvedTwoTasks(t, dir, "Payments")
	p.b, p.idB = approvedTwoTasks(t, dir, "Exports")
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"), "version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\nclaude:\n  command: '"+fakeClaude(t)+"'\n")
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	gate := filepath.ToSlash(p.gate)
	setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in "You review the change"*) k=$(basename "$(dirname "$PWD")")/review;; *) k=$BFC_RUN;; esac; g='`+gate+`'; mkdir -p "$g/${k%/*}"; : > "$g/$k.started"; while [ -e "$g/$k.hold" ]; do sleep 0.1; done; [ -e "$g/$k.fail" ] && exit 1; `+sessionScript(t, filepath.Join(t.TempDir(), "sessions")))
	ctx, cancel := parallelRunContext(t)
	p.ctx = ctx
	// Sessions that a failed test left held must end.
	t.Cleanup(func() {
		cancel()
		_ = os.RemoveAll(p.gate)
		if p.hasStarted && !p.hasEnded {
			select {
			case err := <-p.done:
				t.Logf("the runner ended in the cleanup: %v", err)
			case <-time.After(30 * time.Second):
			}
		}
	})
	return p
}

// mark writes the file <name>.<kind> in the gate.
func (p *twoPlans) mark(name, kind string) {
	p.t.Helper()
	path := filepath.Join(p.gate, filepath.FromSlash(name)+"."+kind)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		p.t.Fatal(err)
	}
	writeFile(p.t, path, "")
}

func (p *twoPlans) release(name string) {
	p.t.Helper()
	if err := os.Remove(filepath.Join(p.gate, filepath.FromSlash(name)+".hold")); err != nil {
		p.t.Fatal(err)
	}
}

func (p *twoPlans) started(name string) bool {
	return isFile(filepath.Join(p.gate, filepath.FromSlash(name)+".started"))
}

// until waits for what, while the runner is alive.
func (p *twoPlans) until(what string, ok func() bool) {
	p.t.Helper()
	deadline := time.Now().Add(3 * time.Minute)
	for !ok() {
		select {
		case err := <-p.done:
			p.hasEnded = true
			p.t.Fatalf("the runner ended before %s: %v\n%s", what, err, p.out.String())
		default:
		}
		if time.Now().After(deadline) {
			p.t.Fatalf("waited in vain for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (p *twoPlans) untilStarted(name string) {
	p.t.Helper()
	p.until(name+" to start", func() bool { return p.started(name) })
}

// run starts the runner on a.
func (p *twoPlans) run() {
	p.t.Helper()
	p.runWith(p.ctx)
}

// runWith starts the runner on a until ctx ends.
func (p *twoPlans) runWith(ctx context.Context) {
	p.t.Helper()
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(p.t, p.dir))
	p.done, p.hasStarted = make(chan error, 1), true
	go func() { p.done <- runRunner(ctx, cmd, p.d, p.a, &p.out) }()
}

// handB gives b to the runner that is alive.
func (p *twoPlans) handB() {
	p.t.Helper()
	if out := mustBfc(p.t, p.dir, "run", p.b); !strings.Contains(out, "handed "+p.b) {
		p.t.Fatalf("bfc run %s:\n%s", p.b, out)
	}
}

// wait waits for the runner to end and returns its error.
func (p *twoPlans) wait() error {
	p.t.Helper()
	select {
	case err := <-p.done:
		p.hasEnded = true
		return err
	case <-p.ctx.Done():
		p.t.Fatal("the runner did not end")
		return nil
	}
}

func (p *twoPlans) state(short string) string {
	st, _ := p.d.readState(short)
	return st.State
}

// delivered checks that the plan reached its pull request with the work of
// both its Tasks on the pushed branch.
func (p *twoPlans) delivered(short string, id ulid.ULID, branch string) {
	p.t.Helper()
	if !p.started(short + "/" + pullRequestWork) {
		p.t.Errorf("%s had no session for its pull request", short)
	}
	if got := p.state(short); got != runFinished {
		p.t.Errorf("%s is %q, want %q", short, got, runFinished)
	}
	if got := taskStates(p.t, p.dir, id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		p.t.Errorf("%s: states = %v", short, got)
	}
	for _, task := range []string{"T-1", "T-2"} {
		// One line per plan: the other plan's work is not merged into this one.
		if got := gitIn(p.t, p.dir, "show", "origin/"+branch+":"+task+".txt"); got != "run" {
			p.t.Errorf("%s of %s = %q", task, short, got)
		}
	}
}

// AC-1, AC-2, AC-11, AC-15: a plan handed over while the other is at a Task, in
// its Change review or in its pull request session is worked at once, up to its
// own pull request.
func TestRunnerWorksPlansSideBySide(t *testing.T) {
	t.Parallel()
	for _, at := range []string{"T-1", "review", pullRequestWork} {
		t.Run(at, func(t *testing.T) {
			t.Parallel()
			p := newTwoPlans(t)
			held := p.a + "/" + at
			p.mark(held, "hold")
			p.run()
			p.untilStarted(held)

			p.handB()

			// b gets as far as its pull request while the session of a runs on.
			p.until(p.b+" to finish", func() bool { return p.state(p.b) == runFinished })
			if got := p.state(p.a); got != runRunning {
				t.Errorf("%s is %q while its session runs", p.a, got)
			}
			p.release(held)
			if err := p.wait(); err != nil {
				t.Fatalf("run: %v\n%s", err, p.out.String())
			}
			p.delivered(p.a, p.idA, p.a+"-payments")
			p.delivered(p.b, p.idB, p.b+"-exports")
			lines := strings.Split(strings.TrimSpace(p.out.String()), "\n")
			for _, line := range lines {
				if !strings.Contains(line, p.a) && !strings.Contains(line, p.b) {
					t.Errorf("a line of the runner names no plan: %q", line)
				}
			}
			for _, short := range []string{p.a, p.b} {
				if !slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, short+": claimed T-1") }) {
					t.Errorf("no line says that %s claimed T-1:\n%s", short, p.out.String())
				}
			}
		})
	}
}

// A step that waits for room reads the computer beside the other plans: one of
// them claims its Task while the reading hangs.
func TestAReadingOfAStepHoldsNoOtherPlanUp(t *testing.T) {
	t.Parallel()
	p := newTwoPlans(t)
	var fits, readers atomic.Int32
	var hang atomic.Bool
	fits.Store(100)
	read := make(chan struct{})
	answer := sync.OnceFunc(func() { close(read) })
	t.Cleanup(answer)
	setRoom(t, func() (room.Reading, error) {
		if hang.Load() {
			readers.Add(1)
			<-read
		}
		return roomFor(int(fits.Load()))
	})
	p.mark(p.a+"/T-2", "hold")
	p.mark(p.b+"/T-1", "hold")
	p.run()
	p.untilStarted(p.a + "/T-2")

	// A question takes the last room, so that b waits in the line before the
	// Change review of a.
	forget := func() {
		if err := p.d.changeRoom(func(l *roomLedger) bool {
			l.Reading = nil
			return true
		}); err != nil {
			t.Fatal(err)
		}
	}
	forget()
	if _, err := p.d.lookAround(t.Context(), roomIn(t)); err != nil {
		t.Fatal(err)
	}
	empty := holdRoom(t, p.d)
	fits.Store(0)
	forget()
	p.handB()
	p.until(p.b+" in the line", func() bool { return slices.Contains(roomIDs(p.d.readRoom().Line), p.b+"/T-1") })
	hang.Store(true)
	forget()
	// The runs of a and of b each read for the Tasks in the line. Once both
	// hang, the next reading can only be that of the Change review of a.
	p.until("the readings for the Tasks", func() bool { return readers.Load() == 2 })
	p.release(p.a + "/T-2")
	p.until("the reading of the Change review", func() bool {
		return readers.Load() == 3 && slices.Contains(roomIDs(p.d.readRoom().Line), p.a+"/"+core.StepChangeReview)
	})

	empty() // nothing works, so b is next, whatever a reading says

	p.untilStarted(p.b + "/T-1")
	if got := taskStates(t, p.dir, p.idB)["T-1"]; got != core.TaskClaimed {
		t.Errorf("T-1 of the other plan is %s", got)
	}
	fits.Store(100)
	answer()
	p.release(p.b + "/T-1")
	if err := p.wait(); err != nil {
		t.Fatalf("run: %v\n%s", err, p.out.String())
	}
	p.delivered(p.a, p.idA, p.a+"-payments")
	p.delivered(p.b, p.idB, p.b+"-exports")
}

// AC-12: a plan is never in no queue and without the state running, or a runner
// killed at that moment would forget it.
func TestAPlanOffTheQueueSaysRunning(t *testing.T) {
	t.Parallel()
	p := newTwoPlans(t)
	p.mark(p.a+"/T-1", "hold")
	p.mark(p.b+"/T-1", "hold")
	p.run()
	p.untilStarted(p.a + "/T-1")

	if err := p.d.handOver(p.b); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(time.Minute); slices.Contains(p.d.queued(), p.b); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the runner left the plan in the queue")
		}
	}
	if got := p.d.unfinished(); !slices.Contains(got, p.b) {
		t.Errorf("off the queue, but a new runner would go on only with %q", got)
	}

	p.release(p.a + "/T-1")
	p.release(p.b + "/T-1")
	if err := p.wait(); err != nil {
		t.Fatalf("run: %v\n%s", err, p.out.String())
	}
}

// AC-9: bfc run stop of one plan releases its Task; the other plan goes on to
// its end.
func TestRunStopOfOnePlanLeavesTheOther(t *testing.T) {
	t.Parallel()
	p := newTwoPlans(t)
	p.mark(p.a+"/T-1", "hold")
	p.mark(p.b+"/T-1", "hold")
	p.run()
	p.untilStarted(p.a + "/T-1")
	p.handB()
	p.untilStarted(p.b + "/T-1")

	mustBfc(t, p.dir, "run", "stop", p.a)

	p.until(p.a+" to stop", func() bool { return p.state(p.a) == runStopped })
	if got := taskStates(t, p.dir, p.idA)["T-1"]; got != core.TaskPaused {
		t.Errorf("T-1 of the stopped plan is %s", got)
	}
	if out := mustBfc(t, p.dir, "show", p.a); !strings.Contains(out, "stopped with bfc run stop") {
		t.Errorf("no Handoff says that %s was stopped:\n%s", p.a, out)
	}
	if got := taskStates(t, p.dir, p.idB)["T-1"]; got != core.TaskClaimed {
		t.Errorf("T-1 of the other plan is %s", got)
	}
	p.release(p.b + "/T-1")
	if err := p.wait(); err != nil {
		t.Fatalf("run: %v\n%s", err, p.out.String())
	}
	p.delivered(p.b, p.idB, p.b+"-exports")
	if got := p.state(p.a); got != runStopped {
		t.Errorf("%s is %q at the end", p.a, got)
	}
}

// AC-10: the failure of one plan does not end the other, and the runner reports
// it when it ends.
func TestRunFailureOfOnePlanLeavesTheOther(t *testing.T) {
	t.Parallel()
	p := newTwoPlans(t)
	p.mark(p.a+"/T-1", "hold")
	p.mark(p.a+"/T-1", "fail")
	p.mark(p.b+"/T-1", "hold")
	p.run()
	p.untilStarted(p.a + "/T-1")
	p.handB()
	p.untilStarted(p.b + "/T-1")

	p.release(p.a + "/T-1")

	p.until(p.a+" to fail", func() bool { return p.state(p.a) == runFailed })
	p.release(p.b + "/T-1")
	err := p.wait()
	if err == nil || !strings.Contains(err.Error(), p.a+": ") || strings.Contains(err.Error(), p.b) {
		t.Errorf("the runner reports %v, want the failure of %s alone", err, p.a)
	} else {
		for _, line := range strings.Split(err.Error(), "\n") {
			if !strings.Contains(line, p.a) {
				t.Errorf("a line of the failure names no plan: %q", line)
			}
		}
	}
	p.delivered(p.b, p.idB, p.b+"-exports")
}

// A plan removes only its own entries from the line: the others of the same
// runner keep their place.
func TestStayInLineKeepsTheOtherPlans(t *testing.T) {
	t.Parallel()
	d := runDir(t.TempDir())
	lock, _, err := d.acquire(os.Getpid(), staleAfter)
	if err != nil || lock == nil {
		t.Fatalf("acquire: %v", err)
	}
	defer lock.release()
	rec, _, err := d.readLock(staleAfter)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"bfc-aaaa/T-1", "bfc-aaaa/T-2", "bfc-bbbb/T-1"} {
		if err := d.changeRoom(func(l *roomLedger) bool {
			l.Line = append(l.Line, roomEntry{ID: id, At: time.Now().UTC(), Token: rec.Token})
			return true
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.stayInLine(rec.Token, "bfc-aaaa", []string{"bfc-aaaa/T-2"}); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range d.readRoom().Line {
		got = append(got, e.ID)
	}
	if want := []string{"bfc-aaaa/T-2", "bfc-bbbb/T-1"}; !slices.Equal(got, want) {
		t.Errorf("the line = %q, want %q", got, want)
	}
}
