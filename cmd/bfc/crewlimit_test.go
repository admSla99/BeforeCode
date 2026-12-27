package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// Issue #323, plan bfc-8dfc T-3: work waits at the limit of the subscription.
// How Claude Code ends a refused turn is an assumption; only an event that
// allows was seen (internal/agent/claude/testdata/README.md).

const refusalText = "You've hit your limit"

// refusal is a turn that a limit of the kind refuses, which resets at the time
// unless that is zero. A script plays it with "echo fixture=" and the path.
func refusal(t *testing.T, kind string, reset time.Time) string {
	t.Helper()
	info := fmt.Sprintf(`"status":"rejected","rateLimitType":%q`, kind)
	if !reset.IsZero() {
		info += fmt.Sprintf(`,"resetsAt":%d`, reset.Unix())
	}
	path := filepath.Join(t.TempDir(), "refusal.jsonl")
	writeFile(t, path, `{"type":"rate_limit_event","rate_limit_info":{`+info+`},"session_id":"at-limit"}`+"\n"+
		`{"type":"assistant","message":{"content":[{"type":"text","text":"`+refusalText+`"}]},"session_id":"at-limit"}`+"\n"+
		`{"type":"result","subtype":"success","is_error":true,"result":"`+refusalText+`","session_id":"at-limit"}`+"\n")
	return "echo 'fixture=" + filepath.ToSlash(path) + "'"
}

// besideT2 holds a turn of T-1 until T-2 works: a refusal before that would
// keep T-2 from starting.
const besideT2 = `until grep -q "dir=.*T-2$" "$FAKECLAUDE_ARGS_LOG"; do sleep 0.05; done; `

// works ends a turn of T-1 with everything in its worktree committed.
const works = `git add -A; git commit -qm "work on T-1"; $BFC crew report done -m "Worked." >/dev/null || exit 1`

// resumeIn runs bfc crew resume while a runner that only takes hand-overs is
// alive, so that no process is started.
func resumeIn(t *testing.T, dir string) (out resumeJSON) {
	t.Helper()
	d := runDirIn(t, dir)
	l, _, err := d.acquire(4242, staleAfter)
	if err != nil || l == nil {
		t.Fatalf("acquire: %v", err)
	}
	l.keepAlive(t.Context(), heartbeat, func() {})
	defer l.release()
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "crew", "resume", "--json")), &out); err != nil {
		t.Fatal(err)
	}
	for _, short := range out.Resumed {
		if !slices.Contains(d.queued(), short) {
			t.Errorf("%s was not handed to the runner: %v", short, d.queued())
		}
		d.unqueue(short)
	}
	return out
}

func workOfPlan(t *testing.T, dir, short string) workPlanJSON {
	t.Helper()
	var w workJSON
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "work", "--local", "--json")), &w); err != nil {
		t.Fatal(err)
	}
	return w.Plans[slices.IndexFunc(w.Plans, func(p workPlanJSON) bool { return p.ShortID == short })]
}

// AC-9: what the mark keeps from its start.
func TestWhatTheLimitHolds(t *testing.T) {
	t.Parallel()
	now := time.Now()
	hour, later := now.Add(time.Hour), now.Add(48*time.Hour)
	var m limitMark
	if m.holds("a", false, now) {
		t.Error("without a mark something waits")
	}
	m.refuse("a", hour, now)
	for _, c := range []struct {
		id   string
		at   time.Time
		want bool
	}{{"a", now, true}, {"b", now, true}, {"a", hour, true}, {"b", hour, false}} {
		if got := m.holds(c.id, false, c.at); got != c.want {
			t.Errorf("%s after %v: holds = %v", c.id, c.at.Sub(now), got)
		}
	}
	m.refuse("b", later, now)
	m.refuse("c", hour, now)
	m.refuse("d", time.Time{}, now)
	if m.Reset == nil || !m.Reset.Equal(later) || len(m.Waiting) != 4 {
		t.Errorf("of two limits the later reset does not count: %+v", m)
	}
	// A refusal after the reset is a new one, and a time that is over is none.
	m.refuse("a", hour, later)
	if m.Reset != nil || !m.Since.Equal(later) || !m.holds("new", false, later.Add(1000*time.Hour)) || len(m.Waiting) != 4 {
		t.Errorf("after the reset: %+v", m)
	}
}

