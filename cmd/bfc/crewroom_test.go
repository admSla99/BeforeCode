package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/room"
)

// Issue #323, plan bfc-8dfc: crewmates start when the computer has room.

// readingAt is a reading whose window began at the time, with room for n more.
func readingAt(at time.Time, n int) *roomReading {
	r, _ := roomFor(n)
	r.Began = at
	return &roomReading{Reading: r, At: at.Add(time.Second)}
}

// AC-4: a reading does not show what just started, so it counts with all that
// it needs until a reading that began 10 seconds later.
func TestAReadingStartsNoMoreThanItHasRoomFor(t *testing.T) {
	t.Parallel()
	now, ten := time.Now(), 10*time.Second
	var l roomLedger
	starts := func(at time.Time) (n int) {
		for i := range 10 {
			id := fmt.Sprintf("bfc-aaaa/T-%d", i+1)
			if slices.ContainsFunc(l.Working, byID(id)) {
				continue
			}
			if ok, _ := l.ask(id, "runner", at); ok {
				n++
			}
		}
		return n
	}
	l.Reading = readingAt(now.Add(-2*time.Second), 3)
	if n := starts(now); n != 3 {
		t.Errorf("room for three started %d of ten", n)
	}
	l.Reading = readingAt(now.Add(ten-time.Millisecond), 3)
	if n := starts(now.Add(ten + time.Second)); n != 0 {
		t.Errorf("a reading that began before the starts settled started %d more", n)
	}
	l.Reading = readingAt(now.Add(ten), 2)
	if n := starts(now.Add(ten + time.Second)); n != 2 {
		t.Errorf("a reading that shows the three, with room for two more, started %d", n)
	}
	l.Reading = readingAt(now.Add(time.Minute), 3)
	if n := starts(now.Add(time.Minute + roomFresh + 2*time.Second)); n != 0 {
		t.Errorf("an old reading started %d", n)
	}
	if len(l.Working) != 5 || len(l.Line) != 5 || l.first() != "bfc-aaaa/T-6" {
		t.Errorf("at work %v, in the line %v", l.Working, l.Line)
	}
}

// AC-5: without one at work the first starts whatever the reading says.
func TestOneCrewmateAlwaysStarts(t *testing.T) {
	t.Parallel()
	now := time.Now()
	for name, r := range map[string]*roomReading{
		"no reading": nil, "no room": readingAt(now, 0), "a reading that failed": {At: now, Error: "no /proc"},
	} {
		l := roomLedger{Reading: r}
		if ok, _ := l.ask("bfc-aaaa/T-1", "runner", now); !ok {
			t.Errorf("%s: the only one did not start", name)
		}
		if ok, _ := l.ask("bfc-aaaa/T-2", "runner", now); ok {
			t.Errorf("%s: a second one started", name)
		}
	}
}

// AC-6: questions stand before the Tasks, each group in the order it came.
func TestQuestionsStartBeforeTasks(t *testing.T) {
	t.Parallel()
	now := time.Now()
	l := roomLedger{Working: []roomEntry{{ID: "bfc-aaaa/T-1", At: now.Add(-time.Minute)}}, Reading: readingAt(now, 0)}
	ids := []string{"bfc-aaaa/T-3", "crew-2222", "bfc-aaaa/T-2", "crew-3333"}
	for _, id := range ids {
		if ok, _ := l.ask(id, "x", now); ok {
			t.Fatalf("%s started without room", id)
		}
	}
	l.Reading = readingAt(now, 100)
	var order []string
	for len(l.Line) > 0 {
		for _, id := range ids {
			if slices.ContainsFunc(l.Line, byID(id)) {
				if ok, _ := l.ask(id, "x", now); ok {
					order = append(order, id)
				}
			}
		}
	}
	if want := []string{"crew-2222", "crew-3333", "bfc-aaaa/T-3", "bfc-aaaa/T-2"}; !slices.Equal(order, want) {
		t.Errorf("order = %v, want %v", order, want)
	}
	if len(l.Working) != 5 {
		t.Errorf("at work = %v: one was stopped", l.Working)
	}
}

