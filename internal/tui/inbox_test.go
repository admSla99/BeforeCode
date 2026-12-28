package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/teatest/v2"
	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// checkOf42 is the plan check of pull request #42 that waitingOnAda's
// Findings come from.
var checkOf42 = ulid.MustParseStrict("01M8CY3VP1Q467N8T15FP2FXRW")

// waitingOnAda is what waits on Ada in the team of team(): two Findings of
// one check on her plan, a review and a Question.
func waitingOnAda() core.Waiting {
	mine := core.PlanRef{ShortID: "bfc-5v7x", Title: "Payments via Stripe"}
	return core.Waiting{
		Findings: []core.WaitingFinding{
			{PlanRef: mine, Finding: core.Finding{PR: 42, Check: checkOf42, Criterion: "AC-2"}},
			{PlanRef: mine, Finding: core.Finding{PR: 42, Check: checkOf42, OutOfScope: "Changes the retry policy of the email worker."}},
		},
		Reviews: []core.PlanRef{{ShortID: "bfc-k2m9", Title: "Rate-limit the public API"}},
		Questions: []core.WaitingQuestion{{PlanRef: mine, Message: core.Message{
			ID: ulid.MustParseStrict("01JD3K8Q2W5V7X9Y0Z1A2B3C4E"), Author: core.Person{Email: "ben@example.com"},
			To: []string{"ada@example.com"}, Body: "Which cards fail?\nAll of them?",
		}}},
	}
}

// runInbox starts the Inbox screen alone at w x h, waits for want, sends
// the keys and returns the final screen without styling.
func runInbox(t *testing.T, plans Plans, w, h int, want string, keys ...string) string {
	t.Helper()
	tm := newTestModel(t, NewInbox(plans, testTheme), w, h)
	waitFor(t, tm, want)
	send(tm, keys...)
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
	return ansi.Strip(tm.FinalModel(t, teatest.WithFinalTimeout(waitLimit)).View().Content)
}

// Issue #106 AC-3, AC-4: three sections with a rule and a count; a Finding
// shows the pull request, the AC or out-of-scope text and the Short ID.
func TestInboxListsWhatWaits(t *testing.T) {
	f := &fakePlans{waiting: waitingOnAda()}
	golden(t, runInbox(t, f, 80, 24, "4 things need you.", "down", "down"))
}

// Issue #106 AC-3: one line when nothing waits.
func TestInboxNothingWaits(t *testing.T) {
	golden(t, runInbox(t, &fakePlans{waiting: core.Waiting{}}, 80, 24, "You're clear."))
}

func TestInboxNotSetUp(t *testing.T) {
	out := runInbox(t, &fakePlans{err: &NotSetUpError{}}, 80, 24, "not set up")
	if !strings.Contains(out, "bfc init") {
		t.Errorf("no advice:\n%s", out)
	}
}

// Issue #106 AC-3, AC-5: many items scroll and every line fits 80x24.
func TestInboxFits80x24(t *testing.T) {
	w := waitingOnAda()
	for range 30 {
		w.Reviews = append(w.Reviews, core.PlanRef{ShortID: "bfc-zzzz", Title: strings.Repeat("A very long title ", 8)})
	}
	keys := make([]string, 0, 40)
	for range 40 {
		keys = append(keys, "j")
	}
	out := runInbox(t, &fakePlans{waiting: w}, 80, 24, "34 things need you.", keys...)
	lines := strings.Split(out, "\n")
	if len(lines) != 24 {
		t.Errorf("%d lines, want 24", len(lines))
	}
	for _, l := range lines {
		if ansi.StringWidth(l) > 80 {
			t.Errorf("line wider than 80: %q", l)
		}
	}
	if !strings.Contains(lines[len(lines)-1], "tab plans") || !strings.Contains(out, "▶ Question  bfc-5v7x  from ben@example.com: Which cards fail?") {
		t.Errorf("the selection or the help line is not shown:\n%s", out)
	}
}