// AC-8, AC-9, AC-11: a refused crewmate keeps everything and wakes nobody, the
// one beside it goes on, and nothing starts until the resume. Refused again,
// it waits as before.
func TestACrewmateWaitsAtTheLimit(t *testing.T) {
	t.Parallel()
	reset := time.Now().Add(3 * time.Hour).Truncate(time.Second)
	refused := refusal(t, "five_hour", reset)
	r := newWakeRun(t, besideT2+"echo half > half.txt; "+refused, refused, works)
	r.independentTasks()
	r.ran()
	// The approval of before the run is news, the refusal is not.
	if told := r.wake(); strings.Contains(told, "/T-1 reports") || strings.Contains(told, "limit") {
		t.Errorf("the First mate is told of the limit:\n%s", told)
	}

	atLimit := func(sessions int) {
		t.Helper()
		if got := taskStates(t, r.dir, r.id); got["T-1"] != core.TaskClaimed || got["T-2"] != core.TaskCompleted {
			t.Fatalf("states = %v", got)
		}
		c := r.crewmate("T-1")
		if c.State != crewQueued || c.Wait == nil || c.Wait.Reason != "limit" || c.Wait.Reset == nil || !c.Wait.Reset.Equal(reset) || c.StoppedBy != nil {
			t.Fatalf("crewmate = %+v, wait %+v", c, c.Wait)
		}
		if n := len(r.starts("T-1")); n != sessions {
			t.Errorf("%d sessions of T-1, want %d", n, sessions)
		}
		if n := len(r.handoffs("T-1")); n != 0 {
			t.Errorf("%d Handoffs", n)
		}
		if told := r.wake(); told != "" {
			t.Errorf("the limit woke the First mate:\n%s", told)
		}
		d := runDirIn(t, r.dir)
		rec, _ := d.readRecord(r.short, "T-1")
		if rec.Session != "at-limit" || strings.TrimSpace(readFile(t, filepath.Join(rec.Worktree, "half.txt"))) != "half" {
			t.Errorf("record = %+v", rec)
		}
		if st, _ := d.readState(r.short); st.State != runLimit || !strings.Contains(st.Message, resumeCommand) {
			t.Errorf("state = %+v", st)
		}
	}
	atLimit(1)
	if text := strings.Join(textsOf(crewLogOf(t, r.dir, r.short+"/T-1")), "\n"); !strings.Contains(text, `"rate_limit_info":{"status":"rejected"`) {
		t.Errorf("the log lacks the event of Claude Code:\n%s", text)
	}

	// Everywhere it is one thing that waits for the developer.
	st := statusOf(t, r.dir)
	if st.Limit == nil || !st.Limit.Reset.Equal(reset) || !slices.Equal(st.Limit.Waiting, []string{r.short + "/T-1"}) {
		t.Errorf("limit = %+v", st.Limit)
	}
	if in := inboxOf(t, r.dir); in.Limit == nil || len(in.Limit.Waiting) != 1 || len(in.Blocked) != 0 {
		t.Errorf("inbox = %+v", in)
	}
	when := reset.Local().Format(timeLayout)
	for _, args := range [][]string{{"inbox"}, {"crew", "status"}, {"run", "status"}, {"work", "--local"}, {"prime"}} {
		if out := mustBfc(t, r.dir, args...); !strings.Contains(out, "resets at "+when) {
			t.Errorf("bfc %v does not name the reset:\n%s", args, out)
		}
	}
	if p := workOfPlan(t, r.dir, r.short).Phase; p.Name != core.PhaseQueued || p.Command != resumeCommand || len(p.WaitsOn) != 1 {
		t.Errorf("phase = %+v", p)
	}

	// bfc run and words are accepted and start nothing.
	out, err := bfcIn(t, r.dir, "run", r.short)
	if err != nil || !strings.Contains(out, resumeCommand) {
		t.Errorf("run: %v\n%s", err, out)
	}
	if out := r.steer("T-1", "Mind the tests."); out.State != steerWaiting || !strings.Contains(out.Message, resumeCommand) {
		t.Errorf("words = %+v", out)
	}
	atLimit(1)

	if out := resumeIn(t, r.dir); !slices.Equal(out.Resumed, []string{r.short}) {
		t.Errorf("resumed = %+v", out)
	}
	r.start()
	r.wait()
	atLimit(2)
	if n := len(runDirIn(t, r.dir).unread(r.short, "T-1")); n != 1 {
		t.Errorf("%d unread words after a refused session, want them kept", n)
	}

	resumeIn(t, r.dir)
	r.start()
	r.wait()
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted {
		t.Errorf("T-1 is %s", got)
	}
	starts := r.starts("T-1")
	if len(starts) != 3 || !resumes(starts[1]) || !resumes(starts[2]) || !strings.Contains(starts[2].prompt, "Mind the tests.") {
		t.Errorf("sessions = %+v", starts)
	}
	if !slices.Contains(planFiles(t, r.dir, r.short+"-payments"), "half.txt") {
		t.Error("the changes of the refused session are not merged")
	}
	if st := statusOf(t, r.dir); st.Limit != nil || inboxOf(t, r.dir).Limit != nil {
		t.Errorf("the limit stays: %+v", st.Limit)
	}
	if out := mustBfc(t, r.dir, "crew", "resume"); !strings.Contains(out, "Nothing waits") {
		t.Errorf("resume without a limit: %s", out)
	}
}

