package main

import (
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

// Issue #325, plan bfc-g5ya: bfc crew report, and a Crewmate that is stuck.

// asCrewmate makes the bfc commands of the test those of the session of the
// Task.
func asCrewmate(t *testing.T, short, task string) {
	t.Helper()
	setEnv(t, agentEnv, "1")
	setEnv(t, claude.StartedEnv, "1")
	setEnv(t, runEnv, short+"/"+task)
}

// asPerson makes them those of the developer's terminal again.
func asPerson(t *testing.T) {
	t.Helper()
	for _, name := range []string{agentEnv, claude.StartedEnv, runEnv} {
		setEnv(t, name, "")
	}
}

// withFirstmate gives the clone a First mate that ran before.
func withFirstmate(t *testing.T, dir string) {
	t.Helper()
	d := filepath.Join(filepath.Dir(string(runDirIn(t, dir))), "firstmate")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(d, "snapshot.json"), `{"tip":"","plans":{},"inbox":[]}`)
}

// firstTurns makes the sessions of T-1 run each of the scripts in turn, one a
// turn, and then work like any other. $BFC is the built bfc.
func (r *crewRun) firstTurns(scripts ...string) {
	r.t.Helper()
	count := filepath.ToSlash(filepath.Join(r.gates, "turns"))
	setEnv(r.t, "BFC", filepath.ToSlash(bfcBinary(r.t)))
	var cases strings.Builder
	for i, s := range scripts {
		cases.WriteString(strings.Repeat("x", i+1) + ") " + s + "\n exit 0;;\n")
	}
	setEnv(r.t, "FAKECLAUDE_EXEC", `case "$PWD" in */T-1) printf x >> '`+count+`'; case "$(cat '`+count+`')" in
`+cases.String()+`esac;; esac; `+mustTestEnv(r.t, "FAKECLAUDE_EXEC"))
}

// isStuck waits until the crewmate of the Task is stuck. The runner may take up
// an independent Task before it, so at first there may be no such crewmate.
func (r *crewRun) isStuck(task string) {
	r.t.Helper()
	r.eventually(task+" stuck", func() bool {
		return slices.ContainsFunc(crewOf(r.t, r.dir), func(c crewmateJSON) bool { return c.Task == task && c.State == crewStuck })
	})
}

// independentTasks makes T-2 wait for nothing.
func (r *crewRun) independentTasks() {
	r.t.Helper()
	doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,\n  behind the setting.", "- T-2: Separate.\n  after: none", 1)
	writeRef(r.t, r.dir, "independent Tasks", map[string][]byte{core.PlanDir(r.id) + "/plan.md": []byte(doc)})
	as(r.t, r.dir, janaP)
	mustBfc(r.t, r.dir, "approve", r.short)
	as(r.t, r.dir, adaP)
}