// Issue #106 AC-3: the app starts on the Inbox; enter opens the plan of the
// selected item, esc returns to the Inbox, tab switches to the plan list
// and back.
func TestAppStartsOnTheInbox(t *testing.T) {
	f := newFakeTeam()
	f.plans.waiting = waitingOnAda()
	app := NewApp(f, f, AppOptions{Interval: time.Hour, Local: true})
	app.now = func() time.Time { return t0 }
	tm := newTestModel(t, app, 80, 24)
	waitFor(t, tm, "4 things need you.")
	send(tm, "enter")
	waitFor(t, tm, "Affected areas")
	send(tm, "esc")
	waitFor(t, tm, "4 things need you.")
	send(tm, "tab")
	waitFor(t, tm, "IN-REVIEW")
	send(tm, "tab")
	waitFor(t, tm, "4 things need you.")
	out := screen(t, tm)
	if !strings.Contains(out, "BeforeCode · inbox") {
		t.Errorf("not back on the Inbox:\n%s", out)
	}
}

// Issue #106 AC-4: after a sync that brings an Acknowledgement or a clean
// check, the Finding is gone.
func TestInboxDropsAFindingAfterASync(t *testing.T) {
	f := newFakeTeam()
	f.plans.waiting = waitingOnAda()
	synced := make(chan struct{})
	f.syncFn = func() SyncResult {
		<-synced
		f.mu.Lock()
		f.plans.waiting.Findings = nil
		f.plans.waiting.Reviews = append(f.plans.waiting.Reviews, core.PlanRef{ShortID: "bfc-t5y2", Title: "Retry pushes with backoff"})
		f.mu.Unlock()
		return SyncResult{Outcome: SyncOK, Changed: true}
	}
	app := NewApp(f, f, AppOptions{Interval: time.Hour})
	app.now = func() time.Time { return t0 }
	tm := newTestModel(t, app, 80, 24)
	waitFor(t, tm, "4 things need you.")
	close(synced)
	// Only the Inbox reloaded after the sync shows the second review.
	waitFor(t, tm, "3 things need you.")
	out := screen(t, tm)
	if strings.Contains(out, "Finding ") || strings.Contains(out, "PR #42") {
		t.Errorf("the Finding is still shown after the sync:\n%s", out)
	}
}

var (
	adaP   = core.Person{Name: "Ada Lovelace", Email: "ada@example.com"}
	peterP = core.Person{Name: "Peter", Email: "peter@example.com"}
	benP   = core.Person{Name: "Ben", Email: "ben@example.com"}
)

func taskView(id, text string, st core.TaskState, holder core.Person, agent string) core.TaskView {
	return core.TaskView{Task: core.Task{ID: id, Text: text}, State: st, Holder: holder, Agent: agent}
}

// workOfAda is Ada's work: her plan in progress with her Claim and an
// agent's Claim, an open Task of another plan and a Paused Task.
func workOfAda() core.Work {
	stripe := core.PlanRef{ShortID: "bfc-5v7x", Title: "Payments via Stripe"}
	export := core.PlanRef{ShortID: "bfc-2c8d", Title: "Exports"}
	mail := core.PlanRef{ShortID: "bfc-3h6w", Title: "Email worker"}
	t4 := taskView("T-4", "Migrate saved cards", core.TaskOpen, core.Person{}, "")
	t5 := taskView("T-5", "Update the runbook", core.TaskOpen, core.Person{}, "")
	return core.Work{
		Yours: []core.YourPlan{{
			PlanRef: stripe, Labels: []string{"payments"}, State: core.StateInProgress,
			Done: []core.TaskView{taskView("T-1", "Add the Stripe client", core.TaskCompleted, adaP, "")},
			Now: []core.TaskView{
				taskView("T-2", "Wire the feature flag", core.TaskClaimed, adaP, ""),
				taskView("T-3", "Remove the old provider", core.TaskClaimed, peterP, "claude-code"),
			},
			Next: []core.TaskView{t4, t5},
		}},
		Ready: []core.WorkTask{
			{PlanRef: stripe, Task: t4}, {PlanRef: stripe, Task: t5},
			{PlanRef: export, Task: taskView("T-1", "Rate-limit the export endpoint", core.TaskOpen, core.Person{}, "")},
		},
		Paused: []core.PausedTask{{
			WorkTask: core.WorkTask{PlanRef: mail, Task: taskView("T-2", "Split the email worker", core.TaskPaused, benP, "")},
			Note:     "Queue done; the retry policy is next.",
		}},
	}
}

