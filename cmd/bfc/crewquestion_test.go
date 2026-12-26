package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// Issue #326, plan bfc-1716 T-3: a crewmate that answers a question. Its
// process is the built bfc, and its session the fake Claude Code.

// questionRepo is the clone of Ana in a team of two whose sessions run script.
// $BFC is the built bfc. gates is a directory for the files of a script.
type questionRepo struct {
	t                       *testing.T
	dir, ben, gates, argLog string
}

// reportsAnswer is a script that ends the turn with an answer.
const reportsAnswer = `printf '%s\n' 'The cache is stale.' '' '## Evidence' 'ci.yml:12' '' '## Not checked' 'none' | $BFC crew report answer --sure medium >/dev/null || exit 1`

func newQuestionRepo(t *testing.T, script string) questionRepo {
	t.Helper()
	ana, ben, _ := joinedClones(t)
	r := questionRepo{t: t, dir: ana, ben: ben, gates: t.TempDir(), argLog: filepath.Join(t.TempDir(), "args.log")}
	writeFile(t, filepath.Join(ana, ".beforecode", "config.yaml"),
		"version: 9\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\nclaude:\n  command: '"+fakeClaude(t)+"'\n  models: [haiku, opus]\n")
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	setEnv(t, "FAKECLAUDE_ARGS_LOG", r.argLog)
	setEnv(t, "BFC", filepath.ToSlash(bfcBinary(t)))
	setEnv(t, "GATES", filepath.ToSlash(r.gates))
	r.script(script)
	t.Cleanup(r.end)
	return r
}

func (r questionRepo) script(s string) { r.t.Helper(); setEnv(r.t, "FAKECLAUDE_EXEC", s) }

// holdsFor is a script that waits for the file name in the gates.
func holdsFor(name string) string {
	return `touch "$GATES/` + name + `.began"; until [ -f "$GATES/` + name + `" ]; do sleep 0.05; done; `
}

func (r questionRepo) runDir() runDir { r.t.Helper(); return runDirIn(r.t, r.dir) }

// end stops what still runs, so that the directories of the test can go.
func (r questionRepo) end() {
	d := r.runDir()
	for _, id := range d.questionIDs() {
		if _, alive, _ := d.questionRun(id).readLock(staleAfter); alive {
			_ = writeJSON(d.halt(questionDir, id), crewStop{By: fromDeveloper})
		}
		for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			if _, alive, _ := d.questionRun(id).readLock(staleAfter); !alive {
				break
			}
		}
	}
}

// bfc runs the command as the built bfc would, so that it can start a process.
func (r questionRepo) bfc(args ...string) (string, error) {
	r.t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd("dev")
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(binaryIn(r.t, r.dir).Context())
	return out.String(), err
}

func (r questionRepo) must(args ...string) string {
	r.t.Helper()
	out, err := r.bfc(args...)
	if err != nil {
		r.t.Fatalf("bfc %q: %v\n%s", args, err, out)
	}
	return out
}

func (r questionRepo) spawn(args ...string) string {
	r.t.Helper()
	id := strings.TrimSpace(r.must(append([]string{"crew", "spawn", "--goal", "Why does CI fail?", "--words", "Look at why CI fails, please."}, args...)...))
	if !store.IsCrewID(id) {
		r.t.Fatalf("spawn printed %q, want an ID", id)
	}
	return id
}

func (r questionRepo) show(id string) (out questionShowJSON) {
	r.t.Helper()
	if err := json.Unmarshal([]byte(mustBfc(r.t, r.dir, "crew", "show", id, "--json")), &out); err != nil {
		r.t.Fatal(err)
	}
	return out
}

// becomes waits until the crewmate is in the state.
func (r questionRepo) becomes(id, state string) questionShowJSON {
	r.t.Helper()
	for deadline := time.Now().Add(crewTestWait); ; time.Sleep(50 * time.Millisecond) {
		q := r.show(id)
		if q.State == state {
			return q
		}
		if time.Now().After(deadline) {
			log, _ := os.ReadFile(r.runDir().taskLog(questionDir, id))
			out, _ := os.ReadFile(filepath.Join(r.runDir().plan(questionDir), "crewmates.log"))
			r.t.Fatalf("%s is %s, not %s; its log:\n%s\n%s", id, q.State, state, log, out)
		}
	}
}