// Plan bfc-ayas AC-3, AC-4, AC-5: plans take turns. After the questions, room
// goes to the plan with the fewest at work, among equals to who waits longest.
func TestPlansTakeTurnsForRoom(t *testing.T) {
	t.Parallel()
	entries := func(ids []string) (out []roomEntry) {
		for _, id := range ids {
			out = append(out, roomEntry{ID: id})
		}
		return out
	}
	for name, c := range map[string]struct {
		working, line []string
		want          string
	}{
		"fewest at work": {
			working: []string{"bfc-aaaa/T-1"},
			line:    []string{"bfc-aaaa/T-2", "bfc-bbbb/T-1"},
			want:    "bfc-bbbb/T-1",
		},
		"equals: who waits longest": {
			working: []string{"bfc-aaaa/T-1", "bfc-bbbb/T-1"},
			line:    []string{"bfc-bbbb/T-2", "bfc-aaaa/T-2"},
			want:    "bfc-bbbb/T-2",
		},
		"nothing at work": {
			line: []string{"bfc-aaaa/T-1", "bfc-bbbb/T-1"},
			want: "bfc-aaaa/T-1",
		},
		"a step at work counts for its plan": {
			working: []string{"bfc-aaaa/change-review"},
			line:    []string{"bfc-aaaa/T-2", "bfc-bbbb/T-1"},
			want:    "bfc-bbbb/T-1",
		},
		"a step in the line takes turns": {
			working: []string{"bfc-aaaa/T-1"},
			line:    []string{"bfc-aaaa/T-2", "bfc-bbbb/pull-request"},
			want:    "bfc-bbbb/pull-request",
		},
		"questions at work count for no plan": {
			working: []string{"crew-1111", "bfc-bbbb/T-1"},
			line:    []string{"bfc-bbbb/T-2", "bfc-aaaa/T-1"},
			want:    "bfc-aaaa/T-1",
		},
		"a question first": {
			working: []string{"bfc-aaaa/T-1"},
			line:    []string{"bfc-bbbb/T-1", "bfc-cccc/change-review", "crew-2222", "crew-3333"},
			want:    "crew-2222",
		},
		"an empty line": {working: []string{"bfc-aaaa/T-1"}},
	} {
		l := roomLedger{Working: entries(c.working), Line: entries(c.line)}
		if got := l.first(); got != c.want {
			t.Errorf("%s: first = %q, want %q", name, got, c.want)
		}
	}
}