// bfc-zccm AC-1 to AC-4, AC-7: the summary box, the four sections and the
// stages tree of a plan in progress with Ada's Claim and an agent's Claim.
func TestInboxShowsTheWork(t *testing.T) {
	f := &fakePlans{me: adaP, waiting: waitingOnAda(), work: workOfAda()}
	golden(t, runInbox(t, f, 80, 24, "Your work  1", "down", "down", "down", "down", "down", "down"))
}

// bfc-zccm AC-1, AC-6: with nothing at all the box says so and each
// section says it is empty; x hides the Working alone hint and its key.
func TestInboxEverythingEmpty(t *testing.T) {
	f := &fakePlans{me: adaP, work: core.Work{Yours: []core.YourPlan{}, Ready: []core.WorkTask{}, Paused: []core.PausedTask{}, Alone: true}}
	tm := newTestModel(t, NewInbox(f, testTheme), 80, 24)
	waitFor(t, tm, "Working alone")
	waitFor(t, tm, "x hide")
	send(tm, "x")
	golden(t, screen(t, tm))
}

// bfc-zccm AC-5: c on a line of Ready for an agent claims its Task as me;
// the Inbox reloads and the Task is under Now.
func TestInboxClaimsATask(t *testing.T) {
	f := &fakePlans{me: adaP, work: workOfAda()}
	f.claimFn = func(shortID, task string) error {
		// A new Work, as in TestAppSyncsAfterAClaimFromTheInbox.
		w := workOfAda()
		w.Ready = w.Ready[:2]
		w.Yours = append(w.Yours, core.YourPlan{
			PlanRef: core.PlanRef{ShortID: shortID, Title: "Exports"}, State: core.StateInProgress,
			Now: []core.TaskView{taskView(task, "Rate-limit the export endpoint", core.TaskClaimed, adaP, "")},
		})
		f.work = w
		return nil
	}
	tm := newTestModel(t, NewInbox(f, testTheme), 80, 24)
	waitFor(t, tm, "Ready for an agent")
	// Ready for you is empty: the items are the plan line, its two Now
	// Tasks, then the three lines of Ready for an agent.
	send(tm, "j", "j", "j", "j", "j")
	waitFor(t, tm, "▶ bfc-2c8d  T-1")
	send(tm, "c")
	waitFor(t, tm, "Exports  bfc-2c8d")
	if len(f.claims) != 1 || f.claims[0] != "bfc-2c8d T-1" {
		t.Errorf("claims = %v", f.claims)
	}
	golden(t, screen(t, tm))
}

// bfc-zccm AC-5: a Claim that loses shows the error of bfc claim; c on a
// line that is no Task does nothing.
func TestInboxShowsTheErrorOfALostClaim(t *testing.T) {
	f := &fakePlans{me: adaP, work: workOfAda()}
	f.claimFn = func(string, string) error {
		return errors.New("T-2 of bfc-3h6w went to ben@example.com, whose Claim came first; bfc ready lists the open Tasks")
	}
	tm := newTestModel(t, NewInbox(f, testTheme), 80, 24)
	waitFor(t, tm, "Paused")
	send(tm, "c") // the plan line: not a Task
	send(tm, "j", "j", "j", "j", "j", "j", "c")
	waitFor(t, tm, "whose Claim came first")
	if len(f.claims) != 1 || f.claims[0] != "bfc-3h6w T-2" {
		t.Errorf("claims = %v", f.claims)
	}
	if out := screen(t, tm); !strings.Contains(out, "▶ bfc-3h6w  T-2") {
		t.Errorf("the Paused Task is not selected:\n%s", out)
	}
}