func (r questionRepo) began(name string) {
	r.t.Helper()
	for deadline := time.Now().Add(crewTestWait); !isFile(filepath.Join(r.gates, name+".began")); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			r.t.Fatalf("the command %s did not begin", name)
		}
	}
}

func (r questionRepo) open(name string) {
	r.t.Helper()
	writeFile(r.t, filepath.Join(r.gates, name), "")
}

func (r questionRepo) steer(id, text string) steerJSON {
	r.t.Helper()
	var out steerJSON
	if err := json.Unmarshal([]byte(r.must("crew", "steer", id, "-m", text, "--json")), &out); err != nil {
		r.t.Fatal(err)
	}
	return out
}

func statusOf(t *testing.T, dir string, args ...string) (out crewJSON) {
	t.Helper()
	if err := json.Unmarshal([]byte(mustBfc(t, dir, append([]string{"crew", "status", "--json"}, args...)...)), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// refs are the branches and the Plans ref of the clone, with their commits.
func refs(t *testing.T, dir string) string {
	t.Helper()
	return gitIn(t, dir, "for-each-ref", "--format=%(refname) %(objectname)", "refs/heads", plansRef)
}

// AC-1, AC-2, AC-3, AC-5, AC-9: a question without a plan is answered in a
// worktree at the newest commit of the remote, and nothing else of the clone
// changes. Its reports stay after it is closed.
func TestAQuestionIsAnsweredWithoutAPlan(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, holdsFor("look")+`echo lab > lab.txt; `+reportsAnswer)
	gitIn(t, r.ben, "commit", "-q", "--allow-empty", "-m", "newer")
	gitIn(t, r.ben, "push", "-q", "origin", "main")
	newest := gitIn(t, r.ben, "rev-parse", "HEAD")
	checkout, before := checkoutOf(t, r.dir), refs(t, r.dir)

	start := time.Now()
	id := r.spawn()
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("spawn took %s", took)
	}
	r.began("look")
	q := r.becomes(id, crewWorking)
	if q.Goal != "Why does CI fail?" || q.Words != "Look at why CI fails, please." || q.Plan != nil || q.Model == nil || *q.Model != "haiku" || q.Worktree == nil || q.Report != nil || len(q.Reports) != 0 || q.Closed != nil {
		t.Errorf("while it works: %+v", q)
	}
	wt := *q.Worktree
	if got := gitIn(t, wt, "rev-parse", "HEAD"); got != newest || gitTryOut(wt, "symbolic-ref", "-q", "HEAD") != "" {
		t.Errorf("the worktree is at %s on %q, want %s and no branch", got, gitTryOut(wt, "symbolic-ref", "-q", "HEAD"), newest)
	}
	st := statusOf(t, r.dir)
	if len(st.Crewmates) != 0 || len(st.Questions) != 1 || st.Questions[0].ID != id || st.Questions[0].State != crewWorking || st.Questions[0].Quiet {
		t.Errorf("status = %+v", st)
	}
	refusedWith(t, r.dir, []string{"crew", "close", id}, "works", "bfc crew stop")
	r.open("look")

	q = r.becomes(id, crewAnswered)
	answer := "The cache is stale.\n\n## Evidence\nci.yml:12\n\n## Not checked\nnone"
	if len(q.Reports) != 1 || q.Reports[0].Text != answer || q.Reports[0].Sure != "medium" || q.Report == nil || q.Report.Kind != "answer" || q.Report.Sure != "medium" || q.LastReport == nil || *q.LastReport != "The cache is stale." || q.Cost.Spent == 0 {
		t.Errorf("answered: %+v", q)
	}
	started := invocations(t, r.argLog)
	if len(started) != 1 || !strings.HasSuffix(filepath.ToSlash(started[0].dir), "/crew/"+id) {
		t.Fatalf("sessions = %+v, want one in the worktree", started)
	}
	for _, want := range []string{"Why does CI fail?", "Look at why CI fails, please.", "at " + newest[:7] + " of the default branch main", "laboratory", "bfc crew report answer --sure", "## Not checked"} {
		if !strings.Contains(started[0].prompt, want) {
			t.Errorf("the prompt lacks %q:\n%s", want, started[0].prompt)
		}
	}
	if got := checkoutOf(t, r.dir); got != checkout {
		t.Errorf("the developer's checkout changed:\n%s\nwas\n%s", got, checkout)
	}
	if got := refs(t, r.dir); got != before {
		t.Errorf("refs:\n%s\nwere\n%s", got, before)
	}
	lines := loggedUsage(t, r.dir)
	if len(lines) != 1 || lines[0].Role != "crewmate" || lines[0].Crewmate != id || lines[0].Plan != "" || lines[0].Task != "" {
		t.Errorf("usage = %+v", lines)
	}
	if text := mustBfc(t, r.dir, "usage"); !strings.Contains(text, "crewmate") {
		t.Errorf("bfc usage:\n%s", text)
	}
	if text := mustBfc(t, r.dir, "crew", "log", id); !strings.Contains(text, id+" reports answer: The cache is stale.") {
		t.Errorf("log:\n%s", text)
	}
	if text := mustBfc(t, r.dir, "crew", "status"); !strings.Contains(text, id) || !strings.Contains(text, "how sure: medium, cost $0.09") || !strings.Contains(text, "The cache is stale.") || strings.Contains(text, "No crewmates") {
		t.Errorf("status:\n%s", text)
	}

	if out := mustBfc(t, r.dir, "crew", "close", id); !strings.Contains(out, "bfc crew show "+id) {
		t.Errorf("close: %s", out)
	}
	if _, err := os.Stat(wt); !os.IsNotExist(err) {
		t.Errorf("the worktree is still there: %v", err)
	}
	for _, line := range strings.Split(gitIn(t, r.dir, "worktree", "list", "--porcelain"), "\n") {
		if strings.Contains(line, id) {
			t.Errorf("git still knows %s", line)
		}
	}
	text := mustBfc(t, r.dir, "crew", "show", id)
	for _, want := range []string{"Why does CI fail?", "Look at why CI fails, please.", "State:     closed", "answer, how sure: medium", answer} {
		if !strings.Contains(text, want) {
			t.Errorf("show after close lacks %q:\n%s", want, text)
		}
	}
	if got := statusOf(t, r.dir).Questions; len(got) != 0 {
		t.Errorf("status lists the closed one: %+v", got)
	}
	if got := statusOf(t, r.dir, "--all").Questions; len(got) != 1 || got[0].State != crewClosed || got[0].Closed == nil {
		t.Errorf("status --all = %+v", got)
	}
	refusedWith(t, r.dir, []string{"crew", "steer", id, "-m", "And why?"}, "is closed", "bfc crew spawn")
	refusedWith(t, r.dir, []string{"crew", "stop", id}, "closed")
	if got := refs(t, r.dir); got != before {
		t.Errorf("refs after close:\n%s\nwere\n%s", got, before)
	}
}

