package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #325, plan bfc-g5ya T-3: reports of the crewmates wake the First mate,
// which helps a stuck one once.

// wakeRun is a crewRun whose First mate had its first turn. told is the file
// with the arguments of its last session, turns that of all of them.
type wakeRun struct {
	*crewRun
	told, turns string
}

func newWakeRun(t *testing.T, scripts ...string) wakeRun {
	t.Helper()
	r := wakeRun{crewRun: newCrewRun(t), told: filepath.Join(t.TempDir(), "told")}
	r.firstTurns(scripts...)
	mustBfc(t, r.dir, "firstmate", "-m", "Watch")
	return r
}

// ran works the plan until its runner ends.
func (r wakeRun) ran() {
	r.t.Helper()
	r.start()
	r.wait()
}

// firstmateDoes makes the next turns of the First mate run the script. The
// sessions of the Tasks go on as before.
func (r wakeRun) firstmateDoes(script string) {
	r.t.Helper()
	setEnv(r.t, "BFC", filepath.ToSlash(bfcBinary(r.t)))
	setEnv(r.t, "FAKECLAUDE_EXEC", `if [ "$BFC_RUN" = firstmate ]; then `+script+`
exit 0; fi; `+mustTestEnv(r.t, "FAKECLAUDE_EXEC"))
}

// wake runs bfc firstmate wake and returns what it was told, "" when it did
// not wake.
func (r wakeRun) wake() string {
	r.t.Helper()
	_ = os.Remove(r.told)
	setEnv(r.t, "FAKECLAUDE_ARGS", r.told)
	defer setEnv(r.t, "FAKECLAUDE_ARGS", "")
	out := strings.TrimSpace(mustBfc(r.t, r.dir, "firstmate", "wake", "--json"))
	if out == asleep {
		if isFile(r.told) {
			r.t.Error("a wake that did not wake started a session")
		}
		return ""
	}
	return readFile(r.t, r.told)
}

func (r wakeRun) handoffs(task string) []core.Handoff {
	r.t.Helper()
	var out []core.Handoff
	for _, e := range events(r.t, r.dir, r.id) {
		if e.Task != task || e.Handoff == "" {
			continue
		}
		for _, h := range showOf(r.t, r.dir, r.short).Handoffs {
			if h.ID == e.Handoff {
				out = append(out, core.Handoff{Task: h.Task, Note: h.Note, Done: h.Done, Agent: h.Agent})
			}
		}
	}
	return out
}