// AC-11: a resume reaches the run that still works.
func TestAResumeInTheSameRun(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t, "T-2")
	r.firstTurns(besideT2 + refusal(t, "seven_day", time.Time{}))
	r.independentTasks()
	r.start()
	r.began("T-2")
	r.eventually("the limit", func() bool { return r.crewmate("T-1").State == crewQueued })
	if c := r.crewmate("T-1"); c.Wait.Reset != nil {
		t.Errorf("wait = %+v, want no reset", c.Wait)
	}
	if p := workOfPlan(t, r.dir, r.short).Phase; p.Name != core.PhaseWorking || !strings.Contains(p.Message, "T-1 waits at the limit") {
		t.Errorf("phase = %+v", p)
	}
	mustBfc(t, r.dir, "crew", "resume")
	r.eventually("the end of T-1", func() bool { return r.crewmate("T-1").State == crewCompleted })
	r.open("T-2")
	r.wait()
	if got := taskStates(t, r.dir, r.id)["T-2"]; got != core.TaskCompleted {
		t.Errorf("T-2 is %s", got)
	}
}

// AC-8, AC-9: a stop takes a crewmate out of what waits, and so does giving its
// Task back.
func TestAStopAtTheLimit(t *testing.T) {
	t.Parallel()
	for name, stop := range map[string]func(r *crewRun) error{
		"crew stop": func(r *crewRun) error {
			_, err := bfcIn(r.t, r.dir, "crew", "stop", r.short+"/T-1")
			return err
		},
		"run stop": func(r *crewRun) error { _, err := bfcIn(r.t, r.dir, "run", "stop", r.short); return err },
		"x": func(r *crewRun) error {
			cmd := &cobra.Command{}
			cmd.SetContext(inPlace(r.t, r.dir))
			return stopOneTask(cmd, r.short, "T-1")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newCrewRun(t)
			r.firstTurns(refusal(t, "five_hour", time.Now().Add(time.Hour)))
			r.start()
			r.wait()
			if err := stop(r); err != nil {
				t.Fatal(err)
			}
			want, state := crewPaused, core.TaskPaused
			if name == "crew stop" {
				want, state = crewStopped, core.TaskClaimed
			}
			if c := r.crewmate("T-1"); c.State != want || c.Wait != nil || taskStates(t, r.dir, r.id)["T-1"] != state {
				t.Errorf("crewmate = %+v, want %s", c, want)
			}
			if isFile(runDirIn(t, r.dir).limitFile()) || inboxOf(t, r.dir).Limit != nil {
				t.Error("the limit stays although nothing waits")
			}
		})
	}
}