// AC-1, AC-7, AC-13: what spawn refuses starts nothing.
func TestSpawnRefuses(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, "true")
	d := r.runDir()
	refused := func(want string, args ...string) {
		t.Helper()
		if out, err := r.bfc(append([]string{"crew", "spawn"}, args...)...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("spawn %q: %v, want an error with %q\n%s", args, err, want, out)
		}
		if ids := d.questionIDs(); len(ids) != 0 || isFile(r.argLog) {
			t.Fatalf("spawn %q made %q", args, ids)
		}
	}
	refused("--goal is missing", "--words", "x")
	refused("--goal is missing", "--goal", " ", "--words", "x")
	refused("--words is missing", "--goal", "x")
	refused("one line", "--goal", "x\ny", "--words", "x")
	refused("bfc-zzzz", "--goal", "x", "--words", "x", "--plan", "bfc-zzzz")
	writeFile(t, personalFile(r.dir), "roles:\n  crewmate:\n    max_cost: lots\n")
	refused("max_cost", "--goal", "x", "--words", "x")
	refused(".git/beforecode/config.yaml", "--goal", "x", "--words", "x")
	if err := os.Remove(personalFile(r.dir)); err != nil {
		t.Fatal(err)
	}
	for _, mark := range []string{"crew/crew-ab12", "bfc-7k2m/T-1", ""} {
		asCrewmate(t, "", "")
		setEnv(t, runEnv, mark)
		refused("not an agent", "--goal", "x", "--words", "x")
		for _, args := range [][]string{{"close", "crew-ab12"}, {"allow", "crew-ab12"}} {
			if out, err := r.bfc(append([]string{"crew"}, args...)...); err == nil || !strings.Contains(err.Error(), "agent") {
				t.Errorf("%q in the session %q: %v\n%s", args, mark, err, out)
			}
		}
	}
	asPerson(t)
	for _, id := range []string{"crew-ab12", "bfc-7k2m/T-1", "..", "crew-ab12/.."} {
		if out, err := r.bfc("crew", "close", id); err == nil {
			t.Errorf("close %s succeeded:\n%s", id, out)
		}
	}
}