// AC-1: each report of a Crewmate is one file; nobody else reports, and a
// Crewmate hands nothing off.
func TestOnlyACrewmateReports(t *testing.T) {
	t.Parallel()
	dir, short, id, _ := workingCrewmate(t)
	d := runDirIn(t, dir)
	reports := func() []crewReport { return d.reports(short, "T-1", "") }

	refused := func(who string, args ...string) {
		t.Helper()
		before := treeOf(t, string(d))
		if out, err := bfcIn(t, dir, args...); err == nil {
			t.Errorf("%s: %v succeeded:\n%s", who, args, out)
		}
		if after := treeOf(t, string(d)); !slices.Equal(before, after) {
			t.Errorf("%s: %v wrote something:\n%q", who, args, after)
		}
	}
	everyKind := func(who string) {
		t.Helper()
		for _, kind := range []string{"done", "stuck", "decision"} {
			refused(who, "crew", "report", kind, "-m", "x")
		}
	}
	everyKind("the developer")
	setEnv(t, agentEnv, "1")
	everyKind("the developer's Claude Code")
	setEnv(t, runEnv, firstmateMark)
	setEnv(t, claude.StartedEnv, firstmateMark)
	everyKind("the First mate")
	setEnv(t, claude.StartedEnv, "1")
	setEnv(t, runEnv, runMark(short, pullRequestWork)[len(runEnv)+1:])
	everyKind("another step of bfc")
	asCrewmate(t, short, "T-2")
	everyKind("a crewmate whose Claim is gone")

	asCrewmate(t, short, "T-1")
	for _, args := range [][]string{
		{"later", "-m", "x"},
		{"done", "-m", " "},
		{"stuck", "-m", "x", "--option", "a", "--option", "b"},
		{"decision", "-m", "x", "--option", "a"},
		{"decision", "-m", "x", "--option", "a", "--option", "b", "--recommend", "c"},
	} {
		refused("the crewmate", append([]string{"crew", "report"}, args...)...)
	}
	mustBfc(t, dir, "crew", "report", "done", "-m", "Added it.")
	mustStdin(t, dir, "The test \"pay\"\nfails.\n", "crew", "report", "stuck")
	mustBfc(t, dir, "crew", "report", "decision", "-m", "Which one?", "--option", "A, or so", "--option", "B", "--recommend", "B")
	got := reports()
	if len(got) != 3 || got[0].Kind != "done" || got[1].Kind != "stuck" || got[1].Text != "The test \"pay\"\nfails." || got[2].Kind != "decision" {
		t.Fatalf("reports = %+v", got)
	}
	if r := got[2]; !slices.Equal(r.Options, []string{"A, or so", "B"}) || r.Recommended != "B" || r.Claim != claimEvents(t, dir, id)[0].ID.String() || r.At.IsZero() || r.By != "" {
		t.Errorf("the decision = %+v", r)
	}
	if c := oneCrewmate(t, dir); c.State != crewWorking || c.Report == nil || c.Report.ID != got[2].ID || c.Report.Kind != "decision" {
		t.Errorf("crewmate = %+v, report %+v", c, c.Report)
	}

	for _, args := range [][]string{{"--done", "--no-checks", "none"}, nil} {
		_, err := bfcIn(t, dir, append([]string{"handoff", short, "T-1", "-m", "x"}, args...)...)
		if err == nil || !strings.Contains(err.Error(), "bfc crew report") {
			t.Errorf("handoff %v: %v", args, err)
		}
	}
	if got := taskStates(t, dir, id)["T-1"]; got != core.TaskClaimed {
		t.Errorf("T-1 is %s after a refused Handoff", got)
	}
}

// AC-2: a turn that ends without a report, or with done and nothing to merge,
// gets exactly one more turn that says what is missing.
func TestASessionIsSentBackOnce(t *testing.T) {
	t.Parallel()
	const commit = `echo x > T-1.txt; git add T-1.txt; git commit -qm T-1; `
	for name, c := range map[string]struct {
		first, second string
		told          string // what the second turn is told
		stuck         string // what the report of bfc says, "" when the turn repaired it
	}{
		"no report, then done":            {commit, `$BFC crew report done -m Done.`, "ended without a report", ""},
		"uncommitted, then committed":     {`echo x > T-1.txt; $BFC crew report done -m Done.`, `git add T-1.txt; git commit -qm T-1; $BFC crew report done -m Done.`, "uncommitted changes", ""},
		"no commit, then committed":       {`$BFC crew report done -m Done.`, commit + `$BFC crew report done -m Done.`, "made no commit", ""},
		"never a report":                  {commit, "true", "ended without a report", "ended without a report"},
		"uncommitted twice":               {`echo x > T-1.txt; $BFC crew report done -m Done.`, `$BFC crew report done -m Done.`, "uncommitted changes", "uncommitted changes"},
		"no report, then done, no commit": {"true", `$BFC crew report done -m Done.`, "made no commit", "made no commit"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newCrewRun(t)
			withFirstmate(t, r.dir)
			r.firstTurns(c.first, c.second, `echo third > '`+filepath.ToSlash(r.gates)+`/third'`)
			r.start()
			r.wait()

			starts := r.starts("T-1")
			if len(starts) != 2 || !resumes(starts[1]) || !strings.Contains(starts[1].prompt, c.told) || !strings.Contains(starts[1].prompt, "bfc crew report done") {
				t.Fatalf("starts = %+v, want one more turn told %q", starts, c.told)
			}
			d := runDirIn(t, r.dir)
			last, _ := d.newestReport(r.short, "T-1")
			if c.stuck == "" {
				if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted {
					t.Errorf("T-1 is %s, want it merged", got)
				}
				return
			}
			if last.Kind != reportStuck || last.By != byBfc || !strings.Contains(last.Text, c.stuck) {
				t.Errorf("the last report = %+v, want bfc's stuck that says %q", last, c.stuck)
			}
			if got := r.crewmate("T-1"); got.State != crewStuck {
				t.Errorf("crewmate = %+v", got)
			}
		})
	}
}

