package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
)

func renderImplementString(t *testing.T, v implementView) string {
	t.Helper()
	var b bytes.Buffer
	if err := renderImplementTopic(&b, v); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

var testImplementSkill = []byte("---\nname: implement-task\ndescription: Implement one Task.\n---\n\n# Implement one Task\n\nTests first.\n")

// implementFixturePlan has two Tasks, one with a continuation line, and two
// criteria.
const implementFixturePlan = `## Context

Cards fail.

## Approach

Stripe.

## Affected areas

payments/

## Out of scope

Refunds.

## Tasks

- T-1: Add the client.
- T-2: Wire the flag,
  behind the setting.

## Acceptance criteria

- AC-1: An invalid card returns 402.
- AC-2: A successful payment sends one email,
  even when the webhook is delivered twice.
`

// implementPlan is the payments plan in state with implementFixturePlan and
// the given Task states.
func implementPlan(state core.State, tasks map[string]core.TaskStatus) implementView {
	p := paymentsPlan(state)
	p.Plan = []byte(implementFixturePlan)
	p.Status.Tasks = tasks
	return implementView{topicView: topicView{Skill: testImplementSkill, Plan: p, Current: true}, Me: adaP}
}

func handoffFor(task, note string, done bool, at int64) core.Handoff {
	return core.Handoff{
		ID: ulid.MustNew(uint64(at), bytes.NewReader(make([]byte, 16))), Task: task, Author: adaP,
		At: time.UnixMilli(at), Done: done, Note: note,
	}
}

// bfc-nxpr AC-1, AC-2: the skill without front matter, the plan with its
// state, the given Task with its text, state and holder, the criteria with
// their text, plan.md and only that Task's Handoffs, oldest first.
func TestPrimeImplementOfAGivenTask(t *testing.T) {
	t.Parallel()
	v := implementPlan(core.StateInProgress, map[string]core.TaskStatus{
		"T-1": {State: core.TaskClaimed, Claim: core.Claim{Holder: janaP}},
		"T-2": {State: core.TaskPaused, Claim: core.Claim{Holder: adaP}},
	})
	v.Task = "T-2"
	v.Handoffs = []core.Handoff{
		handoffFor("T-2", "First half.\n\n## Left\nthe setting", false, 1000),
		handoffFor("T-1", "Not this one.", false, 1500),
		handoffFor("T-2", "Second try.", false, 2000),
	}
	out := renderImplementString(t, v)
	golden(t, out)
	for _, want := range []string{
		"# Implement one Task\n\nTests first.\n",
		"## Current plan: bfc-5v7x Payments via Stripe",
		"- State: in-progress",
		"## Task T-2",
		"you named it",
		"- State: paused, last held by ada@example.com",
		"Wire the flag,\nbehind the setting.",
		"`bfc claim bfc-5v7x T-2 --json`",
		"`bfc handoff bfc-5v7x T-2",
		"--to ada@example.com",
		"- AC-1: An invalid card returns 402.",
		"- AC-2: A successful payment sends one email,\n  even when the webhook is delivered twice.",
		"### plan.md",
		"## Left\nthe setting",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(out, "name: implement-task") {
		t.Error("the skill's front matter is in the output")
	}
	if strings.Contains(out, "Not this one.") {
		t.Error("a Handoff of another Task is in the output")
	}
	if i, j := strings.Index(out, "First half."), strings.Index(out, "Second try."); i < 0 || j < i {
		t.Error("the Handoffs are not oldest first")
	}
}

// bfc-nxpr AC-3: without T-n, the Task the git author holds, else the one
// bfc claim would take, and the output says which rule chose it.
func TestPrimeImplementChoosesTheTask(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		tasks map[string]core.TaskStatus
		task  string
		why   string
	}{
		{"holds T-2", map[string]core.TaskStatus{
			"T-1": {State: core.TaskClaimed, Claim: core.Claim{Holder: janaP}},
			"T-2": {State: core.TaskClaimed, Claim: core.Claim{Holder: core.Person{Email: "ADA@example.com"}}},
		}, "T-2", "you hold it"},
		{"first open", map[string]core.TaskStatus{
			"T-1": {State: core.TaskPaused, Claim: core.Claim{Holder: janaP}},
		}, "T-2", "the next one `bfc claim` would take"},
		{"then first Paused", map[string]core.TaskStatus{
			"T-1": {State: core.TaskPaused, Claim: core.Claim{Holder: janaP}},
			"T-2": {State: core.TaskClaimed, Claim: core.Claim{Holder: janaP}},
		}, "T-1", "the next one `bfc claim` would take"},
	} {
		out := renderImplementString(t, implementPlan(core.StateInProgress, c.tasks))
		if !strings.Contains(out, "## Task "+c.task+"\n") || !strings.Contains(out, c.why) {
			t.Errorf("%s: want %s because %s:\n%s", c.name, c.task, c.why, out)
		}
	}
}

// bfc-nxpr AC-5: a note and no Task for a plan that is not approved or
// in-progress, an unknown Task, a plan without Tasks and one whose Tasks
// are all completed.
func TestPrimeImplementNotes(t *testing.T) {
	t.Parallel()
	draft := implementPlan(core.StateDraft, nil)
	unknown := implementPlan(core.StateApproved, nil)
	unknown.Task = "T-9"
	noTasks := implementPlan(core.StateApproved, nil)
	noTasks.Plan.Plan = []byte(checkFixturePlan[:strings.Index(checkFixturePlan, "## Tasks")])
	done := implementPlan(core.StateInProgress, map[string]core.TaskStatus{
		"T-1": {State: core.TaskCompleted, Claim: core.Claim{Holder: adaP}},
		"T-2": {State: core.TaskCompleted, Claim: core.Claim{Holder: adaP}},
	})
	for name, c := range map[string]struct {
		v    implementView
		want []string
	}{
		"draft":    {draft, []string{"draft", "not approved or in-progress", "Gate"}},
		"unknown":  {unknown, []string{"T-9 is not a Task of bfc-5v7x", "- T-1: Add the client.", "- T-2: Wire the flag,"}},
		"no tasks": {noTasks, []string{"bfc-5v7x has no Tasks"}},
		"done":     {done, []string{"Every Task of bfc-5v7x is completed", "After the last Task", "`bfc review bfc-5v7x --no-fix`"}},
	} {
		out := renderImplementString(t, c.v)
		for _, want := range c.want {
			if !strings.Contains(out, want) {
				t.Errorf("%s: missing %q:\n%s", name, want, out)
			}
		}
		if strings.Contains(out, "## Task ") || strings.Contains(out, "### Acceptance criteria") {
			t.Errorf("%s: shows a Task:\n%s", name, out)
		}
	}
}

// bfc-nxpr AC-6: at most 8 kB; plan.md is cut with a note, and the skill,
// the Task, the criteria and the Handoffs stay whole.
func TestPrimeImplementStaysWithin8kB(t *testing.T) {
	t.Parallel()
	v := implementPlan(core.StateInProgress, nil)
	v.Plan.Plan = []byte(implementFixturePlan + strings.Repeat("Filler line of the approach.\n", 400))
	long := strings.Repeat("A long Handoff line.\n", 40)
	v.Handoffs = []core.Handoff{handoffFor("T-1", long+"The end of the Handoff.", false, 1000)}
	out := renderImplementString(t, v)
	if len(out) > primeLimit {
		t.Errorf("output is %d bytes", len(out))
	}
	for _, want := range []string{
		"# Implement one Task\n\nTests first.\n", "## Task T-1", "- AC-2: A successful payment sends one email,\n  even when the webhook is delivered twice.",
		"The end of the Handoff.", "plan.md is cut here; run `bfc show bfc-5v7x`",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
}

// bfc-nxpr AC-1 to AC-4: against a repository with Claims and Handoffs;
// the repository's skill wins; T-n alone names a Task of the Current plan;
// more than two arguments are an error; without a Current plan it says to
// name a plan.
func TestPrimeImplementCommand(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	mustBfc(t, dir, "handoff", short, "T-1", "-m", "Half done.\n\n## Left\nThe retries.")
	mustBfc(t, dir, "claim", short, "T-1")

	out := mustBfc(t, dir, "prime", "implement")
	if !strings.Contains(out, "Name the plan") || !strings.Contains(out, "`bfc start <id>` only when the user asks") {
		t.Errorf("without a Current plan:\n%s", out)
	}

	out = mustBfc(t, dir, "prime", "implement", short)
	// The built-in skill counts against the 8 kB cap: it must leave room for
	// the Task, its criteria and plan.md whole.
	if strings.Contains(out, "is cut here") {
		t.Errorf("the built-in skill leaves no room for the plan:\n%s", out)
	}
	for _, want := range []string{"# Implement one Task", "## Task T-1", "you hold it", "Half done.\n\n## Left\nThe retries."} {
		if !strings.Contains(out, want) {
			t.Errorf("bfc prime implement %s lacks %q:\n%s", short, want, out)
		}
	}

	writeFile(t, filepath.Join(dir, ".beforecode", "skills", "implement-task", "SKILL.md"), "---\nname: implement-task\n---\n\n# Our own way\n")
	mustBfc(t, dir, "use", short)
	out = mustBfc(t, dir, "prime", "implement", "t-2")
	if !strings.HasPrefix(out, "# Our own way\n") || !strings.Contains(out, "## Task T-2") || !strings.Contains(out, "you named it") {
		t.Errorf("bfc prime implement t-2:\n%s", out)
	}

	if _, err := bfcIn(t, dir, "prime", "implement", short, "T-1", "T-2"); err == nil {
		t.Error("three arguments after implement are accepted")
	}
}

// bfc-nxpr AC-11: bfc prime and both copies of the beforecode skill point
// to bfc prime implement for implementing a plan or a Task.
func TestImplementIsInTheInstructions(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{
		"bfc prime":                   primeInstructions,
		"built-in beforecode skill":   string(claude.Skill),
		"repository beforecode skill": readFile(t, filepath.Join("..", "..", ".claude", "skills", "beforecode", "SKILL.md")),
	} {
		if !strings.Contains(text, "`bfc prime implement [id] [T-n]`") || !strings.Contains(text, "implement a plan or a Task") {
			t.Errorf("%s does not point to bfc prime implement:\n%s", name, text)
		}
	}
}

// bfc-k4m7 AC-7: after the last Task the skill opens the pull request
// without a second yes when the request already asked for it, and asks
// otherwise.
func TestPrimeImplementOpensAPullRequestAlreadyAskedFor(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	out := mustBfc(t, dir, "prime", "implement", short)
	_, after, ok := strings.Cut(out, "## After the last Task")
	if !ok {
		t.Fatalf("no After the last Task:\n%s", out)
	}
	after, _, _ = strings.Cut(after, "\n## Plan:")
	for _, want := range []string{"already asked for the pull request", "without asking again", "Otherwise", "offer one pull request", "Only when the user says yes", "`Plan: <Short ID>`", "Never merge"} {
		if !strings.Contains(after, want) {
			t.Errorf("After the last Task lacks %q:\n%s", want, after)
		}
	}
}

// Plan bfc-0q9e AC-9, AC-10, AC-11: under check.run: auto, once every Task
// is completed, the note asks for bfc check run after the pull request,
// with a long timeout and without a check of the agent's own; without auto,
// or with a Task Paused or open, it does not mention bfc check run.
func TestPrimeImplementAsksForThePlanCheckUnderAuto(t *testing.T) {
	t.Parallel()
	completed := map[string]core.TaskStatus{
		"T-1": {State: core.TaskCompleted, Claim: core.Claim{Holder: adaP}},
		"T-2": {State: core.TaskCompleted, Claim: core.Claim{Holder: adaP}},
	}
	paused := map[string]core.TaskStatus{
		"T-1": {State: core.TaskCompleted, Claim: core.Claim{Holder: adaP}},
		"T-2": {State: core.TaskPaused, Claim: core.Claim{Holder: adaP}},
	}
	open := map[string]core.TaskStatus{
		"T-1": {State: core.TaskCompleted, Claim: core.Claim{Holder: adaP}},
	}
	view := func(tasks map[string]core.TaskStatus, auto bool) implementView {
		v := implementPlan(core.StateInProgress, tasks)
		v.AutoCheck = auto
		return v
	}

	out := renderImplementString(t, view(completed, true))
	_, note, _ := strings.Cut(out, "Every Task of bfc-5v7x is completed.")
	for _, want := range []string{"check.run: auto", "Once the pull request is open", "`bfc check run bfc-5v7x --json`", "at least 10 minutes", "600000", "do not check the pull request yourself"} {
		if !strings.Contains(note, want) {
			t.Errorf("the note under auto lacks %q:\n%s", want, note)
		}
	}

	manual := renderImplementString(t, view(completed, false))
	if strings.Contains(manual, "bfc check run") {
		t.Errorf("without auto the note mentions bfc check run:\n%s", manual)
	}
	if want := "Every Task of bfc-5v7x is completed. Follow \"After the last Task\" in the skill above: run `bfc review bfc-5v7x --no-fix` with a long timeout before the pull request, then tell the user and offer it.\n"; !strings.HasSuffix(manual, want) {
		t.Errorf("without auto the note changed:\n%s", manual)
	}
	for name, tasks := range map[string]map[string]core.TaskStatus{"paused": paused, "open": open} {
		if out := renderImplementString(t, view(tasks, true)); strings.Contains(out, "bfc check run") {
			t.Errorf("%s: under auto with a Task not completed, prime implement mentions bfc check run:\n%s", name, out)
		}
	}
}

// Plan bfc-0q9e AC-9, AC-10: bfc prime implement reads check.run from the
// repository's config.
func TestPrimeImplementReadsCheckRunFromTheConfig(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, check string
		asks        bool
	}{
		{"auto", "  run: auto\n", true},
		{"manual", "  run: manual\n", false},
		{"no check section", "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir, short, _ := claimedPlan(t)
			if c.check != "" {
				configCheck(t, dir, c.check)
			}
			mustStdin(t, dir, "Done.\n", "handoff", short, "T-1", "--done", "--no-checks", "no check ran")
			mustBfc(t, dir, "claim", short, "T-2")
			mustStdin(t, dir, "Done.\n", "handoff", short, "T-2", "--done", "--no-checks", "no check ran")

			out := mustBfc(t, dir, "prime", "implement", short)
			_, note, _ := strings.Cut(out, "Every Task of "+short+" is completed.")
			if got := strings.Contains(note, "`bfc check run "+short+" --json`"); got != c.asks {
				t.Errorf("asks for bfc check run: %v, want %v:\n%s", got, c.asks, note)
			}
		})
	}
}