// AC-4: an answer needs how sure it is and both headings; the other kinds are
// for a Task, and answer is not.
func TestTheReportOfAQuestion(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := workingCrewmate(t)
	d := runDirIn(t, dir)
	id, err := d.newQuestion(crewQuestion{Goal: "Why?", Words: "why"}, "")
	if err != nil {
		t.Fatal(err)
	}
	asCrewmate(t, questionDir, id)
	const full = "It does.\n\n## Evidence\nx.go:1\n\n## Not checked\nnone"
	for _, c := range []struct {
		args []string
		want []string
	}{
		{[]string{"answer", "-m", full}, []string{"--sure"}},
		{[]string{"answer", "--sure", "very", "-m", full}, []string{"--sure", "high, medium or low"}},
		{[]string{"answer", "--sure", "high", "-m", "It does.\n\n## Not checked\nnone"}, []string{"## Evidence"}},
		{[]string{"answer", "--sure", "high", "-m", "It does.\n\n## Evidence\nx"}, []string{"## Not checked"}},
		{[]string{"answer", "--sure", "high", "-m", "It does. See ## Evidence and ## Not checked."}, []string{"## Evidence", "## Not checked"}},
		{[]string{"answer", "-m", "It does."}, []string{"--sure", "## Evidence", "## Not checked"}},
		{[]string{"answer", "--sure", "high", "-m", "## Evidence\nx\n## Not checked\nnone"}, []string{"the answer itself"}},
		{[]string{"done", "-m", "x"}, []string{"answer or stuck"}},
		{[]string{"decision", "-m", "x"}, []string{"answer or stuck"}},
		{[]string{"stuck", "--sure", "low", "-m", "x"}, []string{"--sure"}},
		{[]string{"answer", "--sure", "high", "--option", "a", "--option", "b", "-m", full}, []string{"--option"}},
	} {
		refusedWith(t, dir, append([]string{"crew", "report"}, c.args...), c.want...)
	}
	if got := d.reports(questionDir, id, ""); len(got) != 0 {
		t.Errorf("a refused report was written: %+v", got)
	}
	mustBfc(t, dir, "crew", "report", "stuck", "-m", "No access.")
	mustBfc(t, dir, "crew", "report", "answer", "--sure", "low", "-m", full)
	if got := d.reports(questionDir, id, ""); len(got) != 2 || got[0].Kind != "stuck" || got[1].Text != full || got[1].Sure != "low" {
		t.Errorf("reports = %+v", got)
	}
	asCrewmate(t, short, "T-1")
	refusedWith(t, dir, []string{"crew", "report", "answer", "--sure", "high", "-m", full}, "for a question")
	refusedWith(t, dir, []string{"crew", "report", "done", "--sure", "high", "-m", "x"}, "for a question")
}

// AC-4: a turn without a report gets one more, then the crewmate is stuck.
func TestAQuestionWithoutAReportIsStuck(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, "true")
	id := r.spawn()
	q := r.becomes(id, crewStuck)
	starts := invocations(t, r.argLog)
	if len(starts) != 2 || !resumes(starts[1]) || !strings.Contains(starts[1].prompt, "without a report") {
		t.Errorf("sessions = %+v, want the first sent back once", starts)
	}
	if len(q.Reports) != 1 || q.Reports[0].By != byBfc || q.Reports[0].Kind != "stuck" || !strings.Contains(q.Reports[0].Text, "without a report") {
		t.Errorf("reports = %+v", q.Reports)
	}
	refusedWith(t, r.dir, []string{"crew", "stop", id}, "is stuck")

	// AC-6: words start it again in its session.
	r.script(reportsAnswer)
	if got := r.steer(id, "Look at the cache."); got.State != steerStarting {
		t.Errorf("steer = %+v", got)
	}
	r.becomes(id, crewAnswered)
	starts = invocations(t, r.argLog)
	if len(starts) != 3 || !resumes(starts[2]) || starts[2].dir != starts[0].dir || !strings.Contains(starts[2].prompt, "The developer says to you about "+id+":\n\nLook at the cache.") || strings.Contains(starts[2].prompt, "acceptance criterion") {
		t.Errorf("the third session = %+v", starts[len(starts)-1])
	}
}