func showOf(t *testing.T, dir, short string) (out struct {
	Handoffs []handoffJSON `json:"handoffs"`
}) {
	t.Helper()
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// AC-4, AC-7: a stuck report starts one turn that is told of it; when that
// ends without words, the Task is Blocked with the report, and nothing wakes
// again. An error of the turn changes nothing.
func TestAStuckReportWakesOnceAndThenBlocks(t *testing.T) {
	t.Parallel()
	r := newWakeRun(t, `$BFC crew report stuck -m 'The payment test fails.

Tried twice.'`)
	r.ran()

	setEnv(t, "FAKECLAUDE_FIXTURE", "")
	setEnv(t, "FAKECLAUDE_EXIT", "1")
	if out, err := bfcIn(t, r.dir, "firstmate", "wake", "--json"); err == nil {
		t.Errorf("the turn did not fail:\n%s", out)
	}
	if c := r.crewmate("T-1"); c.State != crewStuck {
		t.Fatalf("after a turn that failed the crewmate is %+v", c)
	}
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	setEnv(t, "FAKECLAUDE_EXIT", "0")

	told := r.wake()
	for _, want := range []string{"Crewmate " + r.short + "/T-1 reports stuck: The payment test fails.", "Tried twice.", "It waits for you"} {
		if !strings.Contains(told, want) {
			t.Errorf("the turn is not told %q:\n%s", want, told)
		}
	}
	hs := r.handoffs("T-1")
	if len(hs) != 1 || hs[0].Note != "The payment test fails.\n\nTried twice." || hs[0].Agent != "claude-code" || hs[0].Done {
		t.Errorf("Handoffs = %+v", hs)
	}
	if in := inboxOf(t, r.dir); len(in.Blocked) != 1 || len(in.Questions) != 0 {
		t.Errorf("Inbox = %+v", in)
	}
	if again := r.wake(); again != "" {
		t.Errorf("woke again:\n%s", again)
	}
	// AC-12: the stronger model is a person's press on the Blocked Task.
	setEnv(t, agentEnv, "1")
	setEnv(t, runEnv, firstmateMark)
	setEnv(t, claude.StartedEnv, firstmateMark)
	if out, err := bfcIn(t, r.dir, "run", "retry", r.short, "T-1"); err == nil || !strings.Contains(err.Error(), "not an agent") {
		t.Errorf("the First mate retried it: %v\n%s", err, out)
	}
	asPerson(t)
}

// AC-4, AC-7: the session goes on for a moment after its report. A wake or a
// message in that time is not told of it and does not use it up: once the
// crewmate waits, one turn is told so.
func TestAReportOfASessionThatStillRunsIsToldLater(t *testing.T) {
	t.Parallel()
	r := newWakeRun(t, "true")
	gate := filepath.ToSlash(filepath.Join(r.gates, "closing"))
	r.firstTurns(`$BFC crew report stuck -m 'Which client?'; until [ -f '` + gate + `' ]; do sleep 0.05; done`)
	r.start()
	r.eventually("the report", func() bool {
		_, ok := runDirIn(t, r.dir).newestReport(r.short, "T-1")
		return ok
	})
	if c := r.crewmate("T-1"); c.State != crewWorking || c.Report == nil {
		t.Fatalf("crewmate = %+v, want it still at work after its report", c)
	}
	if told := r.wake(); told != "" {
		t.Errorf("woke before the crewmate waits:\n%s", told)
	}
	mustBfc(t, r.dir, "firstmate", "-m", "How is it going?")
	writeFile(t, gate, "")
	r.wait()

	if told := r.wake(); !strings.Contains(told, "reports stuck: Which client?") || !strings.Contains(told, "It waits for you") {
		t.Errorf("told:\n%s", told)
	}
	if hs := r.handoffs("T-1"); len(hs) != 1 {
		t.Errorf("Handoffs = %+v, want its Task Blocked after that turn", hs)
	}
}

// AC-4: a report of a crewmate that went on by the words of the developer is
// told, but starts no turn: there is nothing to do.
func TestAStuckReportThatIsOverWakesNobody(t *testing.T) {
	t.Parallel()
	dir, short, id, _ := workingCrewmate(t)
	d := runDirIn(t, dir)
	if err := os.Remove(d.lock()); err != nil {
		t.Fatal(err)
	}
	turns := firstTurnWithClaude(t, dir)
	if _, err := d.addReport(short, "T-1", crewReport{Kind: reportStuck, Text: "Which client?", Claim: claimEvents(t, dir, id)[0].ID.String()}); err != nil {
		t.Fatal(err)
	}
	mustBfc(t, dir, "handoff", short, "T-1", "--done", "--no-checks", "none", "-m", "Done.")
	sleeps(t, dir, turns, "its work is completed")
}

// AC-7: a decision that the First mate leaves is one Question to the plan
// author, and its answer starts the runner as before.
func TestADecisionBecomesOneQuestion(t *testing.T) {
	t.Parallel()
	r := newWakeRun(t, `$BFC crew report decision -m 'Which format?' --option JSON --option CSV --recommend CSV`)
	r.ran()
	if told := r.wake(); !strings.Contains(told, "reports decision: Which format?") || !strings.Contains(told, "Options: JSON; CSV. It recommends: CSV.") {
		t.Errorf("told:\n%s", told)
	}
	if again := r.wake(); again != "" {
		t.Errorf("woke again:\n%s", again)
	}
	qs := openQuestionsOf(t, r.dir, r.id)
	if len(qs) != 1 || qs[0].Body != "Which format?" || !slices.Equal(qs[0].To, []string{"ada@example.com"}) || !slices.Equal(qs[0].Options, []string{"JSON", "CSV"}) || qs[0].Recommended != "CSV" {
		t.Fatalf("Questions = %+v", qs)
	}
	if in := inboxOf(t, r.dir); len(in.Blocked) != 1 || !slices.Equal(in.Blocked[0].Questions, []string{qs[0].ID.String()}) {
		t.Errorf("Inbox = %+v", in.Blocked)
	}
	end := holdRunner(t, r.dir)
	if out := mustBfc(t, r.dir, "reply", qs[0].ID.String(), "-m", "CSV."); !strings.Contains(out, "handed "+r.short) {
		t.Errorf("reply: %s", out)
	}
	end()
	runDirIn(t, r.dir).unqueue(r.short)
	r.ran()
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted {
		t.Errorf("T-1 is %s", got)
	}
}

// AC-7: when the First mate did not help while the runner still works another
// Task, the same run takes the answered one up.
func TestAnAnswerInTheRunThatLeftItStuck(t *testing.T) {
	t.Parallel()
	r := wakeRun{crewRun: newCrewRun(t, "T-2"), told: filepath.Join(t.TempDir(), "told")}
	r.independentTasks()
	r.firstTurns(`$BFC crew report decision -m 'Which format?'`)
	r.firstmateDoes(`true`)
	mustBfc(t, r.dir, "firstmate", "-m", "Watch")
	r.start()
	r.began("T-2")
	r.isStuck("T-1")
	r.wake()
	mustBfc(t, r.dir, "reply", openQuestionsOf(t, r.dir, r.id)[0].ID.String(), "-m", "CSV.")
	r.eventually("T-1 completed", func() bool { return taskStates(t, r.dir, r.id)["T-1"] == core.TaskCompleted })
	if got := taskStates(t, r.dir, r.id)["T-2"]; got != core.TaskClaimed {
		t.Errorf("T-2 is %s, want the same run still at work on it", got)
	}
	r.open("T-2")
	r.wait()
}

// helpT1 is the turn of a First mate that says something to T-1.
func (r wakeRun) helpT1() {
	r.t.Helper()
	d := runDirIn(r.t, r.dir)
	r.firstmateDoes(`CLAUDECODE=1 $BFC crew steer ` + r.short + `/T-1 -m 'The plan names the old client.' > '` + filepath.ToSlash(r.gates) + `/steered' 2>&1; true`)
	end := holdRunner(r.t, r.dir) // the runner that the words would start is one of this process
	r.wake()
	end()
	d.unqueue(r.short)
}

// AC-6, AC-8, AC-12: the First mate says something once; the session resumes
// with it. Stuck again under the same Claim, its Task is Blocked at once.
func TestTheFirstmateHelpsOnce(t *testing.T) {
	t.Parallel()
	r := newWakeRun(t, `$BFC crew report stuck -m 'Which client?'`, `$BFC crew report stuck -m 'It has no key.'`)
	r.ran()
	r.helpT1()
	if out := readFile(t, filepath.Join(r.gates, "steered")); !strings.Contains(out, "goes on with it") {
		t.Fatalf("steer said %s", out)
	}
	if hs := r.handoffs("T-1"); len(hs) != 0 {
		t.Fatalf("a crewmate that was helped is Blocked: %+v", hs)
	}
	r.ran()
	starts := r.starts("T-1")
	if len(starts) != 2 || !resumes(starts[1]) || starts[1].dir != starts[0].dir || !strings.Contains(starts[1].prompt, "The First mate says to you about T-1:\n\nThe plan names the old client.") {
		t.Fatalf("starts = %+v", starts)
	}
	if slices.Contains(starts[1].opts, "--model") != slices.Contains(starts[0].opts, "--model") {
		t.Errorf("another model: %q, then %q", starts[0].opts, starts[1].opts)
	}
	if hs := r.handoffs("T-1"); len(hs) != 1 || hs[0].Note != "It has no key." {
		t.Errorf("Handoffs = %+v, want the second report", hs)
	}
	if in := inboxOf(t, r.dir); len(in.Blocked) != 1 {
		t.Errorf("Inbox = %+v", in.Blocked)
	}
	if told := r.wake(); told != "" && !strings.Contains(told, "Its Task is Blocked and in the Inbox.") {
		t.Errorf("a second attempt is offered:\n%s", told)
	}
}

// AC-8: words of the developer give the First mate a new attempt.
func TestWordsOfTheDeveloperGiveANewAttempt(t *testing.T) {
	t.Parallel()
	r := newWakeRun(t, `$BFC crew report stuck -m One.`)
	r.ran()
	d := runDirIn(t, r.dir)
	claim := claimEvents(t, r.dir, r.id)[0].ID.String()
	r.helpT1()
	if !d.helpUsed(r.short, "T-1", claim) {
		t.Fatal("the attempt is not counted")
	}
	end := holdRunner(t, r.dir)
	defer end()
	mustBfc(t, r.dir, "crew", "steer", r.short+"/T-1", "-m", "Use mine.")
	if d.helpUsed(r.short, "T-1", claim) {
		t.Error("the words of the developer left the attempt used")
	}
}

// AC-8: in a wake the First mate says something only to a stuck crewmate with
// an unused attempt; in a turn for its developer to every one.
func TestSteeringInAWake(t *testing.T) {
	t.Parallel()
	dir, short, id, _ := workingCrewmate(t)
	d := runDirIn(t, dir)
	record := func(e wordsEntry) {
		t.Helper()
		r := wordsRecord{filepath.Join(filepath.Dir(string(d)), "words", firstmateMark+".jsonl")}
		if err := r.add(e); err != nil {
			t.Fatal(err)
		}
	}
	setEnv(t, agentEnv, "1")
	setEnv(t, runEnv, firstmateMark)
	setEnv(t, claude.StartedEnv, firstmateMark)
	steer := func() error {
		_, err := bfcIn(t, dir, "crew", "steer", short+"/T-1", "-m", "Go on.")
		return err
	}

	record(wordsEntry{Wake: true})
	if err := steer(); err == nil || !strings.Contains(err.Error(), "not stuck") {
		t.Errorf("a working one in a wake: %v", err)
	}
	writeFile(t, d.helped(short, "T-1"), claimEvents(t, dir, id)[0].ID.String())
	if err := steer(); err == nil || !strings.Contains(err.Error(), "helped "+short+"/T-1 once already") {
		t.Errorf("one that was helped: %v", err)
	}
	if len(d.unread(short, "T-1")) != 0 {
		t.Error("refused words were kept")
	}
	record(wordsEntry{Text: "Tell it to go on."})
	if err := steer(); err != nil {
		t.Errorf("for the developer: %v", err)
	}
}

// AC-4, AC-5: reports done wake nobody until the runner finished the plan;
// then one turn is told of all of them, also after a wake that did nothing.
func TestAFinishedPlanWakesOnce(t *testing.T) {
	t.Parallel()
	r := newWakeRun(t)
	gate := filepath.ToSlash(filepath.Join(r.gates, "finish"))
	setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in "You review the change"*) until [ -f '`+gate+`' ]; do sleep 0.05; done;; esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	r.start()
	r.eventually("both Tasks merged", func() bool {
		got := taskStates(t, r.dir, r.id)
		return got["T-1"] == core.TaskCompleted && got["T-2"] == core.TaskCompleted
	})
	if told := r.wake(); told != "" {
		t.Errorf("woke before the plan was finished:\n%s", told)
	}
	writeFile(t, gate, "")
	r.wait()
	told := r.wake()
	for _, want := range []string{"The runner finished " + r.short, "Crewmate " + r.short + "/T-1 reports done: Worked on T-1.", "Crewmate " + r.short + "/T-2 reports done: Worked on T-2."} {
		if strings.Count(told, want) != 1 {
			t.Errorf("the turn is not told once of %q:\n%s", want, told)
		}
	}
	if again := r.wake(); again != "" {
		t.Errorf("woke again:\n%s", again)
	}
}

