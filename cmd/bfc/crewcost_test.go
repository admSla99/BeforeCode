package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #326, plan bfc-1716 T-1: a cost limit for each crewmate. Each turn of
// the fake Claude Code costs what hello.jsonl reports, $0.0949.

const turnCost = 0.0949068

// setLimit gives each crewmate of the clone at most the dollars, "" for no limit.
func setLimit(t *testing.T, dir, dollars string) {
	t.Helper()
	if dollars == "" {
		mustBfc(t, dir, "config", "unset", "crewmate.max_cost")
		return
	}
	mustBfc(t, dir, "config", "set", "crewmate.max_cost", dollars)
}

// budgetGiven is what --max-budget-usd gave the session, "" without it.
func budgetGiven(i invocation) string {
	if at := slices.Index(i.opts, "--max-budget-usd"); at >= 0 {
		return i.opts[at+1]
	}
	return ""
}

// withRunner runs f while a runner that only takes hand-overs is alive, then
// starts the real one of this process, as steerInProcess does.
func (r *crewRun) withRunner(f func()) {
	r.t.Helper()
	d := runDirIn(r.t, r.dir)
	l, _, err := d.acquire(4242, staleAfter)
	if err != nil || l == nil {
		r.t.Fatalf("acquire: %v", err)
	}
	l.keepAlive(r.t.Context(), heartbeat, func() {})
	f()
	l.release()
	d.unqueue(r.short)
	r.start()
}

// refusedWith runs bfc and wants an error with each of the texts.
func refusedWith(t *testing.T, dir string, args []string, want ...string) {
	t.Helper()
	out, err := bfcIn(t, dir, args...)
	for _, w := range want {
		if err == nil || !strings.Contains(err.Error(), w) {
			t.Errorf("bfc %q: %v, want an error with %q\n%s", args, err, w, out)
		}
	}
}