// AC-2, AC-3, AC-12, AC-14: a session that ends with an error is stuck at once.
// It keeps everything and is not in the Inbox; the independent Task goes on,
// the runner ends without a Change review and bfc run leaves it stuck.
func TestAStuckCrewmateKeepsEverything(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	withFirstmate(t, r.dir)
	r.independentTasks()
	r.firstTurns(`echo half > half.txt; echo 'the model is overloaded' >&2; exit 1`)
	crew := r.short + "/T-1"
	r.start()
	r.wait()

	worktree := r.starts("T-1")[0].dir
	stays := func(when string) {
		t.Helper()
		if got := taskStates(t, r.dir, r.id); got["T-1"] != core.TaskClaimed || got["T-2"] != core.TaskCompleted {
			t.Errorf("%s: states = %v", when, got)
		}
		if n := len(r.starts("T-1")); n != 1 {
			t.Errorf("%s: T-1 had %d turns, want 1", when, n)
		}
		if got := strings.TrimSpace(readFile(t, filepath.Join(worktree, "half.txt"))); got != "half" {
			t.Errorf("%s: the uncommitted change is %q", when, got)
		}
		in := inboxOf(t, r.dir)
		if len(in.Blocked)+len(in.Questions)+len(in.Work.Paused) != 0 {
			t.Errorf("%s: the Inbox has %+v", when, in)
		}
		if isFile(runDirIn(t, r.dir).taskLog(r.short, "change-review")) || isFile(runDirIn(t, r.dir).taskLog(r.short, "pull-request")) {
			t.Errorf("%s: a Change review or a pull request began", when)
		}
	}
	stays("after the runner ended")
	c := r.crewmate("T-1")
	if c.State != crewStuck || c.Report == nil || c.Report.Kind != "stuck" || c.LastReport == nil || !strings.Contains(*c.LastReport, "the model is overloaded") || c.End != nil {
		t.Errorf("crewmate = %+v", c)
	}
	command := "bfc crew steer " + crew
	if text := mustBfc(t, r.dir, "crew", "status"); !strings.Contains(text, "stuck") || !strings.Contains(text, "waits for the First mate; "+command) {
		t.Errorf("status:\n%s", text)
	}
	p := planWork(t, r.dir, r.short)
	if p.Phase == nil || p.Phase.Name != core.PhaseStuck || p.Phase.Command != command || len(p.Phase.WaitsOn) != 0 || !strings.Contains(p.Phase.Message, "T-1 is stuck and waits for the First mate") {
		t.Errorf("phase = %+v", p.Phase)
	}
	if text := mustBfc(t, r.dir, "work"); !strings.Contains(text, "T-1 is stuck and waits for the First mate") || !strings.Contains(text, "Run "+command) {
		t.Errorf("work:\n%s", text)
	}
	runs, err := (&tuiPlans{cmd: implementIn(t, r.dir).cmd}).TaskRuns(t.Context(), r.short)
	if err != nil || len(runs) != 2 || !runs[0].Running || !runs[0].Stuck || runs[1].Stuck {
		t.Errorf("runs of the tasks tab = %+v, %v", runs, err)
	}

	if out := mustBfc(t, r.dir, "run", r.short); !strings.Contains(out, crew+" is stuck and waits for the First mate") {
		t.Errorf("bfc run does not say so:\n%s", out)
	}
	stays("after bfc run")
	if _, err := bfcIn(t, r.dir, "crew", "stop", crew); err == nil || !strings.Contains(err.Error(), "is stuck") {
		t.Errorf("stop: %v", err)
	}
	if out, err := bfcIn(t, r.dir, "run", "retry", r.short, "T-1"); err == nil {
		t.Errorf("a stuck Task was retried on another model:\n%s", out)
	}

	// AC-8: words of the developer start it again there. This session failed
	// before it had an ID, so a new one is told what happened.
	setEnv(t, "FAKECLAUDE_EXEC", `rm -f half.txt; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	steerInProcess(t, r, "T-1", "Try again.")
	r.wait()
	starts := r.starts("T-1")
	if len(starts) != 2 || starts[1].dir != worktree || !strings.Contains(starts[1].prompt, "Try again.") || !strings.Contains(starts[1].prompt, "the model is overloaded") {
		t.Fatalf("starts = %+v, want a session in %s that is told the report and the words", starts, worktree)
	}
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted || claimsOf(t, r.dir, r.id)["T-1"] != 1 {
		t.Errorf("T-1 is %s with %d Claims", got, claimsOf(t, r.dir, r.id)["T-1"])
	}
}

// AC-5: words start a stuck crewmate in the run that still works on another
// Task.
func TestWordsStartAStuckCrewmateInTheSameRun(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t, "T-2")
	withFirstmate(t, r.dir)
	r.independentTasks()
	r.firstTurns(`$BFC crew report stuck -m 'Which client?'`)
	r.start()
	r.began("T-2")
	r.isStuck("T-1")
	if p := planWork(t, r.dir, r.short); p.Phase == nil || p.Phase.Name != core.PhaseWorking || strings.Contains(p.Phase.Message, "T-1") {
		t.Errorf("phase while T-2 goes on = %+v", p.Phase)
	}
	// AC-14: the row of the Task says it also while the plan is worked on.
	text := mustBfc(t, r.dir, "work")
	i := strings.Index(text, "\n  T-1 ")
	row, _, _ := strings.Cut(text[i+1:], "\n")
	if want := "stuck, waits for the First mate; bfc crew steer " + r.short + "/T-1 says something to it"; !strings.Contains(row, want) {
		t.Errorf("the row of T-1 = %q, want %q in it", row, want)
	}
	if strings.Count(text, "is stuck")+strings.Count(text, "stuck, ") != 1 || !strings.Contains(mustBfc(t, r.dir, "work", "--json"), `"stuck": true`) {
		t.Errorf("bfc work:\n%s", text)
	}

	if got := r.steer("T-1", "The old one."); got.State != steerStarting {
		t.Errorf("steer = %+v, want starting", got)
	}
	r.eventually("T-1 completed", func() bool { return taskStates(t, r.dir, r.id)["T-1"] == core.TaskCompleted })
	if got := taskStates(t, r.dir, r.id)["T-2"]; got != core.TaskClaimed {
		t.Errorf("T-2 is %s, want the same run still at work on it", got)
	}
	if starts := r.starts("T-1"); len(starts) != 2 || !resumes(starts[1]) || starts[1].dir != starts[0].dir || !strings.Contains(starts[1].prompt, "The old one.") {
		t.Errorf("starts = %+v, want the session resumed with the words", starts)
	}
	r.open("T-2")
	r.wait()
	if text := mustBfc(t, r.dir, "crew", "log", r.short+"/T-1"); !strings.Contains(text, "T-1 reports stuck: Which client?") {
		t.Errorf("the log lacks the report:\n%s", text)
	}
}

// AC-9, AC-7: without a First mate a stuck crewmate is Blocked at once, with
// its report as the Handoff, and a decision is one Question with its options.
func TestAStuckCrewmateWithoutAFirstmateIsBlocked(t *testing.T) {
	t.Parallel()
	t.Run("stuck", func(t *testing.T) {
		t.Parallel()
		r := newCrewRun(t)
		r.firstTurns(`$BFC crew report stuck -m 'The payment test fails.

Tried twice.'`)
		r.start()
		r.wait()
		if _, h := handoffOf(t, r.dir, r.id); h.Task != "T-1" || h.Done || h.Agent != "claude-code" || h.Note != "The payment test fails.\n\nTried twice." {
			t.Errorf("Handoff = %+v", h)
		}
		in := inboxOf(t, r.dir)
		if len(in.Blocked) != 1 || in.Blocked[0].Note != "The payment test fails." || len(in.Questions) != 0 {
			t.Errorf("Inbox = %+v", in)
		}
		if c := r.crewmate("T-1"); c.State != crewPaused || isFile(runDirIn(t, r.dir).stuckMark(r.short, "T-1")) {
			t.Errorf("crewmate = %+v", c)
		}
	})
	t.Run("decision", func(t *testing.T) {
		t.Parallel()
		r := newCrewRun(t)
		r.firstTurns(`$BFC crew report decision -m 'Which format?' --option 'JSON, plain' --option CSV --recommend CSV`)
		r.start()
		r.wait()
		qs := openQuestionsOf(t, r.dir, r.id)
		if len(qs) != 1 || !slices.Equal(qs[0].To, []string{"ada@example.com"}) || qs[0].Body != "Which format?" || !slices.Equal(qs[0].Options, []string{"JSON, plain", "CSV"}) || qs[0].Recommended != "CSV" || qs[0].Agent != "claude-code" {
			t.Fatalf("Questions = %+v", qs)
		}
		if in := inboxOf(t, r.dir); len(in.Blocked) != 1 || !slices.Equal(in.Blocked[0].Questions, []string{qs[0].ID.String()}) || len(in.Questions) != 1 {
			t.Errorf("Inbox = %+v", in)
		}
		if c := r.crewmate("T-1"); c.State != crewBlocked {
			t.Errorf("crewmate = %+v", c)
		}
		if st, _ := runDirIn(t, r.dir).readState(r.short); st.State != runAsking {
			t.Errorf("state = %+v", st)
		}
	})
}

