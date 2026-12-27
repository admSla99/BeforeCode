package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type runTeam struct {
	*fakeTeam
	runsMu  sync.Mutex
	log     string
	stopped []string
}

func (f *runTeam) TaskRuns(context.Context, string) ([]TaskRun, error) {
	f.runsMu.Lock()
	defer f.runsMu.Unlock()
	return []TaskRun{{Task: "T-2", Running: true, Elapsed: 65 * time.Second, Lines: strings.Split(f.log, "\n")}}, nil
}
func (f *runTeam) StopTask(_ context.Context, short, task string) error {
	f.runsMu.Lock()
	defer f.runsMu.Unlock()
	f.stopped = append(f.stopped, short+"/"+task)
	return nil
}

// Issue #225 AC-1–4: live output stays one Enter deeper, follows the tail,
// and stopping only the selected Task requires confirmation.
func TestTaskRunViews(t *testing.T) {
	f := &runTeam{fakeTeam: inProgressTeam(), log: "Reading checkout\nRunning payment tests"}
	app := NewApp(f, f, AppOptions{Interval: time.Hour, Local: true})
	app.now = func() time.Time { return t0 }
	tm := newTestModel(t, app, 80, 24)
	toPlanList(t, tm)
	send(tm, "enter")
	waitFor(t, tm, "Affected areas")
	send(tm, "tab", "tab")
	waitFor(t, tm, "running 1m05s")
	send(tm, "down", "enter")
	waitFor(t, tm, "T-2 · run log")
	waitFor(t, tm, "Running payment tests")
	f.runsMu.Lock()
	f.log += "\nPayment tests passed"
	f.runsMu.Unlock()
	waitFor(t, tm, "Payment tests passed")
	send(tm, "x")
	waitFor(t, tm, "Stop T-2's run?")
	send(tm, "esc")
	waitFor(t, tm, "x stop run")
	f.runsMu.Lock()
	n := len(f.stopped)
	f.runsMu.Unlock()
	if n != 0 {
		t.Fatal("cancel stopped a run")
	}
	send(tm, "x", "enter")
	waitFor(t, tm, "T-2: stop requested")
	f.runsMu.Lock()
	defer f.runsMu.Unlock()
	if len(f.stopped) != 1 || f.stopped[0] != "bfc-5v7x/T-2" {
		t.Fatalf("stops = %v", f.stopped)
	}
}

// Plan bfc-nkp3: x gives the Task of a stopped crewmate back, so it is a run
// here too, but it does not say that it is running.
func TestTheRunOfAStoppedCrewmate(t *testing.T) {
	for r, want := range map[*TaskRun]string{
		{Running: true, Stopped: true, Elapsed: 65 * time.Second}: "stopped",
		{Running: true, Stuck: true, Elapsed: 65 * time.Second}:   "stuck",
		{Running: true, Stopped: true, AtLimit: "$5.02 of $5.00"}: "at its cost limit",
		{Running: true, Elapsed: 65 * time.Second}:                "running 1m05s",
	} {
		if got := r.state(); got != want {
			t.Errorf("state = %q, want %q", got, want)
		}
	}
}

// Issue #225 AC-2, AC-4: long logs start at their end and every rendered
// row fits the terminal, including long Unicode output.
func TestTaskRunLogFits(t *testing.T) {
	m := NewPlanDetail(inProgressTeam(), "bfc-5v7x", Theme{})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(PlanDetailScreen)
	next, _ = m.Update(detailLoadedMsg{detail: inProgressTeam().details["bfc-5v7x"]})
	m = next.(PlanDetailScreen)
	m.doc = DocTasks
	m.taskAt = 1
	lines := []string{}
	for range 60 {
		lines = append(lines, strings.Repeat("界", 100))
	}
	lines = append(lines, "Last line of the run")
	m.runs = []TaskRun{{Task: "T-2", Running: true, Lines: lines}}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(PlanDetailScreen)
	out := ansi.Strip(m.View().Content)
	if strings.Contains(out, "enter run log") || !strings.Contains(out, "Last line of the run") {
		t.Fatal("log did not start at end")
	}
	rows := strings.Split(out, "\n")
	if len(rows) != 24 {
		t.Fatalf("height = %d", len(rows))
	}
	for _, row := range rows {
		if ansi.StringWidth(row) > 80 {
			t.Fatalf("row exceeds 80: %s", row)
		}
	}
	golden(t, out)
}