// AC-11, AC-12: a crewmate that used up its limit stops with everything it
// has, the other Task goes on, and only the developer's allow starts it again,
// in the same session with only what was allowed.
func TestACrewmateStopsAtItsCostLimit(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	withFirstmate(t, r.dir)
	r.independentTasks()
	cheap := filepath.ToSlash(filepath.Join(t.TempDir(), "cheap.jsonl"))
	writeFile(t, cheap, `{"type":"result","is_error":false,"result":"hi","session_id":"s2","modelUsage":{"m":{"costUSD":0.01}}}`+"\n")
	r.firstTurns(`echo half > half.txt`)
	setEnv(t, "FAKECLAUDE_EXEC", mustTestEnv(t, "FAKECLAUDE_EXEC")+`; case "$PWD" in */T-2) echo fixture=`+cheap+`;; esac`)
	setLimit(t, r.dir, "0.05")
	crew := r.short + "/T-1"
	r.start()
	r.wait()

	first := r.starts("T-1")[0]
	if budgetGiven(first) != "0.05" {
		t.Errorf("the first session got the budget %q", budgetGiven(first))
	}
	stays := func(when string) {
		t.Helper()
		if got := taskStates(t, r.dir, r.id); got["T-1"] != core.TaskClaimed || got["T-2"] != core.TaskCompleted {
			t.Errorf("%s: states = %v", when, got)
		}
		if n := len(r.starts("T-1")); n != 1 {
			t.Errorf("%s: T-1 had %d sessions, want 1", when, n)
		}
		if got := strings.TrimSpace(readFile(t, filepath.Join(first.dir, "half.txt"))); got != "half" {
			t.Errorf("%s: the uncommitted change is %q", when, got)
		}
		if in := inboxOf(t, r.dir); len(in.Blocked)+len(in.Questions)+len(in.Work.Paused) != 0 {
			t.Errorf("%s: the Inbox has %+v", when, in)
		}
	}
	stays("after the runner ended")
	c := r.crewmate("T-1")
	if c.State != crewStopped || c.StoppedBy == nil || *c.StoppedBy != "limit" || c.Report == nil || c.Report.Kind != "limit" || c.LastReport == nil || *c.LastReport != "It reached its cost limit: $0.09 of $0.05." {
		t.Errorf("crewmate = %+v, report %+v", c, c.Report)
	}
	if c.Cost.Spent != microDollars(turnCost) || c.Cost.Limit == nil || *c.Cost.Limit != 0.05 || c.Cost.Allow == nil || *c.Cost.Allow != 0.05 {
		t.Errorf("cost = %+v", c.Cost)
	}
	if c := r.crewmate("T-2"); c.Cost.Spent != 0.01 {
		t.Errorf("the cost of T-2 = %+v", c.Cost)
	}
	command := "bfc crew allow " + crew
	if text := mustBfc(t, r.dir, "crew", "status"); !strings.Contains(text, "by its cost limit; "+command+" allows more, cost $0.09 of $0.05") {
		t.Errorf("status:\n%s", text)
	}
	if p := planWork(t, r.dir, r.short); p.Phase == nil || p.Phase.Name != core.PhaseStopped || p.Phase.Command != command || len(p.Phase.WaitsOn) != 1 || !strings.Contains(p.Phase.Message, "T-1 reached its cost limit ($0.09 of $0.05)") {
		t.Errorf("phase = %+v", p.Phase)
	}
	if text := mustBfc(t, r.dir, "work"); !strings.Contains(text, "at its cost limit ($0.09 of $0.05); "+command+" allows more") {
		t.Errorf("work:\n%s", text)
	}
	runs, err := (&tuiPlans{cmd: implementIn(t, r.dir).cmd}).TaskRuns(t.Context(), r.short)
	if err != nil || len(runs) != 2 || !runs[0].Stopped || runs[0].AtLimit != "$0.09 of $0.05" || runs[1].AtLimit != "" {
		t.Errorf("runs of the tasks tab = %+v, %v", runs, err)
	}

	if out := mustBfc(t, r.dir, "run", r.short); !strings.Contains(out, crew+" reached its cost limit ($0.09 of $0.05) and stays stopped: "+command) {
		t.Errorf("bfc run does not say so:\n%s", out)
	}
	stays("after bfc run")
	refusedWith(t, r.dir, []string{"crew", "steer", crew, "-m", "Go on."}, "cost limit ($0.09 of $0.05)", command)
	refusedWith(t, r.dir, []string{"crew", "stop", crew}, "stopped already", command)
	for _, session := range []string{firstmateMark, r.short + "/T-2"} {
		asCrewmate(t, r.short, "T-2")
		setEnv(t, runEnv, session)
		if session == firstmateMark {
			setEnv(t, "BFC_SESSION", firstmateMark)
			mustBfc(t, r.dir, "firstmate", "log") // the record of its turn is there or not: steer reads it
			refusedWith(t, r.dir, []string{"crew", "steer", crew, "-m", "Go on."}, "allow")
		}
		refusedWith(t, r.dir, []string{"crew", "allow", crew}, "for people")
	}
	asPerson(t)
	for _, amount := range []string{"0", "-1", "1.234", "much"} {
		refusedWith(t, r.dir, []string{"crew", "allow", "--", crew, amount}, "two decimals")
	}
	refusedWith(t, r.dir, []string{"crew", "allow", r.short + "/T-2"}, "completed")
	stays("after what was refused")

	setEnv(t, "FAKECLAUDE_EXEC", `rm -f half.txt; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	r.withRunner(func() {
		var out steerJSON
		if err := json.Unmarshal([]byte(mustBfc(t, r.dir, "crew", "allow", crew, "0.2", "--json")), &out); err != nil {
			t.Fatal(err)
		}
		if out.State != steerStarting || !strings.HasPrefix(out.Message, crew+" may cost $0.20 more. It goes on:") {
			t.Errorf("allow = %+v", out)
		}
	})
	r.wait()
	starts := r.starts("T-1")
	if len(starts) != 2 || !resumes(starts[1]) || starts[1].dir != first.dir || budgetGiven(starts[1]) != "0.2" {
		t.Fatalf("starts = %+v, want the session resumed in %s with $0.20", starts, first.dir)
	}
	// Claude Code shows the session its budget: one that saves it would stop
	// itself as stuck, which waits for the First mate, not for the developer.
	for _, s := range starts {
		if strings.Count(s.prompt, budgetPrompt) != 1 {
			t.Errorf("the prompt does not say once that the limit is no reason to stop:\n%s", s.prompt)
		}
	}
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted || claimsOf(t, r.dir, r.id)["T-1"] != 1 {
		t.Errorf("T-1 is %s with %d Claims", got, claimsOf(t, r.dir, r.id)["T-1"])
	}
	for _, e := range crewLogOf(t, r.dir, crew).Entries {
		if e.Kind == agent.Kind("bfc") && strings.Contains(e.Text, "reached its cost limit") {
			return
		}
	}
	t.Error("the log does not say that it reached its limit")
}

// AC-10: the limit counts all sessions and Claims of a crewmate; without the
// setting none gets one.
func TestTheLimitCountsEverySessionOfACrewmate(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	r.firstTurns(`$BFC crew report stuck -m 'Which client?'`) // Blocked: there is no First mate
	r.start()
	r.wait()
	if first := r.starts("T-1")[0]; budgetGiven(first) != "" || strings.Contains(first.prompt, budgetPrompt) {
		t.Errorf("without a limit the session got the budget %q and the prompt\n%s", budgetGiven(first), first.prompt)
	}
	if c := r.crewmate("T-1"); c.Cost.Spent != microDollars(turnCost) || c.Cost.Limit != nil || c.Cost.Allow != nil {
		t.Errorf("cost without a limit = %+v", c.Cost)
	}
	refusedWith(t, r.dir, []string{"crew", "allow", r.short + "/T-1"}, "no cost limit")

	setLimit(t, r.dir, "0.25")
	refusedWith(t, r.dir, []string{"crew", "allow", r.short + "/T-1"}, "not at its cost limit", "$0.09 of $0.25")
	steerInProcess(t, r, "T-1", "The old one.")
	r.wait()
	starts := r.starts("T-1")
	if len(starts) != 2 || budgetGiven(starts[1]) != "0.155093" || claimsOf(t, r.dir, r.id)["T-1"] != 2 {
		t.Errorf("starts = %+v, %d Claims; want the second Claim with what is left of $0.25", starts, claimsOf(t, r.dir, r.id)["T-1"])
	}
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted {
		t.Errorf("T-1 is %s", got)
	}
	if c := r.crewmate("T-1"); c.Cost.Spent != microDollars(2*turnCost) {
		t.Errorf("cost = %+v, want two turns", c.Cost)
	}
}

// AC-10, AC-11: with nothing left no process starts, also for a turn that bfc
// itself wants. AC-12: a higher limit lets words start it again, with those
// that it did not read before.
func TestAHigherLimitLetsWordsStartACrewmateAgain(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	r.firstTurns(`true`) // no report: it would be sent back
	setLimit(t, r.dir, "0.05")
	d := runDirIn(t, r.dir)
	r.start()
	r.wait()
	if n := len(r.starts("T-1")); n != 1 {
		t.Fatalf("T-1 had %d sessions, want 1", n)
	}
	if err := d.addWords(r.short, "T-1", crewWords{ID: "01MAPP579FT28BN2MPQHZ8N49R", From: fromDeveloper, Text: "Use tabs."}); err != nil {
		t.Fatal(err)
	}
	setLimit(t, r.dir, "0.5")
	steerInProcess(t, r, "T-1", "Go on.")
	r.wait()
	starts := r.starts("T-1")
	if len(starts) != 2 || !resumes(starts[1]) || budgetGiven(starts[1]) != "0.405093" {
		t.Fatalf("starts = %+v, want the session resumed with the rest of $0.50", starts)
	}
	if got := r.said("T-1"); !slices.Equal(got, []string{"developer: Use tabs.", "developer: Go on."}) {
		t.Errorf("said = %q", got)
	}
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted {
		t.Errorf("T-1 is %s", got)
	}
}

// AC-12: what the last request cost over the limit does not eat up what is
// allowed, and a new Claim of a crewmate at its limit starts no session.
func TestWithNothingLeftNoSessionStarts(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	setLimit(t, r.dir, "0.05")
	d := runDirIn(t, r.dir)
	if err := d.addCost(r.short, "T-1", 1); err != nil {
		t.Fatal(err)
	}
	r.start()
	r.wait()
	if c := r.crewmate("T-1"); !c.atLimit() || isFile(r.argsLog) {
		t.Fatalf("crewmate = %+v; a session started: %v", c, isFile(r.argsLog))
	}
	r.withRunner(func() { mustBfc(t, r.dir, "crew", "allow", r.short+"/T-1") })
	r.wait()
	if starts := r.starts("T-1"); len(starts) != 1 || budgetGiven(starts[0]) != "0.05" {
		t.Errorf("starts = %+v, want one session with the limit once more", starts)
	}
}

// AC-13: with a personal file that cannot be read no crewmate starts, and the
// status of the runner names the file and the mistake.
func TestABrokenPersonalFileStartsNoCrewmate(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	writeFile(t, personalFile(r.dir), "roles:\n  crewmate:\n    max_cost: lots\n")
	r.start()
	select {
	case <-r.ended:
	case <-t.Context().Done():
	}
	if r.err == nil || isFile(r.argsLog) {
		t.Errorf("the runner ended with %v; a session started: %v", r.err, isFile(r.argsLog))
	}
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskOpen && got != "" {
		t.Errorf("T-1 is %s, want no Claim", got)
	}
	for _, want := range []string{".git/beforecode/config.yaml", "max_cost", `"lots"`} {
		if out := mustBfc(t, r.dir, "run", "status", "--json"); !strings.Contains(strings.ReplaceAll(out, `\"`, `"`), want) {
			t.Errorf("bfc run status lacks %q:\n%s", want, out)
		}
	}
}

// AC-11: the report of the limit starts no turn of the First mate, and the
// next one is told of it.
func TestTheLimitWakesNobody(t *testing.T) {
	t.Parallel()
	r := newWakeRun(t, `true`)
	setLimit(t, r.dir, "0.05")
	r.ran()
	if told := r.wake(); told != "" {
		t.Errorf("the limit woke the First mate:\n%s", told)
	}
	if c := r.crewmate("T-1"); !c.atLimit() {
		t.Errorf("crewmate = %+v", c)
	}
	told := filepath.Join(t.TempDir(), "told")
	setEnv(t, "FAKECLAUDE_ARGS", told)
	mustBfc(t, r.dir, "firstmate", "-m", "How is it?")
	setEnv(t, "FAKECLAUDE_ARGS", "")
	for _, want := range []string{"Crewmate " + r.short + "/T-1 reports limit: It reached its cost limit: $0.09 of $0.05.", "waits for the developer, not for you"} {
		if text := readFile(t, told); !strings.Contains(text, want) {
			t.Errorf("the next turn is not told %q:\n%s", want, text)
		}
	}
	if c := r.crewmate("T-1"); !c.atLimit() || len(r.handoffs("T-1")) != 0 {
		t.Errorf("after the turn: %+v", c)
	}
}