// AC-6: words reach a working one in its turn, and resume one that answered or
// was stopped, in the same worktree; a stop is quick and keeps everything.
func TestWordsAndAStopForAQuestion(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, holdsFor("one")+reportsAnswer)
	id := r.spawn()
	r.began("one")
	told := make(chan steerJSON, 1)
	go func() { told <- r.steer(id, "And the lint?") }()
	for d := r.runDir(); len(d.unread(questionDir, id)) == 0; time.Sleep(20 * time.Millisecond) {
	}
	r.open("one")
	if got := <-told; got.State != steerRead && got.State != steerWaiting {
		t.Errorf("steer while it works = %+v", got)
	}
	first := r.becomes(id, crewAnswered)
	if n := len(invocations(t, r.argLog)); n != 1 {
		// Words that came too late for the turn get one more of it.
		t.Logf("%d sessions", n)
	}

	r.script(`echo kept > lab.txt; ` + holdsFor("two") + reportsAnswer)
	r.steer(id, "What else?")
	r.began("two")
	start := time.Now()
	out := r.must("crew", "stop", id)
	if took := time.Since(start); took > 10*time.Second || !strings.Contains(out, "bfc crew steer "+id) {
		t.Errorf("stop took %s: %s", took, out)
	}
	q := r.show(id)
	if q.State != crewStopped || q.StoppedBy == nil || *q.StoppedBy != "developer" || *q.Worktree != *first.Worktree || strings.TrimSpace(readFile(t, filepath.Join(*q.Worktree, "lab.txt"))) != "kept" {
		t.Errorf("stopped: %+v", q)
	}
	refusedWith(t, r.dir, []string{"crew", "stop", id}, "stopped already")

	r.script(reportsAnswer)
	r.steer(id, "Go on.")
	r.becomes(id, crewAnswered)
	starts := invocations(t, r.argLog)
	last := starts[len(starts)-1]
	if !resumes(last) || last.dir != starts[0].dir || !strings.Contains(last.prompt, "Go on.") {
		t.Errorf("the last session = %+v", last)
	}
	var said []string
	for _, e := range crewLogOf(t, r.dir, id).Entries {
		if e.Kind == agent.Read {
			said = append(said, e.Text)
		}
	}
	if !slices.Equal(said, []string{"And the lint?", "What else?", "Go on."}) {
		t.Errorf("said = %q", said)
	}

	// One whose process died is interrupted, and words start it again.
	d := r.runDir()
	for _, alive, _ := d.questionRun(id).readLock(staleAfter); alive; _, alive, _ = d.questionRun(id).readLock(staleAfter) {
		time.Sleep(20 * time.Millisecond)
	}
	if err := os.Remove(d.answeredMark(questionDir, id)); err != nil {
		t.Fatal(err)
	}
	if q := r.show(id); q.State != crewInterrupted {
		t.Errorf("without a process: %s", q.State)
	}
	r.steer(id, "Still there?")
	r.becomes(id, crewAnswered)
}