// AC-2: words that wait when a crewmate reports that it is stuck go first: it
// reads them instead of waiting for the First mate.
func TestWordsBeforeAStuckReportCounts(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	withFirstmate(t, r.dir)
	d := runDirIn(t, r.dir)
	m := crewWords{ID: ulid.Make().String(), From: fromDeveloper, Text: "The old one.", At: time.Now()}
	src := filepath.Join(t.TempDir(), "words.json")
	if err := writeJSON(src, m); err != nil {
		t.Fatal(err)
	}
	target := filepath.ToSlash(d.wordsFile(r.short, "T-1", m.ID))
	r.firstTurns(`$BFC crew report stuck -m 'Which client?'; mkdir -p "$(dirname '` + target + `')"; cp '` + filepath.ToSlash(src) + `' '` + target + `'`)
	r.start()
	r.wait()
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted {
		t.Errorf("T-1 is %s", got)
	}
	if got := r.said("T-1"); !slices.Equal(got, []string{"developer: The old one."}) {
		t.Errorf("said = %q", got)
	}
}

// AC-2: a crewmate that somebody stopped is stopped, not stuck.
func TestAStoppedCrewmateIsNotStuck(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t, "T-1")
	withFirstmate(t, r.dir)
	r.start()
	r.began("T-1")
	mustBfc(t, r.dir, "crew", "stop", r.short+"/T-1")
	r.wait()
	if c := r.crewmate("T-1"); c.State != crewStopped || c.Report != nil || len(r.starts("T-1")) != 1 {
		t.Errorf("crewmate = %+v, %d turns", c, len(r.starts("T-1")))
	}
}