// AC-14: used up credits stop the crewmate with the message of Claude Code. It
// does not wait at the limit, and words start it.
func TestUsedUpCreditsStopACrewmate(t *testing.T) {
	t.Parallel()
	r := newWakeRun(t, "echo half > half.txt; "+refusal(t, "overage", time.Now().Add(time.Hour)), works)
	r.ran()
	c := r.crewmate("T-1")
	if c.State != crewStopped || c.StoppedBy == nil || *c.StoppedBy != "spend" || c.Wait != nil || c.LastReport == nil || !strings.Contains(*c.LastReport, refusalText) {
		t.Fatalf("crewmate = %+v", c)
	}
	if told := r.wake(); told != "" {
		t.Errorf("it woke the First mate:\n%s", told)
	}
	if st := statusOf(t, r.dir); st.Limit != nil || len(r.handoffs("T-1")) != 0 {
		t.Errorf("limit = %+v", st.Limit)
	}
	if out := mustBfc(t, r.dir, "crew", "resume"); !strings.Contains(out, "Nothing waits") {
		t.Errorf("resume: %s", out)
	}
	r.withRunner(func() { r.steer("T-1", "The credits are back.") })
	r.wait()
	if got := taskStates(t, r.dir, r.id)["T-1"]; got != core.TaskCompleted {
		t.Errorf("T-1 is %s", got)
	}
	if starts := r.starts("T-1"); len(starts) != 2 || !resumes(starts[1]) {
		t.Errorf("sessions = %+v", starts)
	}
}

// AC-8, AC-9, AC-11, AC-14: a question waits at the limit too, also one that is
// new, and the resume starts those that nobody stopped.
func TestAQuestionWaitsAtTheLimit(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, `if [ -f "$GATES/limit" ]; then `+refusal(t, "seven_day_opus", time.Time{})+`; else `+reportsAnswer+`; fi`)
	r.open("limit")
	one := r.spawn()
	q := r.becomes(one, crewQueued)
	if q.Wait == nil || q.Wait.Reason != "limit" || q.Wait.Reset != nil || len(q.Reports) != 0 {
		t.Errorf("at the limit = %+v", q)
	}
	var out steerJSON
	if err := json.Unmarshal([]byte(r.must("crew", "spawn", "--goal", "Why?", "--words", "Why?", "--json")), &out); err != nil {
		t.Fatal(err)
	}
	two := out.ID
	if out.State != steerWaiting || !strings.Contains(out.Message, resumeCommand) {
		t.Errorf("spawn at the limit = %+v", out)
	}
	lines := strings.Split(strings.TrimSpace(r.must("crew", "spawn", "--goal", "Why?", "--words", "Why?")), "\n")
	three := lines[len(lines)-1]
	if !store.IsCrewID(three) {
		t.Fatalf("spawn printed %q", lines)
	}
	for _, id := range []string{two, three} {
		if q := r.becomes(id, crewQueued); q.Wait == nil || q.Wait.Reason != "limit" {
			t.Errorf("%s = %+v", id, q)
		}
	}
	if out := r.steer(one, "And since when?"); out.State != steerWaiting || !strings.Contains(out.Message, resumeCommand) {
		t.Errorf("words = %+v", out)
	}
	r.must("crew", "stop", three)
	if n := len(invocations(t, r.argLog)); n != 1 {
		t.Errorf("%d sessions, want only the refused one", n)
	}
	if l := statusOf(t, r.dir).Limit; l == nil || !slices.Equal(l.Waiting, []string{one, two}) {
		t.Errorf("limit = %+v", l)
	}

	if err := os.Remove(filepath.Join(r.gates, "limit")); err != nil {
		t.Fatal(err)
	}
	r.must("crew", "resume")
	r.becomes(one, crewAnswered)
	r.becomes(two, crewAnswered)
	if q := r.show(three); q.State != crewStopped {
		t.Errorf("the stopped one is %s", q.State)
	}
	resumed := false
	for _, i := range invocations(t, r.argLog)[1:] {
		resumed = resumed || resumes(i) && strings.Contains(i.prompt, "And since when?")
	}
	if !resumed {
		t.Error("the refused one did not go on in its session with the words")
	}

	r.script(refusal(t, "overage", time.Time{}))
	four := r.spawn()
	if q := r.becomes(four, crewStopped); q.StoppedBy == nil || *q.StoppedBy != "spend" || !strings.Contains(q.Reports[0].Text, refusalText) {
		t.Errorf("without credits = %+v", q)
	}
}