// AC-10, AC-11, AC-12: the limit holds for the sum of what a question cost, and
// allow starts it again in its session.
func TestTheCostLimitOfAQuestion(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, reportsAnswer)
	setLimit(t, r.dir, "0.15")
	id := r.spawn()
	r.becomes(id, crewAnswered)
	r.script("echo half > lab.txt")
	r.steer(id, "More?")
	q := r.becomes(id, crewStopped)
	if q.StoppedBy == nil || *q.StoppedBy != "limit" || q.Report.Kind != "limit" || q.LastReport == nil || *q.LastReport != "It reached its cost limit: $0.19 of $0.15." || strings.TrimSpace(readFile(t, filepath.Join(*q.Worktree, "lab.txt"))) != "half" {
		t.Errorf("at the limit: %+v", q)
	}
	starts := invocations(t, r.argLog)
	if len(starts) != 2 || budgetGiven(starts[0]) != "0.15" || budgetGiven(starts[1]) != "0.055093" {
		t.Errorf("budgets = %q, %q", budgetGiven(starts[0]), budgetGiven(starts[1]))
	}
	refusedWith(t, r.dir, []string{"crew", "steer", id, "-m", "Go on."}, "$0.19 of $0.15", "bfc crew allow "+id)
	r.script(reportsAnswer)
	if out := r.must("crew", "allow", id); !strings.Contains(out, id+" may cost $0.15 more. It goes on:") {
		t.Errorf("allow: %s", out)
	}
	r.becomes(id, crewAnswered)
	if starts = invocations(t, r.argLog); len(starts) != 3 || !resumes(starts[2]) || budgetGiven(starts[2]) != "0.15" {
		t.Errorf("sessions = %+v", starts)
	}
}

// AC-2: --plan starts from the plan's branch where that is newest, and a fetch
// that fails is said, not fatal.
func TestWhereAQuestionStarts(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, reportsAnswer)
	short := idOf(t, r.must("new", "--no-edit", "Refunds"))
	gitIn(t, r.dir, "branch", short+"-refunds")
	gitIn(t, r.dir, "push", "-q", "origin", short+"-refunds")
	wt := filepath.Join(t.TempDir(), "wt")
	gitIn(t, r.dir, "worktree", "add", "-q", wt, short+"-refunds")
	gitIn(t, wt, "commit", "-q", "--allow-empty", "-m", "ahead")
	ahead := gitIn(t, wt, "rev-parse", "HEAD")
	gitIn(t, r.dir, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))

	id := r.spawn("--plan", short)
	q := r.becomes(id, crewAnswered)
	if got := gitIn(t, *q.Worktree, "rev-parse", "HEAD"); got != ahead || q.Plan == nil || *q.Plan != short {
		t.Errorf("the worktree is at %s of %v, want %s", got, q.Plan, ahead)
	}
	prompt := invocations(t, r.argLog)[0].prompt
	for _, want := range []string{"the branch " + short + "-refunds of the plan " + short, "bfc could not fetch from origin", "`bfc show " + short + "`"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the prompt lacks %q:\n%s", want, prompt)
		}
	}
	if u := loggedUsage(t, r.dir); len(u) != 1 || u[0].Plan != short {
		t.Errorf("usage = %+v", u)
	}
}

// idOf is the Short ID that bfc new printed.
func idOf(t *testing.T, out string) string {
	t.Helper()
	for _, w := range strings.Fields(out) {
		if shortIDName.MatchString(strings.Trim(w, ".,:()")) {
			return strings.Trim(w, ".,:()")
		}
	}
	t.Fatalf("no Short ID in %q", out)
	return ""
}

