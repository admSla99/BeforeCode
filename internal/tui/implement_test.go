package tui

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// fakeImplementer is the test adapter of Implementer. A run waits for its
// end on release, or for its cancel, which closes stopped; after a cancel
// the run ends only once exited is closed, like a process that takes time
// to die.
type fakeImplementer struct {
	mu         sync.Mutex
	prepareErr error
	// noSettings makes Prepare report a missing .claude/settings.json.
	noSettings bool
	// branch and kind are the plan branch Prepare names; heldBy is the
	// checkout that has it checked out.
	branch, kind, heldBy string
	runs                 []ImplementRun
	release              chan ImplementEvent
	stopped              chan struct{}
	exited               chan struct{}
}

func newFakeImplementer() *fakeImplementer {
	exited := make(chan struct{})
	close(exited)
	return &fakeImplementer{release: make(chan ImplementEvent, 1), stopped: make(chan struct{}), exited: exited}
}

const fakeCommandLine = "claude -p --output-format stream-json --verbose --permission-mode acceptEdits --allowedTools 'Bash(bfc:*)' 'Bash(git add:*)' -- <implementation prompt of the Task>"

func (f *fakeImplementer) Prompt(shortID string) string { return "Implement the plan " + shortID + "." }

func (f *fakeImplementer) Prepare(_ context.Context, shortID string) (ImplementRun, error) {
	if f.prepareErr != nil {
		return ImplementRun{}, f.prepareErr
	}
	branch, kind := f.branch, f.kind
	if branch == "" {
		branch, kind = "bfc-5v7x-payments", "local"
	}
	return ImplementRun{
		ShortID: shortID, CommandLine: fakeCommandLine, Log: "/repo/.git/beforecode/implement/run.log",
		Settings: "/repo/.claude/settings.json", SettingsFound: !f.noSettings,
		Branch: branch, BranchKind: kind, HeldBy: f.heldBy,
		Worktrees: "/repo/.git/beforecode/worktrees/" + shortID, Tools: []string{"Bash(bfc:*)", "Bash(git add:*)"},
	}, nil
}

func (f *fakeImplementer) Run(ctx context.Context, r ImplementRun) (<-chan ImplementEvent, error) {
	f.mu.Lock()
	f.runs = append(f.runs, r)
	f.mu.Unlock()
	ch := make(chan ImplementEvent)
	go func() {
		defer close(ch)
		select {
		case ev := <-f.release:
			ch <- ev
		case <-ctx.Done():
			close(f.stopped)
			<-f.exited
		}
	}()
	return ch, nil
}

func (f *fakeImplementer) started() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.runs)
}

// implementTeam is the in-progress team whose bfc-5v7x may be implemented.
func implementTeam() *fakeTeam {
	f := inProgressTeam()
	d := f.details["bfc-5v7x"]
	d.CanImplement = true
	f.details["bfc-5v7x"] = d
	return f
}

// openTasks opens the tasks tab of bfc-5v7x with the Implementer im.
func openTasks(t *testing.T, f *fakeTeam, im Implementer) *teatest.TestModel {
	t.Helper()
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true, Implement: im})
	send(tm, "tab", "tab")
	waitFor(t, tm, "T-3")
	return tm
}

// AC-1: the tasks tab of a plan that may be implemented offers p and i.
func TestImplementOfferedOnTheTasksTab(t *testing.T) {
	tm := openTasks(t, implementTeam(), newFakeImplementer())
	waitFor(t, tm, "i implement")
	golden(t, screen(t, tm))
}

// AC-2, bfc-cvxz AC-9: neither key is offered nor works when the plan may
// not be implemented, and the tasks tab shows why when only the plan's
// branch is in the way: several branches carry its Short ID.
func TestImplementNotOffered(t *testing.T) {
	f := inProgressTeam()
	d := f.details["bfc-5v7x"]
	d.ImplementHint = "several branches carry bfc-5v7x; switch to one with git switch:\n  feat/bfc-5v7x\n  fix/bfc-5v7x"
	f.details["bfc-5v7x"] = d
	im := newFakeImplementer()
	tm := openTasks(t, f, im)
	waitFor(t, tm, "fix/bfc-5v7x")
	send(tm, "i", "p")
	out := screen(t, tm)
	if strings.Contains(out, "copy prompt") || strings.Contains(out, "i implement") {
		t.Errorf("the keys are offered:\n%s", out)
	}
	if strings.Contains(out, "Start Claude Code") || strings.Contains(out, "prompt copied") {
		t.Errorf("a key worked:\n%s", out)
	}
	if !strings.Contains(out, "several branches carry bfc-5v7x") {
		t.Errorf("the tab does not say why:\n%s", out)
	}
	golden(t, out)
}