// stepsRepo is a clone with a remote and an approved plan, whose Change review
// has a round with a fix session.
func stepsRepo(t *testing.T) (ana, short string) {
	t.Helper()
	ana, _, _ = twoClones(t)
	commit(t, ana)
	gitIn(t, ana, "push", "-q", "origin", "HEAD")
	short, _ = approvedTwoTasks(t, ana, "Payments")
	mustBfc(t, ana, "push")
	writeFile(t, filepath.Join(ana, ".beforecode", "config.yaml"),
		"version: 8\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\nclaude:\n  command: '"+fakeClaude(t)+"'\n  models: [sonnet, opus]\n")
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	return ana, short
}

// AC-10, AC-14: each step after the last Task waits in the same way: no round
// is stored, the changes of the fix session stay, and the plan ends in one pull
// request.
func TestTheStepsOfTheRunnerWaitAtTheLimit(t *testing.T) {
	t.Parallel()
	ana, short := stepsRepo(t)
	log := reviewSessions(t, blockAnswer, passAnswer)
	// Each step is refused while its file is there.
	gates := filepath.ToSlash(t.TempDir())
	refused, spent := refusal(t, "five_hour", time.Now().Add(time.Hour)), refusal(t, "overage", time.Time{})
	setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in
"You review the change"*) [ -f '`+gates+`/spent' ] && { `+spent+`; exit 0; }; [ -f '`+gates+`/review' ] && { `+refused+`; exit 0; };;
"A Change review"*) [ -f '`+gates+`/fix' ] && { echo begun > begun.txt; `+refused+`; exit 0; };;
"This session was interrupted before the Review"*) git add -A; git commit -qm "fix it"; exit 0;;
"Every Task of the plan"*) [ -f '`+gates+`/pr' ] && { `+refused+`; exit 0; };;
esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	steps := []string{"review", "fix", "pr"}
	for _, step := range append(steps, "spent") {
		writeFile(t, gates+"/"+step, "")
	}
	d := runDirIn(t, ana)

	// Without credits the step stops with the message; it does not wait.
	if out, err := bfcIn(t, ana, "run", short); err != nil || !strings.Contains(out, refusalText) {
		t.Fatalf("run without credits: %v\n%s", err, out)
	}
	if st, _ := d.readState(short); st.State != runStopped || isFile(d.limitFile()) {
		t.Errorf("state without credits = %+v", st)
	}
	if err := os.Remove(gates + "/spent"); err != nil {
		t.Fatal(err)
	}

	names := map[string]string{"review": core.StepChangeReview, "fix": core.StepChangeReview, "pr": core.StepPullRequest}
	rounds := map[string][]string{"review": nil, "fix": {"1:blocking"}, "pr": {"1:blocking", "2:pass"}}
	for _, step := range steps {
		if out, err := bfcIn(t, ana, "run", short); err != nil || !strings.Contains(out, resumeCommand) {
			t.Fatalf("%s: %v\n%s", step, err, out)
		}
		if st, _ := d.readState(short); st.State != runLimit {
			t.Errorf("%s: state = %+v", step, st)
		}
		if l := statusOf(t, ana).Limit; l == nil || !slices.Equal(l.Waiting, []string{short + "/" + names[step]}) {
			t.Errorf("%s: limit = %+v", step, l)
		}
		if p := workOfPlan(t, ana, short).Phase; p.Name != core.PhaseQueued || p.Command != resumeCommand {
			t.Errorf("%s: phase = %+v", step, p)
		}
		if got := verdictsOf(shownReviews(t, ana, short)); !slices.Equal(got, rounds[step]) {
			t.Errorf("%s: rounds = %q, want %q", step, got, rounds[step])
		}
		// Without a resume the step does not start.
		n := len(startsOf(t, log))
		if out, err := bfcIn(t, ana, "run", short); err != nil || len(startsOf(t, log)) != n {
			t.Errorf("%s: bfc run started a session: %v\n%s", step, err, out)
		}
		if err := os.Remove(gates + "/" + step); err != nil {
			t.Fatal(err)
		}
		resumeIn(t, ana)
	}
	if out, err := bfcIn(t, ana, "run", short); err != nil {
		t.Fatalf("the last run: %v\n%s", err, out)
	}
	if st, _ := d.readState(short); st.State != runFinished {
		t.Errorf("state = %+v", st)
	}
	if files := planFiles(t, ana, short+"-payments"); !slices.Contains(files, "begun.txt") {
		t.Errorf("the changes of the refused fix session are lost: %q", files)
	}
	fixes, prs := 0, 0
	for _, s := range startsOf(t, log) {
		if strings.HasPrefix(s.prompt, "This session was interrupted before the Review") {
			fixes++
			if i := slices.Index(s.opts, "--resume"); i < 0 || s.opts[i+1] != "at-limit" {
				t.Errorf("the fix session is not resumed: %q", s.opts)
			}
		}
		if strings.HasPrefix(s.prompt, "Every Task of the plan") {
			prs++
		}
	}
	if fixes != 1 || prs != 2 {
		t.Errorf("%d resumed fix sessions, want 1; %d for the pull request, want the refused one and one more", fixes, prs)
	}
}