// holdRoom is a question of this process that is at work in the clone.
func holdRoom(t *testing.T, d runDir) (release func()) {
	t.Helper()
	const id = "crew-9999"
	lock, _, err := d.questionRun(id).acquire(os.Getpid(), staleAfter)
	if err != nil || lock == nil {
		t.Fatalf("no lock: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	lock.keepAlive(ctx, heartbeat, func() {})
	if ok, err := d.askRoom(id, lock.token); !ok || err != nil {
		t.Fatalf("it did not start: %v", err)
	}
	var once sync.Once
	release = func() {
		once.Do(func() {
			lock.release()
			cancel()
		})
	}
	t.Cleanup(release)
	return release
}

// AC-4, AC-5: many that ask at the same moment never share the last room, and
// one whose process died gives its room back.
func TestTheLastRoomGoesToOne(t *testing.T) {
	t.Parallel()
	d := runDir(t.TempDir())
	release := holdRoom(t, d)
	runner, _, err := d.acquire(os.Getpid(), staleAfter)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.lookAround(t.Context(), func(context.Context) (room.Reading, error) { return roomFor(1) }); err != nil {
		t.Fatal(err)
	}
	// The room is there once: the reading saw the first, not who starts now.
	if err := d.changeRoom(func(l *roomLedger) bool {
		l.Reading.Began = time.Now()
		l.Working[0].At = time.Now().Add(-time.Minute)
		return true
	}); err != nil {
		t.Fatal(err)
	}
	var started atomic.Int32
	var all sync.WaitGroup
	for i := range 8 {
		all.Go(func() {
			for range 5 {
				if ok, err := d.askRoom(fmt.Sprintf("bfc-aaaa/T-%d", i+1), runner.token); err != nil {
					t.Error(err)
				} else if ok {
					started.Add(1)
					return
				}
			}
		})
	}
	all.Wait()
	if started.Load() != 1 {
		t.Errorf("%d started in the last room", started.Load())
	}
	release()
	runner.release()
	if l := d.readRoom(); len(l.Working) != 2 {
		t.Fatalf("at work = %v", l.Working)
	}
	next, _, err := d.acquire(os.Getpid(), staleAfter)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := d.askRoom("bfc-aaaa/T-9", next.token); !ok || err != nil {
		t.Errorf("the dead still hold the room: %v, %v", ok, err)
	}
	if w := d.waiting(); len(w) != 0 {
		t.Errorf("the dead still wait: %v", w)
	}
}

// AC-7, AC-3: a Task that waits is Queued with its reason, has no Claim and
// starts by itself. A reading that fails is told and starts nothing.
func TestATaskWaitsForRoom(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	var works atomic.Bool
	setRoom(t, func() (room.Reading, error) {
		if works.Load() {
			return roomFor(2) // one of them for the question
		}
		return room.Reading{}, errors.New("the sensor is gone")
	})
	d := runDirIn(t, r.dir)
	holdRoom(t, d)
	r.start()
	r.eventually("the reading", func() bool {
		log, _ := os.ReadFile(d.taskLog(r.short, "plan"))
		return strings.Contains(string(log), "the sensor is gone")
	})
	if n := len(claimsOf(t, r.dir, r.id)); n != 0 {
		t.Errorf("%d Claims while it waits", n)
	}

	st := statusOf(t, r.dir)
	if len(st.Crewmates) != 0 || len(st.Queued.Crewmates) != 1 {
		t.Fatalf("status = %+v", st)
	}
	c := st.Queued.Crewmates[0]
	if c.ID != r.short+"/T-1" || c.State != crewQueued || c.Wait == nil || c.Wait.Reason != "room" || time.Since(c.Wait.Since) > crewTestWait || c.Start != nil {
		t.Errorf("queued = %+v, wait %+v", c, c.Wait)
	}
	if out := mustBfc(t, r.dir, "crew", "status"); !strings.Contains(out, "queued") || !strings.Contains(out, waitsForRoom) {
		t.Errorf("crew status:\n%s", out)
	}
	var w workJSON
	if err := json.Unmarshal([]byte(mustBfc(t, r.dir, "work", "--local", "--json")), &w); err != nil {
		t.Fatal(err)
	}
	p := w.Plans[slices.IndexFunc(w.Plans, func(p workPlanJSON) bool { return p.ShortID == r.short })]
	if p.Phase.Name != core.PhaseQueued || !strings.Contains(p.Phase.Message, "T-1 "+waitsForRoom) || len(p.Phase.WaitsOn) != 0 {
		t.Errorf("phase = %+v", p.Phase)
	}
	if q := p.Tasks[0].Queued; q == nil || q.Reason != "room" || p.Tasks[1].Queued != nil {
		t.Errorf("tasks = %+v", p.Tasks)
	}
	if out := mustBfc(t, r.dir, "work", "--local"); !strings.Contains(out, "queued, "+waitsForRoom) {
		t.Errorf("work:\n%s", out)
	}
	if out := mustBfc(t, r.dir, "run", "status"); !strings.Contains(out, "queued, "+waitsForRoom) {
		t.Errorf("run status:\n%s", out)
	}
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, r.dir))
	runs, err := (&tuiPlans{cmd: cmd}).TaskRuns(cmd.Context(), r.short)
	if err != nil || len(runs) != 1 || runs[0].Task != "T-1" || runs[0].Queued != waitsForRoom || runs[0].Running {
		t.Errorf("runs of the TUI = %+v, %v", runs, err)
	}
	refusedWith(t, r.dir, []string{"crew", "stop", r.short + "/T-1"}, "has not begun")
	// It reads words when it starts.
	if out := r.steer("T-1", "Use tabs."); out.State != steerWaiting || !strings.Contains(out.Message, waitsForRoom) {
		t.Errorf("words = %+v", out)
	}

	works.Store(true)
	r.wait()
	if got := taskStates(t, r.dir, r.id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Errorf("states = %v", got)
	}
	if s := r.starts("T-1"); len(s) != 1 || !strings.Contains(s[0].prompt, "Use tabs.") {
		t.Errorf("T-1 did not start with the words: %+v", s)
	}
	if l := d.readRoom(); len(l.Working) != 1 || len(l.Line) != 0 {
		t.Errorf("after the run: %+v", l)
	}
}