// anotherPlanTeam is implementTeam with bfc-5v7x not the Current plan:
// the agent switches to its new branch first.
func anotherPlanTeam() *fakeTeam {
	f := implementTeam()
	d := f.details["bfc-5v7x"]
	d.ImplementBranch, d.ImplementBranchKind = "bfc-5v7x-payments", "new"
	f.details["bfc-5v7x"] = d
	return f
}

// bfc-cvxz AC-1: on a plan that is not the Current plan the tasks tab
// offers p and i and does not send the person to bfc start.
func TestImplementOfferedOnAnotherPlan(t *testing.T) {
	tm := openTasks(t, anotherPlanTeam(), newFakeImplementer())
	waitFor(t, tm, "i implement")
	out := screen(t, tm)
	if !strings.Contains(out, "copy prompt") || strings.Contains(out, "bfc start") {
		t.Errorf("the tasks tab of another plan:\n%s", out)
	}
}

// bfc-cvxz AC-2: p on another plan copies at once and names the branch the
// agent switches to.
func TestImplementCopiesThePromptOfAnotherPlan(t *testing.T) {
	f, im := anotherPlanTeam(), newFakeImplementer()
	tm := openTasks(t, f, im)
	waitFor(t, tm, "i implement")
	send(tm, "p")
	waitFor(t, tm, "the agent switches to bfc-5v7x-payments (new)")
	out := screen(t, tm)
	if !strings.Contains(out, "implementation prompt copied; the agent switches to bfc-5v7x-payments (new)") {
		t.Errorf("the notice of p:\n%s", out)
	}
}

// bfc-cvxz AC-3: the confirmation of i on another plan names the branch
// and its kind besides what it shows today, and fits 80x24.
func TestImplementConfirmationOnAnotherPlan(t *testing.T) {
	im := newFakeImplementer()
	im.branch, im.kind = "feat/bfc-5v7x", "from origin"
	tm := openTasks(t, anotherPlanTeam(), im)
	send(tm, "i")
	waitFor(t, tm, "enter: start")
	out := screen(t, tm)
	// AC-3 of #217: the confirmation names the worktrees and the branch the
	// commits are merged into, not a branch the run switches to.
	for _, want := range []string{"--permission-mode acceptEdits", "log: /repo/.git/beforecode/implement/run.log", "/repo/.claude/settings.json"} {
		if !strings.Contains(out, want) {
			t.Errorf("the confirmation lacks %q:\n%s", want, out)
		}
	}
	golden(t, out)
}

// AC-2: without an Implementer (inside an agent the adapter refuses
// anyway), the tasks tab offers nothing.
func TestImplementNotOfferedWithoutAnImplementer(t *testing.T) {
	tm := startAppWith(t, implementTeam(), AppOptions{Interval: time.Hour, Local: true})
	send(tm, "tab", "tab")
	waitFor(t, tm, "T-3")
	if out := screen(t, tm); strings.Contains(out, "copy prompt") || strings.Contains(out, "i implement") {
		t.Errorf("the keys are offered:\n%s", out)
	}
}