// Issue #322 (bfc-hpc6) AC-12: the tasks tab, the log and the question
// before a stop call the session of a Task its crewmate.
func TestTaskRunsAreCrewmates(t *testing.T) {
	for screen, want := range map[string]string{
		"tasks": "    crewmate: Running payment tests",
		"log":   "T-2 · run log of its crewmate · running 1m05s",
		"stop":  "Stop T-2's run? Its crewmate ends, and its Task is released with a Handoff.",
	} {
		data, err := os.ReadFile(filepath.Join("testdata", "TestTaskRunScreens_"+screen+".golden"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), want) {
			t.Errorf("the screen %s lacks %q", screen, want)
		}
	}
}

// Issue #225 AC-4: each new state has its final 80×24 golden.
func TestTaskRunScreens(t *testing.T) {
	for _, state := range []string{"tasks", "log", "updated", "stop"} {
		t.Run(state, func(t *testing.T) {
			f := &runTeam{fakeTeam: inProgressTeam(), log: "Reading checkout\nRunning payment tests"}
			app := NewApp(f, f, AppOptions{Interval: time.Hour, Local: true})
			app.now = func() time.Time { return t0 }
			tm := newTestModel(t, app, 80, 24)
			toPlanList(t, tm)
			send(tm, "enter")
			waitFor(t, tm, "Affected areas")
			send(tm, "tab", "tab")
			waitFor(t, tm, "running 1m05s")
			if state != "tasks" {
				send(tm, "down", "enter")
				waitFor(t, tm, "T-2 · run log")
			}
			if state == "updated" {
				f.runsMu.Lock()
				f.log += "\nPayment tests passed"
				f.runsMu.Unlock()
				waitFor(t, tm, "Payment tests passed")
			}
			if state == "stop" {
				send(tm, "x")
				waitFor(t, tm, "Stop T-2's run?")
			}
			golden(t, screen(t, tm))
		})
	}
}

// Issue #325 (bfc-g5ya) AC-14: the tasks tab names a stuck crewmate, what it
// waits for and the command that says something to it.
func TestTheTasksTabNamesAStuckCrewmate(t *testing.T) {
	m := NewPlanDetail(inProgressTeam(), "bfc-5v7x", Theme{})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	next, _ = next.(PlanDetailScreen).Update(detailLoadedMsg{detail: inProgressTeam().details["bfc-5v7x"]})
	m = next.(PlanDetailScreen)
	m.runs = []TaskRun{{Task: "T-2", Running: true, Stuck: true, Lines: []string{"T-2 reports stuck: Which client?"}}}
	out := ansi.Strip(m.renderTasks())
	for _, want := range []string{"T-2  stuck  ", "    crewmate: waits for the First mate; bfc crew steer bfc-5v7x/T-2 says something to it"} {
		if !strings.Contains(out, want) {
			t.Errorf("the tasks tab lacks %q:\n%s", want, out)
		}
	}
}

// Issue #326 (bfc-1716) AC-11: the tasks tab names what a crewmate at its cost
// limit cost and the command that allows more.
func TestTheTasksTabNamesACrewmateAtItsCostLimit(t *testing.T) {
	r := TaskRun{Task: "T-2", Running: true, Stopped: true, AtLimit: "$5.02 of $5.00", Lines: []string{"x"}}
	if got, want := r.lastOutput("bfc-5v7x"), "cost $5.02 of $5.00; bfc crew allow bfc-5v7x/T-2 allows more"; got != want {
		t.Errorf("last output = %q, want %q", got, want)
	}
}

// Plan bfc-8dfc AC-4: a Queued crewmate says what it waits for.
func TestAQueuedCrewmateSaysWhatItWaitsFor(t *testing.T) {
	t.Parallel()
	r := TaskRun{Task: "T-2", Queued: "waits for room on this computer"}
	if got := r.lastOutput("bfc-1234"); got != "waits for room on this computer" || r.state() != "queued" {
		t.Errorf("last output %q, state %q", got, r.state())
	}
}