// A Crewmate that goes on after words waits for room as a new one does. It can
// be stopped and given back there, and takes words.
func TestWordsWaitForRoom(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	interruptedCrewmate(t, r)
	d := runDirIn(t, r.dir)
	setRoom(t, func() (room.Reading, error) { return roomFor(0) })
	release := holdRoom(t, d)
	r.start()
	queued := func() crewmateJSON {
		t.Helper()
		var c crewmateJSON
		r.eventually("the wait of T-1", func() bool { c = r.crewmate("T-1"); return c.State == crewQueued })
		return c
	}
	if c := queued(); c.Wait == nil || c.Start == nil {
		t.Errorf("queued = %+v", c)
	}
	if out := r.steer("T-1", "Mind the tests."); out.State != steerWaiting || !strings.Contains(out.Message, waitsForRoom) {
		t.Errorf("words to a queued one: %+v", out)
	}
	mustBfc(t, r.dir, "crew", "stop", r.short+"/T-1")
	if c := r.crewmate("T-1"); c.State != crewStopped || c.Wait != nil {
		t.Errorf("stopped = %+v", c)
	}
	r.eventually("the end of the run", func() bool {
		select {
		case <-r.ended:
			return true
		default:
			release() // nothing starts, although there is room now
			return false
		}
	})
	if n := len(r.starts("T-1")); n != 1 {
		t.Errorf("%d sessions of T-1, want only the first", n)
	}
}

// interruptedCrewmate leaves T-1 claimed with its session, as a runner that
// died.
func interruptedCrewmate(t *testing.T, r *crewRun) {
	t.Helper()
	interruptedRun(t, r.dir, r.short)
}

// x in the TUI gives the Task of a queued Crewmate back at once.
func TestAQueuedTaskIsGivenBack(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	interruptedCrewmate(t, r)
	setRoom(t, func() (room.Reading, error) { return roomFor(0) })
	holdRoom(t, runDirIn(t, r.dir))
	r.start()
	r.eventually("the wait of T-1", func() bool { return r.crewmate("T-1").State == crewQueued })
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, r.dir))
	if err := stopOneTask(cmd, r.short, "T-1"); err != nil {
		t.Fatal(err)
	}
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskPaused {
		t.Errorf("T-1 is %s", got)
	}
	r.wait()
}