// AC-16: only an answered crewmate whose last activity is more than 7 days ago
// closes by itself, with bfc sync and with spawn, and only its own worktree
// goes; bfc doctor names those that are not finished.
func TestAnOldAnswerClosesByItself(t *testing.T) {
	t.Parallel()
	dir, short, plan, _ := workingCrewmate(t)
	commit(t, dir)
	s, err := store.Open(dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	d := runDirIn(t, dir)
	task, err := s.AddTaskWorktree(t.Context(), short, "T-1", "plan--T-1", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	ids := map[string]string{}
	make := func(name string, age time.Duration, mark func(id string) string) {
		t.Helper()
		id, err := d.newQuestion(crewQuestion{Goal: name, Words: "x"}, "")
		if err != nil {
			t.Fatal(err)
		}
		ids[name] = id
		_ = os.Remove(d.wake(questionDir, id))
		wt, err := s.AddCrewWorktree(t.Context(), id, "HEAD")
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(wt.Path, "lab.txt"), "x")
		at := now.Add(-age)
		if err := d.writeRecord(questionDir, id, taskRecord{Claimed: at, Worktree: wt.Path, Question: &crewQuestion{Goal: name, Words: "x"}}); err != nil {
			t.Fatal(err)
		}
		rep := crewReport{ID: "01MAPP579FT28BN2MPQHZ8N49R", Kind: reportAnswer, Sure: "high", Text: "Yes.", Claim: id, At: at}
		if err := os.MkdirAll(d.reportsDir(questionDir, id), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := writeJSON(filepath.Join(d.reportsDir(questionDir, id), rep.ID+".json"), rep); err != nil {
			t.Fatal(err)
		}
		if mark != nil {
			if err := writeJSON(mark(id), crewStop{By: fromDeveloper, At: at, Claim: id}); err != nil {
				t.Fatal(err)
			}
		}
	}
	const day = 24 * time.Hour
	answered := func(id string) string { return d.answeredMark(questionDir, id) }
	make("old", 7*day+time.Hour, answered)
	make("young", 6*day, answered)
	make("stuck", 30*day, func(id string) string { return d.stuckMark(questionDir, id) })
	make("stopped", 30*day, func(id string) string { return d.mark(questionDir, id) })
	make("interrupted", 30*day, nil)
	make("working", 30*day, nil)
	lock, _, err := d.questionRun(ids["working"]).acquire(4242, staleAfter)
	if err != nil {
		t.Fatal(err)
	}
	lock.keepAlive(t.Context(), heartbeat, func() {})

	out, _ := bfcIn(t, dir, "doctor")
	for _, name := range []string{"stuck", "stopped", "interrupted"} {
		if !strings.Contains(out, ids[name]+" is "+name+" since") {
			t.Errorf("bfc doctor does not name the %s one:\n%s", name, out)
		}
	}
	for _, name := range []string{"old", "young", "working"} {
		if strings.Contains(out, ids[name]) {
			t.Errorf("bfc doctor names the %s one:\n%s", name, out)
		}
	}
	stays := func(want map[string]bool) {
		t.Helper()
		for name, id := range ids {
			_, err := os.Stat(filepath.Join(worktreesRoot(t, s), "crew", id, "lab.txt"))
			if there := err == nil; there != want[name] {
				t.Errorf("the worktree of the %s one is there: %v, want %v", name, there, want[name])
			}
			if len(d.reports(questionDir, id, "")) != 1 {
				t.Errorf("the report of the %s one is gone", name)
			}
		}
		if _, err := os.Stat(task.Path); err != nil {
			t.Errorf("the worktree of the Task is gone: %v", err)
		}
	}
	all := map[string]bool{"old": true, "young": true, "stuck": true, "stopped": true, "interrupted": true, "working": true}
	stays(all)
	out, _ = bfcIn(t, dir, "sync") // Local mode: the sync itself is an error
	if strings.Count(out, "closed crew-") != 1 || !strings.Contains(out, "closed "+ids["old"]+" after 7 days without activity") {
		t.Errorf("bfc sync:\n%s", out)
	}
	all["old"] = false
	stays(all)
	if out, _ = bfcIn(t, dir, "sync"); strings.Contains(out, "crew-") {
		t.Errorf("a second bfc sync:\n%s", out)
	}
	if lines := closeOldQuestions(t.Context(), s, d, now.Add(2*day)); len(lines) != 1 || !strings.Contains(lines[0], ids["young"]) {
		t.Errorf("two days later: %q", lines)
	}
	all["young"] = false
	stays(all)

	// One that was closed while a file was in use loses its worktree later.
	rec, _ := d.readQuestion(ids["stuck"])
	rec.Question.Closed = &now
	if err := d.writeRecord(questionDir, ids["stuck"], rec); err != nil {
		t.Fatal(err)
	}
	if out, _ := bfcIn(t, dir, "doctor"); !strings.Contains(out, "is left of "+ids["stuck"]) {
		t.Errorf("bfc doctor does not name the worktree that is left:\n%s", out)
	}
	if lines := closeOldQuestions(t.Context(), s, d, now); len(lines) != 1 || !strings.Contains(lines[0], "removed the worktree of "+ids["stuck"]) {
		t.Errorf("the worktree that is left: %q", lines)
	}
	all["stuck"] = false
	stays(all)
	if got := taskStates(t, dir, plan)["T-1"]; got != core.TaskClaimed {
		t.Errorf("T-1 is %s", got)
	}
}

func worktreesRoot(t *testing.T, s *store.Store) string {
	t.Helper()
	root, err := s.TaskWorktreesRoot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return root
}