// bfc-zccm AC-5: a Claim from the Inbox is a local change: the app syncs
// after it, and the Inbox shows the Task under Now.
func TestAppSyncsAfterAClaimFromTheInbox(t *testing.T) {
	f := newFakeTeam()
	f.plans.me, f.plans.work = adaP, workOfAda()
	// A Claim gives a new Work: the screen still holds the slices of the
	// one it loaded before.
	f.plans.claimFn = func(shortID, task string) error {
		w := workOfAda()
		w.Paused = []core.PausedTask{}
		w.Yours[0].Now = append(w.Yours[0].Now, taskView(task, "Split the email worker", core.TaskClaimed, adaP, ""))
		f.plans.work = w
		return nil
	}
	app := NewApp(f, f, AppOptions{Interval: time.Hour})
	app.now = func() time.Time { return t0 }
	tm := newTestModel(t, app, 80, 24)
	waitFor(t, tm, "Paused  1")
	waitSync(t, f, 0) // the first sync
	before := f.syncCount()
	send(tm, "j", "j", "j", "j", "j", "j")
	waitFor(t, tm, "▶ bfc-3h6w  T-2")
	send(tm, "c")
	waitFor(t, tm, "nothing paused")
	waitSync(t, f, before)
	if out := screen(t, tm); !strings.Contains(out, "Split the email worker  claimed  T-2   you") {
		t.Errorf("the claimed Task is not under Now:\n%s", out)
	}
}

// Plan bfc-1jnh AC-1, AC-6: K acknowledge is in the help line on a Finding
// line only; on a Finding whose check has two Findings the prompt says it
// covers both.
func TestInboxOffersAcknowledgeOnAFinding(t *testing.T) {
	f := &fakePlans{me: adaP, waiting: waitingOnAda()}
	tm := newTestModel(t, NewInbox(f, testTheme), 80, 24)
	waitFor(t, tm, "4 things need you.")
	waitFor(t, tm, "K acknowledge")
	send(tm, "j", "j") // the review
	waitFor(t, tm, "▶ Review")
	send(tm, "K")
	send(tm, "k") // back on a Finding
	waitFor(t, tm, "K acknowledge")
	send(tm, "K")
	waitFor(t, tm, "(covers 2 Findings)")
	if len(f.acks) != 0 {
		t.Errorf("acks = %v", f.acks)
	}
	golden(t, screen(t, tm))
}

// Plan bfc-1jnh AC-1, AC-6: the help line of a review line has no K, and
// the prompt of a check with one Finding names no count.
func TestInboxAcknowledgeOnlyOnFindings(t *testing.T) {
	w := waitingOnAda()
	w.Findings = w.Findings[:1]
	f := &fakePlans{me: adaP, waiting: w}
	tm := newTestModel(t, NewInbox(f, testTheme), 80, 24)
	waitFor(t, tm, "3 things need you.")
	send(tm, "j")
	waitFor(t, tm, "▶ Review")
	send(tm, "K")
	out := screen(t, tm)
	if strings.Contains(out, "acknowledge") || strings.Contains(out, "Reason:") {
		t.Errorf("K is offered on a review line:\n%s", out)
	}

	tm = newTestModel(t, NewInbox(f, testTheme), 80, 24)
	waitFor(t, tm, "K acknowledge")
	send(tm, "K")
	waitFor(t, tm, "Acknowledge the check of PR #42 on bfc-5v7x? Reason:")
	if out := screen(t, tm); strings.Contains(out, "covers") {
		t.Errorf("a check with one Finding names a count:\n%s", out)
	}
}

// Plan bfc-1jnh AC-2, AC-3: K, a reason and enter acknowledge the check of
// the selected Finding; the Inbox reloads without its Findings and the
// summary drops by two.
func TestInboxAcknowledgesTheCheckOfAFinding(t *testing.T) {
	f := &fakePlans{me: adaP, waiting: waitingOnAda()}
	tm := newTestModel(t, NewInbox(f, testTheme), 80, 24)
	waitFor(t, tm, "K acknowledge")
	send(tm, "j", "K") // the second Finding: the same check
	waitFor(t, tm, "Reason:")
	typeText(tm, "Agreed with Jana.")
	waitFor(t, tm, "Agreed with Jana.▌")
	send(tm, "enter")
	waitFor(t, tm, "2 things need you.")
	out := screen(t, tm)
	if len(f.acks) != 1 || f.acks[0] != checkOf42.String()+" Agreed with Jana." {
		t.Errorf("acks = %v", f.acks)
	}
	if strings.Contains(out, "Finding ") || strings.Contains(out, "PR #42") {
		t.Errorf("a Finding of the check is still listed:\n%s", out)
	}
}