// AC-6, AC-7: a question waits in its own process, shows as Queued, and a stop
// takes it out of the line.
func TestAQuestionWaitsForRoom(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, reportsAnswer)
	d := r.runDir()
	release := holdRoom(t, d)
	var has atomic.Int32
	setRoom(t, func() (room.Reading, error) { return roomFor(int(has.Load())) })
	begin := func() (string, <-chan error) {
		t.Helper()
		id, err := d.newQuestion(crewQuestion{Goal: "Why?", Words: "Why?"}, "haiku")
		if err != nil {
			t.Fatal(err)
		}
		cmd := &cobra.Command{}
		cmd.SetContext(inPlace(t, r.dir))
		done := make(chan error, 1)
		go func() { done <- workQuestion(context.Background(), cmd, id) }()
		r.becomes(id, crewQueued)
		return id, done
	}
	one, first := begin()
	two, second := begin()

	st := statusOf(t, r.dir)
	if len(st.Questions) != 0 || len(st.Queued.Questions) != 2 || st.Queued.Questions[0].Wait == nil || st.Queued.Questions[0].Wait.Reason != "room" {
		t.Errorf("status = %+v", st)
	}
	if out := mustBfc(t, r.dir, "crew", "status"); !strings.Contains(out, waitsForRoom) {
		t.Errorf("crew status:\n%s", out)
	}
	refusedWith(t, r.dir, []string{"crew", "close", one}, waitsForRoom, "bfc crew stop "+one)
	if out := r.steer(two, "And how often?"); out.State != steerWaiting || !strings.Contains(out.Message, waitsForRoom) {
		t.Errorf("words = %+v", out)
	}
	mustBfc(t, r.dir, "crew", "stop", one)
	if err := <-first; err != nil {
		t.Error(err)
	}
	if q := r.show(one); q.State != crewStopped || q.Wait != nil || q.Worktree != nil {
		t.Errorf("stopped = %+v", q)
	}
	if _, err := os.Stat(r.argLog); err == nil {
		t.Error("a session started without room")
	}
	has.Store(2)
	if err := <-second; err != nil {
		t.Error(err)
	}
	r.becomes(two, crewAnswered)
	if got := invocations(t, r.argLog); len(got) != 1 || !strings.Contains(got[0].prompt, "And how often?") {
		t.Errorf("sessions = %+v", got)
	}
	release()
	if l := d.readRoom(); len(l.Line) != 0 {
		t.Errorf("the line = %v", l.Line)
	}
	if _, err := os.Stat(filepath.Join(string(d), "room.lock")); err == nil {
		t.Error("the lock was left")
	}
}

// Plan bfc-8dfc AC-9: the limit that is reached while a question waits for room
// keeps it from starting, also when there is room then.
func TestTheLimitHoldsAQuestionInTheLine(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, reportsAnswer)
	d := r.runDir()
	holdRoom(t, d)
	var has atomic.Int32
	setRoom(t, func() (room.Reading, error) { return roomFor(int(has.Load())) })
	id, err := d.newQuestion(crewQuestion{Goal: "Why?", Words: "Why?"}, "haiku")
	if err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, r.dir))
	done := make(chan error, 1)
	go func() { done <- workQuestion(context.Background(), cmd, id) }()
	if q := r.becomes(id, crewQueued); q.Wait == nil || q.Wait.Reason != "room" {
		t.Fatalf("before the limit = %+v", q)
	}
	if err := d.changeLimit(func(m *limitMark) bool {
		m.refuse("bfc-aaaa/T-1", time.Now().Add(time.Hour), time.Now())
		return true
	}); err != nil {
		t.Fatal(err)
	}
	has.Store(2)
	if err := <-done; err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(r.argLog); err == nil {
		t.Error("a session started at the limit")
	}
	if q := r.show(id); q.State != crewQueued || q.Wait == nil || q.Wait.Reason != "limit" {
		t.Errorf("at the limit = %+v", q)
	}
	if l := d.readRoom(); len(l.Line) != 0 {
		t.Errorf("it is still in the line: %v", l.Line)
	}
}

// The First mate hears why each one waits.
func TestTheFirstMateHearsWhyTasksWait(t *testing.T) {
	t.Parallel()
	p := statusPlan{State: runRunning, Tasks: []statusTask{{Task: "T-1", Running: true}, {Task: "T-2", Queued: &crewWait{Reason: "limit"}}, {Task: "T-3", Queued: &crewWait{Reason: "room"}}}}
	got := crewmatesAt(p)
	if !strings.Contains(got, "T-2 waits at the limit of the Claude subscription") || !strings.Contains(got, "T-3 "+waitsForRoom) {
		t.Errorf("got %q", got)
	}
}