// AC-4: three stuck crewmates are told in one turn, whoever authors the plan;
// a turn for the developer is told of them too.
func TestSeveralReportsAreOneTurn(t *testing.T) {
	t.Parallel()
	dir, short, id, _ := workingCrewmate(t)
	d := runDirIn(t, dir)
	if err := os.Remove(filepath.Join(string(d), "lock")); err != nil {
		t.Fatal(err)
	}
	turns := firstTurnWithClaude(t, dir)
	claim := claimEvents(t, dir, id)[0].ID.String()
	for _, text := range []string{"One.", "Two.", "Three."} {
		rep, err := d.addReport(short, "T-1", crewReport{Kind: reportStuck, Text: text, Claim: claim})
		if err != nil {
			t.Fatal(err)
		}
		if err := writeJSON(d.stuckMark(short, "T-1"), rep); err != nil {
			t.Fatal(err)
		}
	}
	args := filepath.Join(t.TempDir(), "args")
	setEnv(t, "FAKECLAUDE_ARGS", args)
	before := turnsIn(t, turns)
	mustBfc(t, dir, "firstmate", "-m", "How is it going?")
	told := readFile(t, args)
	for _, want := range []string{"reports stuck: One.", "reports stuck: Two.", "reports stuck: Three."} {
		if strings.Count(told, want) != 1 {
			t.Errorf("not told once of %q:\n%s", want, told)
		}
	}
	if strings.Count(told, "It waits for you") != 1 || turnsIn(t, turns) != before+1 {
		t.Errorf("%d turns, told:\n%s", turnsIn(t, turns)-before, told)
	}
	sleeps(t, dir, turns, "all of them are told")
}