// Plan bfc-1jnh AC-5: esc, and enter with an empty reason, write nothing
// and leave the Findings.
func TestInboxCancelsAnAcknowledgement(t *testing.T) {
	f := &fakePlans{me: adaP, waiting: waitingOnAda()}
	tm := newTestModel(t, NewInbox(f, testTheme), 80, 24)
	waitFor(t, tm, "K acknowledge")
	send(tm, "K")
	waitFor(t, tm, "Reason:")
	typeText(tm, "Not sure")
	waitFor(t, tm, "Not sure▌")
	send(tm, "esc")
	waitFor(t, tm, "K acknowledge")
	send(tm, "K")
	waitFor(t, tm, "Reason:")
	typeText(tm, "  ")
	send(tm, "enter")
	waitFor(t, tm, "K acknowledge")
	out := screen(t, tm)
	if len(f.acks) != 0 {
		t.Errorf("acks = %v", f.acks)
	}
	if !strings.Contains(out, "4 things need you.") || strings.Contains(out, "Reason:") {
		t.Errorf("the Findings are gone or the prompt is still open:\n%s", out)
	}
}

// Plan bfc-1jnh: an Acknowledgement that fails shows its error, and the
// Findings stay.
func TestInboxShowsTheErrorOfAnAcknowledgement(t *testing.T) {
	f := &fakePlans{me: adaP, waiting: waitingOnAda(), ackErr: errors.New("this action is for a person, not an agent; ask the person to run it")}
	tm := newTestModel(t, NewInbox(f, testTheme), 80, 24)
	waitFor(t, tm, "K acknowledge")
	send(tm, "K")
	waitFor(t, tm, "Reason:")
	typeText(tm, "Fine")
	waitFor(t, tm, "Fine▌")
	send(tm, "enter")
	waitFor(t, tm, "for a person, not an agent")
	if out := screen(t, tm); !strings.Contains(out, "4 things need you.") {
		t.Errorf("the Findings are gone:\n%s", out)
	}
}

// Plan bfc-1jnh AC-3: an Acknowledgement from the Inbox is a local change:
// the app syncs after it.
func TestAppSyncsAfterAnAcknowledgement(t *testing.T) {
	f := newFakeTeam()
	f.plans.me, f.plans.waiting = adaP, waitingOnAda()
	app := NewApp(f, f, AppOptions{Interval: time.Hour})
	app.now = func() time.Time { return t0 }
	tm := newTestModel(t, app, 80, 24)
	waitFor(t, tm, "4 things need you.")
	waitSync(t, f, 0) // the first sync
	before := f.syncCount()
	send(tm, "K")
	waitFor(t, tm, "Reason:")
	typeText(tm, "Agreed")
	waitFor(t, tm, "Agreed▌")
	send(tm, "enter")
	waitFor(t, tm, "2 things need you.")
	waitSync(t, f, before)
	screen(t, tm)
}

// Issue #224 AC-2: a Question an agent asked when it released a Task shows
// in Ready for you with the Task it blocks; one that blocks nothing shows as
// before.
func TestInboxQuestionNamesTheTaskItBlocks(t *testing.T) {
	w := waitingOnAda()
	w.Questions[0].Blocks = []string{"T-2", "T-10"}
	w.Questions = append(w.Questions, core.WaitingQuestion{PlanRef: w.Questions[0].PlanRef, Message: core.Message{
		ID: ulid.MustParseStrict("01JD3K8Q2W5V7X9Y0Z1A2B3C4F"), Author: core.Person{Email: "ben@example.com"},
		To: []string{"ada@example.com"}, Body: "Is the plan clear?",
	}})

	out := runInbox(t, &fakePlans{waiting: w}, 100, 24, "5 things need you.")

	if !strings.Contains(out, "Question  bfc-5v7x  from ben@example.com (blocks T-2, T-10): Which cards fail?") {
		t.Errorf("the Question does not name the Tasks it blocks:\n%s", out)
	}
	if !strings.Contains(out, "Question  bfc-5v7x  from ben@example.com: Is the plan clear?") {
		t.Errorf("a Question that blocks nothing changed:\n%s", out)
	}
}