// AC-4, AC-13: bfc crew status lists a plan that the runner finished, with the
// time of the first time only.
func TestCrewStatusListsFinishedPlans(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	r.start()
	r.wait()
	d := runDirIn(t, r.dir)
	first, ok := d.finished(r.short)
	s, err := store.Open(r.dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	got, finished, err := gatherCrewAndPlans(inPlace(t, r.dir), s, time.Now())
	if !ok || err != nil || len(finished) != 1 || finished[0].ShortID != r.short || finished[0].Plan != r.id.String() || time.Since(finished[0].At) > time.Hour {
		t.Fatalf("finished = %+v, %v", finished, err)
	}
	for _, c := range got {
		if c.Report == nil || c.Report.Kind != "done" {
			t.Errorf("report of %s = %+v", c.ID, c.Report)
		}
	}
	mustBfc(t, r.dir, "run", r.short)
	if again, _ := d.finished(r.short); !again.Equal(first) {
		t.Errorf("finished again at %s, want the first time %s", again, first)
	}
	if entries := crewLogOf(t, r.dir, r.short+"/T-1").Entries; !slices.ContainsFunc(entries, func(e crewEntryJSON) bool {
		return e.Kind == agent.Kind("bfc") && e.Text == "T-1 reports done: Worked on T-1."
	}) {
		t.Errorf("the log lacks the report: %+v", entries)
	}
}