// AC-3: p puts the prompt on the clipboard (OSC 52) and says so.
func TestImplementCopiesThePrompt(t *testing.T) {
	f, im := implementTeam(), newFakeImplementer()
	m := NewPlanDetail(f, "bfc-5v7x", testTheme)
	m.implement = im
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	next, _ = next.Update(detailLoadedMsg{detail: f.details["bfc-5v7x"]})
	m = next.(PlanDetailScreen)
	m.doc = DocTasks
	next, cmd := m.Update(press("p"))
	if cmd == nil {
		t.Fatal("p returned no command")
	}
	if got, want := cmd(), tea.SetClipboard(im.Prompt("bfc-5v7x"))(); !reflect.DeepEqual(got, want) {
		t.Errorf("p produced %#v, want %#v", got, want)
	}
	if v := next.(PlanDetailScreen).View().Content; !strings.Contains(v, "implementation prompt copied") || strings.Contains(v, "switches to") {
		t.Errorf("no word of the copy, or a branch on the Current plan (bfc-cvxz AC-2):\n%s", v)
	}
}

// AC-6: i shows the confirmation with the command line and the log; esc
// starts nothing.
func TestImplementConfirmation(t *testing.T) {
	im := newFakeImplementer()
	tm := openTasks(t, implementTeam(), im)
	send(tm, "i")
	waitFor(t, tm, "enter: start")
	send(tm, "esc")
	waitFor(t, tm, "i implement")
	send(tm, "i")
	waitFor(t, tm, "enter: start")
	out := screen(t, tm)
	if n := im.started(); n != 0 {
		t.Errorf("%d runs started before enter", n)
	}
	if !strings.Contains(out, "When every Task is done, it opens a pull request.") { // bfc-k4m7 AC-1
		t.Errorf("the confirmation does not say that the run opens a pull request:\n%s", out)
	}
	// bfc-rw5r AC-1, AC-3: the settings warning shows before enter, in 80x24.
	if !strings.Contains(out, "Besides the tools above, it may run only the commands allowed in") ||
		!strings.Contains(out, "/repo/.claude/settings.json") {
		t.Errorf("the confirmation does not name the settings:\n%s", out)
	}
	if strings.Contains(out, "(not found)") {
		t.Errorf("an existing settings file is shown as not found:\n%s", out)
	}
	// #217 AC-3: the worktree and the branch, never "Switches to".
	for _, want := range []string{"worktree of its own", "/repo/.git/beforecode/worktrees/bfc-5v7x/T-<n> on the branch bfc-5v7x-payments--T-<n>", "merged into bfc-5v7x-payments (local)", "your checkout, index and branch stay as they are", "it may use only: Bash(bfc:*) Bash(git add:*)"} {
		if !strings.Contains(strings.Join(strings.Fields(out), " "), want) {
			t.Errorf("the confirmation lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Switches to") || strings.Contains(out, "checked out") {
		t.Errorf("the confirmation switches a branch or names a holder that is none:\n%s", out)
	}
	golden(t, out)
}

// bfc-rw5r AC-2, AC-3: a missing .claude/settings.json is named with
// "(not found)", and the whole confirmation still fits 80x24.
func TestImplementConfirmationWithoutSettings(t *testing.T) {
	im := newFakeImplementer()
	im.noSettings = true
	tm := openTasks(t, implementTeam(), im)
	send(tm, "i")
	waitFor(t, tm, "enter: start")
	out := screen(t, tm)
	if !strings.Contains(out, "/repo/.claude/settings.json (not found)") {
		t.Errorf("the confirmation does not say the settings are missing:\n%s", out)
	}
	golden(t, out)
}

// AC-6: a plan Prepare refuses shows why.
func TestImplementPrepareRefused(t *testing.T) {
	im := newFakeImplementer()
	im.prepareErr = errors.New("bfc-5v7x has no open or Paused Task")
	tm := openTasks(t, implementTeam(), im)
	send(tm, "i")
	waitFor(t, tm, "implement: bfc-5v7x has no open or Paused Task")
}

// AC-7: enter starts the run; while it goes the tab says so and i is not
// offered; at the end the result shows and the detail reloads.
func TestImplementRunsInTheBackground(t *testing.T) {
	f, im := implementTeam(), newFakeImplementer()
	tm := openTasks(t, f, im)
	send(tm, "i")
	waitFor(t, tm, "enter: start")
	send(tm, "enter")
	waitFor(t, tm, "Implementing: running since")
	if n := im.started(); n != 1 {
		t.Fatalf("%d runs started", n)
	}
	waitFor(t, tm, "p copy prompt")
	send(tm, "i") // offered no more
	send(tm, "tab")
	waitFor(t, tm, "discussion")
	send(tm, "tab", "tab", "tab", "tab") // checks, plan.md, intent.md, tasks
	waitFor(t, tm, "T-3")
	_, before := f.counts()

	f.mu.Lock()
	d := f.details["bfc-5v7x"]
	// A new slice: the screen still holds the old one.
	d.Tasks = append([]TaskRow(nil), d.Tasks...)
	d.Tasks[2].State = core.TaskCompleted
	f.details["bfc-5v7x"] = d
	f.mu.Unlock()
	// AC-7: the last line of the result, the agent's final word.
	im.release <- ImplementEvent{Result: "T-1 to T-3 are completed.\nEvery Task is done."}
	waitFor(t, tm, "Implementing ended: Every Task is done.")
	// The status bar counts the Task the run completed. The row itself is
	// redrawn cell by cell, which the virtual terminal can piece together
	// wrongly when "paused" becomes the longer "completed".
	waitFor(t, tm, "2/3 tasks")
	if _, after := f.counts(); after <= before {
		t.Errorf("the detail did not reload: %d loads before, %d after", before, after)
	}
	out := screen(t, tm)
	if strings.Contains(out, "Start Claude Code") {
		t.Errorf("a second confirmation opened while the run went:\n%s", out)
	}
	if n := im.started(); n != 1 {
		t.Errorf("%d runs started", n)
	}
}

// AC-7: a failed run shows its error.
func TestImplementRunFailure(t *testing.T) {
	im := newFakeImplementer()
	tm := openTasks(t, implementTeam(), im)
	send(tm, "i")
	waitFor(t, tm, "enter: start")
	send(tm, "enter")
	waitFor(t, tm, "Implementing: running since")
	im.release <- ImplementEvent{Err: errors.New("claude exited with 1: no credits left\nmore")}
	waitFor(t, tm, "Implementing failed: claude exited with 1: no credits left")
}

// AC-9: q during a run asks; esc keeps the run going, enter stops it and
// quits once the run has ended, so the claude process never outlives bfc.
func TestImplementQuitDuringARunAsks(t *testing.T) {
	im := newFakeImplementer()
	im.exited = make(chan struct{}) // the process takes time to die
	tm := openTasks(t, implementTeam(), im)
	send(tm, "i")
	waitFor(t, tm, "enter: start")
	send(tm, "enter")
	waitFor(t, tm, "Implementing: running since")
	send(tm, "q")
	waitFor(t, tm, "quit and stop it?")
	send(tm, "esc")
	waitFor(t, tm, "p copy prompt")
	select {
	case <-im.stopped:
		t.Fatal("esc stopped the run")
	default:
	}
	send(tm, "q")
	waitFor(t, tm, "quit and stop it?")
	send(tm, "enter")
	select {
	case <-im.stopped:
	case <-time.After(waitLimit):
		t.Fatal("quitting did not stop the run")
	}
	// bfc is still up while the run ends: the screen says so.
	waitFor(t, tm, "Stopping the run of bfc-5v7x")
	close(im.exited)
	tm.WaitFinished(t, teatest.WithFinalTimeout(waitLimit))
}

// q without a run quits at once.
func TestImplementQuitWithoutARun(t *testing.T) {
	tm := openTasks(t, implementTeam(), newFakeImplementer())
	send(tm, "q")
	tm.WaitFinished(t, teatest.WithFinalTimeout(waitLimit))
}

// ADR 0036, #217 AC-3: when a checkout holds the plan branch, the
// confirmation names that checkout and says the merge waits.
func TestImplementConfirmationNamesTheCheckoutThatHoldsTheBranch(t *testing.T) {
	im := newFakeImplementer()
	im.heldBy = "/home/ana/BeforeCode"
	tm := openTasks(t, implementTeam(), im)
	send(tm, "i")
	waitFor(t, tm, "enter: start")
	out := strings.Join(strings.Fields(screen(t, tm)), " ")
	if want := "/home/ana/BeforeCode has bfc-5v7x-payments checked out, so a merge waits"; !strings.Contains(out, want) {
		t.Errorf("the confirmation lacks %q:\n%s", want, out)
	}
}