// Plan bfc-8dfc AC-10: the work that waits at the limit of the subscription is
// one item of Ready for you, however many Crewmates wait.
func TestInboxShowsTheLimitOnce(t *testing.T) {
	w := core.Waiting{Limit: &core.WaitingLimit{Waiting: []string{"bfc-5v7x/T-1", "bfc-5v7x/T-2"}, Command: "bfc crew resume"}}
	out := runInbox(t, &fakePlans{me: adaP, waiting: w}, 160, 24, "1 thing needs you.")
	for _, want := range []string{"1 limit", "Limit     The limit of the Claude subscription keeps bfc-5v7x/T-1, bfc-5v7x/T-2 waiting; bfc crew resume starts it."} {
		if !strings.Contains(out, want) {
			t.Errorf("the Inbox lacks %q:\n%s", want, out)
		}
	}
}

// Issue #235 AC-1, AC-2, AC-3: Ready for you lists a Blocked Task, from a
// failure its agent could not repair or from a Question, with the first line
// of its Handoff, and the Question with the Task it blocks; the two Tasks
// that run show only under Your work, in Now.
func TestInboxBlockedTasksComeInRunningTasksStayOut(t *testing.T) {
	stripe := core.PlanRef{ShortID: "bfc-5v7x", Title: "Payments via Stripe"}
	q := ulid.MustParseStrict("01JD3K8Q2W5V7X9Y0Z1A2B3C4E")
	w := core.Waiting{
		Blocked: []core.WaitingBlocked{
			{PlanRef: stripe, Task: "T-4", Text: "Migrate saved cards", Note: "The session ended with an error: exit status 1.", Questions: []string{}},
			{PlanRef: stripe, Task: "T-5", Text: "Update the runbook", Note: "Stopped: which cards fail?", Questions: []string{q.String()}},
		},
		Questions: []core.WaitingQuestion{{PlanRef: stripe, Blocks: []string{"T-5"}, Message: core.Message{
			ID: q, Author: core.Person{Email: "ben@example.com"}, To: []string{"ada@example.com"}, Body: "Which cards fail?",
		}}},
	}
	f := &fakePlans{me: adaP, waiting: w, work: workOfAda()}

	out := runInbox(t, f, 80, 24, "3 things need you.")

	ready, rest, _ := strings.Cut(out, "Your work")
	for _, running := range []string{"Wire the feature flag", "Remove the old provider"} {
		if strings.Contains(ready, running) || !strings.Contains(rest, running) {
			t.Errorf("%q must show under Your work only:\n%s", running, out)
		}
	}
	for _, want := range []string{
		"Blocked   bfc-5v7x  T-4  The session ended with an error: exit status 1.",
		"Blocked   bfc-5v7x  T-5  Stopped: which cards fail?",
		"Question  bfc-5v7x  from ben@example.com (blocks T-5): Which cards fail?",
	} {
		if !strings.Contains(ready, want) {
			t.Errorf("Ready for you lacks %q:\n%s", want, out)
		}
	}
	golden(t, out)
}

// Issue #265 AC-2: a draft of Ada's that waits only for her to submit it is
// a Submit line in Ready for you and counted in the summary, the same item
// as in bfc inbox and Prime.
func TestInboxListsADraftToSubmit(t *testing.T) {
	w := waitingOnAda()
	w.Submits = []core.WaitingSubmit{{PlanRef: core.PlanRef{ShortID: "bfc-ab12", Title: "Rate limits per user"}}}

	out := runInbox(t, &fakePlans{waiting: w}, 100, 24, "5 things need you.")

	if !strings.Contains(out, "Submit    bfc-ab12  Rate limits per user") {
		t.Errorf("no Submit line:\n%s", out)
	}
	if !strings.Contains(out, "2 Findings, 1 review, 1 submit, 1 Question") {
		t.Errorf("the summary does not count the submit:\n%s", out)
	}
}