// Only a person resumes, and what does not start waits as before.
func TestAResumeThatFails(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	r.firstTurns(refusal(t, "five_hour", time.Now().Add(time.Hour)))
	r.start()
	r.wait()
	setEnv(t, agentEnv, "1")
	refusedWith(t, r.dir, []string{"crew", "resume"}, "for people")
	setEnv(t, agentEnv, "")
	d := runDirIn(t, r.dir)
	before := d.readLimit()
	cmd := newRootCmd("dev")
	cmd.SetArgs([]string{"crew", "resume"})
	err := cmd.ExecuteContext(withPlace(context.Background(), place{dir: r.dir, env: envOf(t), configDir: noConfigDir, executable: filepath.Join(r.dir, "gone")}))
	if err == nil || !strings.Contains(err.Error(), "waits as before") {
		t.Errorf("resume without a process: %v", err)
	}
	if after := d.readLimit(); !after.Since.Equal(before.Since) || !after.Reset.Equal(*before.Reset) || !slices.Equal(after.Waiting, before.Waiting) || len(after.Waiting) != 1 {
		t.Errorf("the mark is %+v, was %+v", after, before)
	}
}

// Words that Claude Code writes itself after a refusal are no answer.
func TestLimitedIsOnlyARefusal(t *testing.T) {
	t.Parallel()
	if limited(nil) != nil || limited(agent.ErrMaxCost) != nil {
		t.Error("another end counts as a refusal")
	}
	err := fmt.Errorf("the reviewer: %w", &agent.LimitError{Cause: agent.ErrUsageLimit, Message: "x"})
	if limited(err) == nil {
		t.Error("a wrapped refusal is lost")
	}
}