// firstTurnWithClaude gives the clone of claimedPlan a fake Claude Code and a
// first turn of the First mate.
func firstTurnWithClaude(t *testing.T, dir string) string {
	t.Helper()
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"),
		"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '"+fakeClaude(t)+"'\n")
	return firstTurn(t, dir)
}

// A First mate that lost its snapshot is still told of a crewmate that waits:
// nothing else would go on with it.
func TestALostSnapshotLosesNoStuckCrewmate(t *testing.T) {
	t.Parallel()
	r := newWakeRun(t, `$BFC crew report stuck -m 'Which client?'`)
	r.ran()
	if err := os.Remove(filepath.Join(filepath.Dir(string(runDirIn(t, r.dir))), "firstmate", "snapshot.json")); err != nil {
		t.Fatal(err)
	}
	if told := r.wake(); !strings.Contains(told, "reports stuck: Which client?") {
		t.Errorf("told:\n%s", told)
	}
}

// AC-15: the prompt says how to help, and it fits.
func TestTheFirstmateIsToldToHelpOnce(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	crewLog(t, dir, short, "T-1", agent.Event{Kind: agent.Text, Text: "Reading."})
	out := mustBfc(t, dir, "prime", "firstmate")
	if len(out) > primeLimit || strings.Contains(out, "The skill is cut here") {
		t.Errorf("%d bytes of at most %d, cut: %v", len(out), primeLimit, strings.Contains(out, "The skill is cut here"))
	}
	for _, want := range []string{"**Help a stuck crewmate once.**", "never widen the Task", "When only the developer can decide, say nothing to it"} {
		if !strings.Contains(out, want) {
			t.Errorf("the prompt lacks %q", want)
		}
	}
}
