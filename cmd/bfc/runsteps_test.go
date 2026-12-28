package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/room"
)

// Plan bfc-ayas T-3: the Change review, its fix sessions and the pull request
// session of the runner wait for room and count in it.

// stepsRun is a runner on a plan of two Tasks whose Change review has a round
// with a fix session. The n-th session of the fake Claude Code says in gate
// that it started, as at-<n>, and waits for go-<n>.
type stepsRun struct {
	t          *testing.T
	dir, short string
	d          runDir
	gate       string
	fits       atomic.Int32 // the room a reading finds
	done       chan error
	ended      bool
	out        bytes.Buffer // read it only after wait
}

func newStepsRun(t *testing.T) *stepsRun {
	t.Helper()
	dir, short := stepsRepo(t)
	reviewSessions(t, blockAnswer, passAnswer)
	r := &stepsRun{t: t, dir: dir, short: short, d: runDirIn(t, dir), gate: t.TempDir(), done: make(chan error, 1)}
	r.fits.Store(100)
	setRoom(t, func() (room.Reading, error) { return roomFor(int(r.fits.Load())) })
	gate := filepath.ToSlash(r.gate)
	setEnv(t, "FAKECLAUDE_EXEC", `g='`+gate+`'; n=$(($(cat "$g/count" 2>/dev/null || echo 0)+1)); echo $n > "$g/count"; : > "$g/at-$n"; while [ -d "$g" ] && [ ! -e "$g/go-$n" ]; do sleep 0.1; done; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	ctx, cancel := parallelRunContext(t)
	// Sessions that a failed test left held must end.
	t.Cleanup(func() {
		cancel()
		_ = os.RemoveAll(r.gate)
		if !r.ended {
			select {
			case err := <-r.done:
				t.Logf("the runner ended in the cleanup: %v", err)
			case <-time.After(30 * time.Second):
			}
		}
	})
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, dir))
	go func() { r.done <- runRunner(ctx, cmd, r.d, short, &r.out) }()
	return r
}

func (r *stepsRun) until(what string, ok func() bool) {
	r.t.Helper()
	deadline := time.Now().Add(3 * time.Minute)
	for !ok() {
		select {
		case err := <-r.done:
			r.ended = true
			r.t.Fatalf("the runner ended before %s: %v\n%s", what, err, r.out.String())
		default:
		}
		if time.Now().After(deadline) {
			r.t.Fatalf("waited in vain for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (r *stepsRun) started(n int) bool { return isFile(filepath.Join(r.gate, fmt.Sprintf("at-%d", n))) }

func (r *stepsRun) release(n int) {
	r.t.Helper()
	writeFile(r.t, filepath.Join(r.gate, fmt.Sprintf("go-%d", n)), "")
}

// read makes the next reading find room for fits.
func (r *stepsRun) read(fits int) {
	r.t.Helper()
	r.fits.Store(int32(fits))
	if err := r.d.changeRoom(func(l *roomLedger) bool {
		l.Reading = nil
		return true
	}); err != nil {
		r.t.Fatal(err)
	}
}

// fill puts a question to work beside what works, and leaves no room.
func (r *stepsRun) fill() (empty func()) {
	r.t.Helper()
	r.read(100)
	if _, err := r.d.lookAround(r.t.Context(), roomIn(r.t)); err != nil {
		r.t.Fatal(err)
	}
	empty = holdRoom(r.t, r.d)
	r.read(0)
	return empty
}

// toTheSteps releases T-1 and T-2 and leaves no room for what follows.
func (r *stepsRun) toTheSteps() (empty func()) {
	r.t.Helper()
	r.release(1)
	r.until("the session of T-2", func() bool { return r.started(2) })
	empty = r.fill()
	r.release(2)
	return empty
}

func (r *stepsRun) wait() error {
	r.t.Helper()
	select {
	case err := <-r.done:
		r.ended = true
		return err
	case <-time.After(3 * time.Minute):
		r.t.Fatal("the runner did not end")
		return nil
	}
}

func roomIDs(entries []roomEntry) []string {
	var ids []string
	for _, e := range entries {
		ids = append(ids, e.ID)
	}
	return ids
}

// stepsOfPlan are the IDs of the plan in room.json, at work and in the line.
func (r *stepsRun) stepsOfPlan() []string {
	l := r.d.readRoom()
	return slices.DeleteFunc(append(roomIDs(l.Working), roomIDs(l.Line)...), func(id string) bool { return shortOf(id) != r.short })
}

// AC-6, AC-7, AC-8: without room no reviewer, fix or pull request session
// starts, bfc work shows the step as Queued, and it starts by itself once
// nothing works, whatever the reading says. While it runs it counts in the room.
func TestTheStepsOfTheRunnerWaitForRoom(t *testing.T) {
	t.Parallel()
	r := newStepsRun(t)
	empty := r.toTheSteps()
	steps := []struct{ step, name string }{
		{core.StepChangeReview, "The Change review"}, // the reviewer
		{core.StepChangeReview, "The Change review"}, // its fix session
		{core.StepChangeReview, "The Change review"}, // the reviewer again
		{core.StepPullRequest, "The pull request"},
	}
	for i, s := range steps {
		n, id := i+3, r.short+"/"+s.step
		r.until(fmt.Sprintf("session %d in the line", n), func() bool { return slices.Contains(roomIDs(r.d.readRoom().Line), id) })
		time.Sleep(3 * stopPoll)
		if r.started(n) {
			t.Fatalf("session %d started without room", n)
		}
		p := workOfPlan(t, r.dir, r.short).Phase
		if p.Name != core.PhaseQueued || !strings.Contains(p.Message, s.name+" waits "+forRoom) {
			t.Errorf("session %d: phase = %+v", n, p)
		}

		empty() // nothing works, although the reading finds no room
		r.until(fmt.Sprintf("session %d", n), func() bool { return r.started(n) })
		l := r.d.readRoom()
		l.prune(r.d.holds)
		if got := roomIDs(l.Working); !slices.Equal(got, []string{id}) || len(l.Line) != 0 {
			t.Errorf("session %d: at work %q, in the line %q; want %q at work", n, got, roomIDs(l.Line), id)
		}
		// With room for one, nothing starts beside it.
		r.read(1)
		if _, err := r.d.lookAround(t.Context(), roomIn(t)); err != nil {
			t.Fatal(err)
		}
		rec, _, err := r.d.readLock(staleAfter)
		if err != nil {
			t.Fatal(err)
		}
		if starts, err := r.d.askRoom("bfc-zzzz/T-1", rec.Token); err != nil || starts {
			t.Errorf("session %d: a Task started beside it: %v", n, err)
		}
		if err := r.d.leaveRoom("bfc-zzzz/T-1"); err != nil {
			t.Fatal(err)
		}
		if i < len(steps)-1 {
			empty = r.fill()
		}
		r.release(n)
	}
	if err := r.wait(); err != nil {
		t.Fatalf("run: %v\n%s", err, r.out.String())
	}
	if st, _ := r.d.readState(r.short); st.State != runFinished {
		t.Errorf("state = %+v\n%s", st, r.out.String())
	}
	if got := r.stepsOfPlan(); len(got) != 0 {
		t.Errorf("left in the room: %q", got)
	}
}

// A step that is stopped, while it waits or while its session runs, gives its
// place back.
func TestAStoppedStepGivesItsRoomBack(t *testing.T) {
	t.Parallel()
	for _, at := range []string{"waiting", "running"} {
		t.Run(at, func(t *testing.T) {
			t.Parallel()
			r := newStepsRun(t)
			empty := r.toTheSteps()
			id := r.short + "/" + core.StepChangeReview
			r.until("the Change review in the line", func() bool { return slices.Contains(roomIDs(r.d.readRoom().Line), id) })
			if at == "running" {
				empty()
				r.until("the reviewer", func() bool { return r.started(3) })
				if got := r.stepsOfPlan(); !slices.Equal(got, []string{id}) {
					t.Errorf("in the room = %q", got)
				}
			}

			mustBfc(t, r.dir, "run", "stop", r.short)

			if err := r.wait(); err != nil {
				t.Fatalf("run: %v\n%s", err, r.out.String())
			}
			if st, _ := r.d.readState(r.short); st.State != runStopped {
				t.Errorf("state = %+v", st)
			}
			if got := r.stepsOfPlan(); len(got) != 0 {
				t.Errorf("left in the room: %q", got)
			}
		})
	}
}

// The pull request step that is stopped while it gets its room gives it back.
func TestAPullRequestStepStoppedWhileItGetsRoomGivesItBack(t *testing.T) {
	t.Parallel()
	r := newStepsRun(t)
	empty := r.toTheSteps()
	// The reviewer, its fix session and the reviewer again.
	for n := 3; n <= 5; n++ {
		id := r.short + "/" + core.StepChangeReview
		r.until("the Change review in the line", func() bool { return slices.Contains(roomIDs(r.d.readRoom().Line), id) })
		empty()
		r.until(fmt.Sprintf("session %d", n), func() bool { return r.started(n) })
		empty = r.fill()
		r.release(n)
	}
	id := r.short + "/" + core.StepPullRequest
	r.until("the pull request in the line", func() bool { return slices.Contains(roomIDs(r.d.readRoom().Line), id) })

	// Right after a reading the step reads no other one for a while: it takes
	// the lock of the room next to ask for its room.
	r.until("a fresh reading", func() bool {
		reading := r.d.readRoom().Reading
		return reading != nil && time.Since(reading.At) < time.Second
	})

	// The step hangs on the lock of the room while the stop arrives, and then
	// finds that nothing works.
	if err := lockedFile(filepath.Join(string(r.d), "room.lock"), "the room", func() error {
		l := r.d.readRoom()
		l.Working = nil
		if err := writeJSON(r.d.roomFile(), l); err != nil {
			return err
		}
		time.Sleep(3 * stopPoll) // the step is at the lock now
		if err := r.d.requestStop(r.short); err != nil {
			return err
		}
		time.Sleep(5 * stopPoll) // the runner has seen the stop
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if err := r.wait(); err != nil {
		t.Fatalf("run: %v\n%s", err, r.out.String())
	}
	if r.started(6) {
		t.Error("the session of the pull request started")
	}
	if st, _ := r.d.readState(r.short); st.State != runStopped {
		t.Errorf("state = %+v", st)
	}
	if got := r.stepsOfPlan(); len(got) != 0 {
		t.Errorf("left in the room: %q", got)
	}
}

// A step whose session the limit of the subscription refuses gives its place
// back.
func TestARefusedStepGivesItsRoomBack(t *testing.T) {
	t.Parallel()
	for name, prompt := range map[string]string{"review": "You review the change", "fix": "A Change review", "pull request": "Every Task of the plan"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, short := stepsRepo(t)
			reviewSessions(t, blockAnswer, passAnswer)
			setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in "`+prompt+`"*) `+refusal(t, "five_hour", time.Now().Add(time.Hour))+`; exit 0;; esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))

			out, err := bfcIn(t, dir, "run", short)
			if err != nil {
				t.Fatalf("run: %v\n%s", err, out)
			}
			d := runDirIn(t, dir)
			if st, _ := d.readState(short); st.State != runLimit {
				t.Errorf("state = %+v\n%s", st, out)
			}
			if l := d.readRoom(); len(l.Working) != 0 || len(l.Line) != 0 {
				t.Errorf("left in the room: %q at work, %q in the line", roomIDs(l.Working), roomIDs(l.Line))
			}
		})
	}
}
