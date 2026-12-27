package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/room"
)

// Plan bfc-8dfc T-4: with crewmate.auto_resume on, what waits at the limit of
// the subscription goes on by itself.

// refusalIn is refusal with a reset the seconds after the turn, for
// a test that waits for the reset.
func refusalIn(t *testing.T, kind, seconds string) string {
	t.Helper()
	made := filepath.ToSlash(filepath.Join(t.TempDir(), "made"))
	form := refusal(t, kind, time.Unix(4242424242, 0))
	path := strings.TrimSuffix(strings.TrimPrefix(form, "echo 'fixture="), "'")
	return `sed "s/4242424242/$(($(date +%s)+` + seconds + `))/" '` + path + `' > '` + made + `' && echo 'fixture=` + made + `'`
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(crewTestWait); !cond(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%s did not get there", what)
		}
	}
}

const autoOn = "crewmate.auto_resume"

// AC-12: when the next try is, and that it is one at a time.
func TestOneTriesAtATime(t *testing.T) {
	t.Parallel()
	now := time.Now()
	reset := now.Add(time.Hour)
	var m limitMark
	m.refuse("a", time.Time{}, now)
	if got := m.next().Sub(now); got != 30*time.Minute {
		t.Errorf("without a reset the next try is after %v", got)
	}
	m.refuse("b", time.Time{}, now.Add(20*time.Minute))
	if got := m.next().Sub(now); got != 50*time.Minute {
		t.Errorf("after a second refusal the next try is after %v", got)
	}
	m.refuse("a", reset, now)
	if !m.next().Equal(reset) || m.free(reset.Add(-time.Second)) || !m.free(reset) {
		t.Errorf("a known reset does not count: next %v", m.next())
	}
	m.Trying = &roomEntry{ID: "a"}
	if m.free(reset) {
		t.Error("a second one may try")
	}
	// Also what is new waits for the answer, although the reset is over.
	if later := reset.Add(time.Minute); m.holds("a", true, later) || !m.holds("b", true, later) || !m.holds("new", true, later) || m.holds("new", false, later) {
		t.Error("the one that tries is held, or another one is not")
	}
	m.refuse("b", time.Time{}, reset)
	if m.Trying == nil {
		t.Error("the refusal of another one ended the try")
	}
	m.refuse("a", time.Time{}, reset)
	if m.Trying != nil || !m.next().Equal(reset.Add(30*time.Minute)) {
		t.Errorf("after the refused try: %+v", m)
	}
}

// AC-12, AC-15: after the reset one crewmate tries. The other starts once it
// got an answer. Nothing of it waits for the developer.
func TestAutoResumeStartsAllAfterOneAnswer(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t, "T-1")
	r.independentTasks()
	mustBfc(t, r.dir, "config", "set", autoOn, "on")
	d := runDirIn(t, r.dir)
	reset := time.Now().Add(6 * time.Second)
	if err := d.changeLimit(func(m *limitMark) bool {
		m.refuse(r.short+"/T-1", reset, time.Now())
		m.add(r.short+"/T-2", time.Now())
		return true
	}); err != nil {
		t.Fatal(err)
	}
	r.start()
	r.eventually("the runner", func() bool { l := statusOf(t, r.dir).Limit; return l != nil && l.AutoResume })
	if l := statusOf(t, r.dir).Limit; l == nil || !l.AutoResume || l.Next == nil || !l.Next.Equal(*l.Reset) || len(l.Waiting) != 2 {
		t.Errorf("limit = %+v", l)
	}
	if in := inboxOf(t, r.dir); in.Limit != nil {
		t.Errorf("the limit is in the Inbox: %+v", in.Limit)
	}
	if p := workOfPlan(t, r.dir, r.short).Phase; p.Name != core.PhaseQueued || p.Command != "" || len(p.WaitsOn) != 0 || !strings.Contains(p.Message, "goes on by itself") {
		t.Errorf("phase = %+v", p)
	}
	r.began("T-1")
	if time.Now().Before(reset) {
		t.Error("it tried before the reset")
	}
	time.Sleep(5 * stopPoll)
	if n := len(r.starts("T-2")); n != 0 {
		t.Errorf("%d sessions of T-2 before T-1 has an answer", n)
	}
	if l := statusOf(t, r.dir).Limit; l == nil || !slices.Equal(l.Waiting, []string{r.short + "/T-2"}) || l.Next != nil || r.crewmate("T-1").State != crewWorking {
		t.Errorf("during the try: limit = %+v, T-1 %+v", l, r.crewmate("T-1"))
	}
	r.open("T-1")
	r.wait()
	if got := taskStates(t, r.dir, r.id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Errorf("states = %v", got)
	}
	if isFile(d.limitFile()) {
		t.Error("the mark stays after the answer")
	}
}

// AC-12: a refused try waits again, for 30 minutes without a reset. When the
// developer turns auto resume off, the work waits for them.
func TestARefusedTryWaitsAgain(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	r.firstTurns(refusalIn(t, "five_hour", "2"), refusal(t, "five_hour", time.Time{}))
	mustBfc(t, r.dir, "config", "set", autoOn, "on")
	r.start()
	r.eventually("the second refusal", func() bool {
		l := runDirIn(t, r.dir).readLimit()
		return isFile(r.argsLog) && len(r.starts("T-1")) == 2 && l.Reset == nil && l.Trying == nil
	})
	l := statusOf(t, r.dir).Limit
	if l == nil || l.Next == nil || time.Until(*l.Next) < 28*time.Minute || time.Until(*l.Next) > 31*time.Minute {
		t.Fatalf("limit = %+v", l)
	}
	time.Sleep(5 * stopPoll)
	if n := len(r.starts("T-1")); n != 2 {
		t.Errorf("%d sessions before the next try", n)
	}
	mustBfc(t, r.dir, "config", "unset", autoOn)
	r.wait()
	if st, _ := runDirIn(t, r.dir).readState(r.short); st.State != runLimit || !strings.Contains(st.Message, resumeCommand) {
		t.Errorf("state = %+v", st)
	}
	if in := inboxOf(t, r.dir); in.Limit == nil || r.crewmate("T-1").Wait == nil {
		t.Error("without auto resume the limit is not in the Inbox")
	}
	// On again, but no process waits: that is the developer's to resume.
	writeFile(t, personalFile(r.dir), "roles:\n  crewmate:\n    auto_resume: on\n")
	if in := inboxOf(t, r.dir); in.Limit == nil {
		t.Error("nobody is told of work that no process takes up")
	}
}

// AC-12: turned on while a question waits, it counts for that one too; a new
// one waits for the answer of the first.
func TestAutoResumeTakesUpAQuestionThatWaits(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, `if [ -f "$GATES/limit" ]; then rm "$GATES/limit"; `+refusalIn(t, "five_hour", "4")+`; else `+reportsAnswer+`; fi`)
	r.open("limit")
	one := r.spawn()
	r.becomes(one, crewQueued)
	eventually(t, one, func() bool {
		_, alive, _ := r.runDir().questionRun(one).readLock(staleAfter)
		return !alive && r.show(one).State == crewQueued
	})
	if out := r.must("config", "set", autoOn, "on"); !strings.Contains(out, one+" goes on by itself") {
		t.Errorf("config set says %q", out)
	}
	lines := strings.Fields(r.must("crew", "spawn", "--goal", "Why?", "--words", "Why?"))
	two := lines[len(lines)-1]
	if q := r.becomes(two, crewQueued); q.Wait == nil || q.Wait.Reason != "limit" {
		t.Errorf("a new one = %+v", q)
	}
	r.becomes(one, crewAnswered)
	r.becomes(two, crewAnswered)
	if isFile(r.runDir().limitFile()) {
		t.Error("the mark stays")
	}
}

// AC-10, AC-12: the steps of the runner go on by themselves in the same run.
func TestTheStepsGoOnByThemselves(t *testing.T) {
	t.Parallel()
	ana, short := stepsRepo(t)
	log := reviewSessions(t, blockAnswer, passAnswer)
	gates := filepath.ToSlash(t.TempDir())
	refused := refusalIn(t, "five_hour", "2")
	setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in
"You review the change"*) [ -f '`+gates+`/review' ] && { rm '`+gates+`/review'; `+refused+`; exit 0; };;
"A Change review"*) echo begun > begun.txt; `+refused+`; exit 0;;
"This session was interrupted before the Review"*) git add -A; git commit -qm "fix it"; exit 0;;
"Every Task of the plan"*) [ -f '`+gates+`/pr' ] && { rm '`+gates+`/pr'; `+refused+`; exit 0; };;
esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	writeFile(t, gates+"/review", "")
	writeFile(t, gates+"/pr", "")
	mustBfc(t, ana, "config", "set", autoOn, "on")
	if out, err := bfcIn(t, ana, "run", short); err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	if st, _ := runDirIn(t, ana).readState(short); st.State != runFinished {
		t.Errorf("state = %+v", st)
	}
	if got := verdictsOf(shownReviews(t, ana, short)); !slices.Equal(got, []string{"1:blocking", "2:pass"}) {
		t.Errorf("rounds = %q", got)
	}
	if files := planFiles(t, ana, short+"-payments"); !slices.Contains(files, "begun.txt") {
		t.Errorf("the changes of the refused fix session are lost: %q", files)
	}
	prs := 0
	for _, s := range startsOf(t, log) {
		if strings.HasPrefix(s.prompt, "Every Task of the plan") {
			prs++
		}
	}
	if prs != 2 || isFile(runDirIn(t, ana).limitFile()) {
		t.Errorf("%d sessions for the pull request, want the refused one and one more", prs)
	}
}

// AC-13: the First mate resumes only with whole sentences of the message that
// its turn answers. No agent turns on auto resume.
func TestTheFirstMateResumesOnlyInTheDevelopersWords(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, `if [ -f "$GATES/limit" ]; then `+refusal(t, "seven_day", time.Time{})+`; else `+reportsAnswer+`; fi`)
	r.open("limit")
	one := r.spawn()
	r.becomes(one, crewQueued)
	eventually(t, one, func() bool { return isFile(r.runDir().limitFile()) })
	log := `>> "$GATES/said" 2>&1 || true`
	for _, c := range []struct{ mate, message, want string }{
		{"$BFC crew resume", "Go on with the work.", "--words is missing"},
		{"$BFC crew resume --words 'Go on'", "Go on with the work.", "whole sentences"},
		{"$BFC crew resume --words 'Go on with the work.'", "What is new?", "in the message of this turn"},
		{"$BFC config set crewmate.auto_resume on", "Turn on auto resume.", "for people"},
	} {
		r.firstmate(c.mate+" "+log, "true")
		r.must("firstmate", "-m", c.message)
		if got := readFile(t, filepath.Join(r.gates, "said")); !strings.Contains(got, c.want) || !isFile(r.runDir().limitFile()) {
			t.Errorf("%s after %q: want an error with %q:\n%s", c.mate, c.message, c.want, got)
		}
	}
	if err := os.Remove(filepath.Join(r.gates, "limit")); err != nil {
		t.Fatal(err)
	}
	r.firstmate("$BFC crew resume --words 'Go on with the work.' "+log, reportsAnswer)
	r.must("firstmate", "-m", "Morning. Go on with the work.")
	r.becomes(one, crewAnswered)

	mayRun(t, r.dir, map[string]string{
		`bfc crew resume --words "Go on."`:       "",
		"bfc config set crewmate.auto_resume on": "is not one of its commands",
	})
}

// AC-10: a run that is interrupted while a step waits with auto resume loses
// nothing: after a resume the fix session goes on with its changes, and the plan
// ends in one pull request.
func TestAStepIsInterruptedWhileItWaits(t *testing.T) {
	t.Parallel()
	ana, short := stepsRepo(t)
	log := reviewSessions(t, blockAnswer, passAnswer)
	gates := filepath.ToSlash(t.TempDir())
	refused := refusal(t, "five_hour", time.Now().Add(time.Hour))
	setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in
"You review the change"*) [ -f '`+gates+`/review' ] && { `+refused+`; exit 0; };;
"A Change review"*) echo begun > begun.txt; `+refused+`; exit 0;;
"This session was interrupted before the Review"*) git add -A; git commit -qm "fix it"; exit 0;;
"Every Task of the plan"*) [ -f '`+gates+`/pr' ] && { `+refused+`; exit 0; };;
esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	mustBfc(t, ana, "config", "set", autoOn, "on")
	d := runDirIn(t, ana)
	for _, gate := range []string{"review", "pr"} {
		writeFile(t, gates+"/"+gate, "")
	}
	for _, step := range []string{"review", "fix", "pr"} {
		ctx, cancel := context.WithCancel(context.Background())
		done := goRunner(ctx, t, ana, short)
		eventually(t, step+" at the limit", func() bool { l := statusOf(t, ana).Limit; return l != nil && l.AutoResume && l.Next != nil })
		time.Sleep(3 * stopPoll)
		cancel()
		if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
		_ = os.Remove(gates + "/" + step)
		resumeIn(t, ana)
	}
	if out, err := bfcIn(t, ana, "run", short); err != nil {
		t.Fatalf("the last run: %v\n%s", err, out)
	}
	if st, _ := d.readState(short); st.State != runFinished {
		t.Errorf("state = %+v", st)
	}
	if got := verdictsOf(shownReviews(t, ana, short)); !slices.Equal(got, []string{"1:blocking", "2:pass"}) {
		t.Errorf("rounds = %q", got)
	}
	if files := planFiles(t, ana, short+"-payments"); !slices.Contains(files, "begun.txt") {
		t.Errorf("the changes of the refused fix session are lost: %q", files)
	}
	prs := 0
	for _, s := range startsOf(t, log) {
		if strings.HasPrefix(s.prompt, "Every Task of the plan") {
			prs++
		}
	}
	if prs != 2 {
		t.Errorf("%d sessions for the pull request, want the refused one and one more", prs)
	}
}

// AC-10: the same for a fix session that waits before it began, because another
// Crewmate reached the limit during the review.
func TestAFixIsInterruptedBeforeItBegins(t *testing.T) {
	t.Parallel()
	ana, short := stepsRepo(t)
	reviewSessions(t, blockAnswer, passAnswer)
	d := runDirIn(t, ana)
	mark := filepath.Join(t.TempDir(), "limit.json")
	var m limitMark
	m.refuse("bfc-aaaa/T-1", time.Now().Add(time.Hour), time.Now())
	if err := writeJSON(mark, m); err != nil {
		t.Fatal(err)
	}
	setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in
"You review the change"*) [ -f '`+filepath.ToSlash(mark)+`' ] && mv '`+filepath.ToSlash(mark)+`' '`+filepath.ToSlash(d.limitFile())+`';;
"A Change review"*) echo fixed > fixed.txt; git add -A; git commit -qm "fix it"; exit 0;;
esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	mustBfc(t, ana, "config", "set", autoOn, "on")
	ctx, cancel := context.WithCancel(context.Background())
	done := goRunner(ctx, t, ana, short)
	eventually(t, "the fix session at the limit", func() bool { return d.readLimit().waits(short + "/" + core.StepChangeReview) })
	cancel()
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	if err := os.Remove(d.limitFile()); err != nil {
		t.Fatal(err)
	}
	if out, err := bfcIn(t, ana, "run", short); err != nil {
		t.Fatalf("the last run: %v\n%s", err, out)
	}
	if got := verdictsOf(shownReviews(t, ana, short)); !slices.Equal(got, []string{"1:blocking", "2:pass"}) {
		t.Errorf("rounds = %q", got)
	}
	if files := planFiles(t, ana, short+"-payments"); !slices.Contains(files, "fixed.txt") {
		t.Errorf("the fix session did not run: %q", files)
	}
}

// deadTry leaves a mark whose reset is over and whose try has no process.
func deadTry(t *testing.T, d runDir, id string, others ...string) {
	t.Helper()
	if err := d.changeLimit(func(m *limitMark) bool {
		at := time.Now().UTC().Add(-time.Hour)
		m.refuse(id, at.Add(time.Minute), at)
		for _, other := range others {
			m.add(other, at)
		}
		m.Trying = &roomEntry{ID: id, At: at, Token: "gone"}
		return true
	}); err != nil {
		t.Fatal(err)
	}
}

// AC-11, AC-12, AC-15: a try whose process died is none. Its Crewmate waits like the
// rest: for the developer, or with auto resume for its turn.
func TestATryEndsWithItsProcess(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t, "T-1", "T-2")
	r.independentTasks()
	d := runDirIn(t, r.dir)
	both := []string{r.short + "/T-1", r.short + "/T-2"}
	deadTry(t, d, both[0], both[1])
	if in := inboxOf(t, r.dir); in.Limit == nil || !slices.Equal(in.Limit.Waiting, both) {
		t.Errorf("the Inbox has %+v", in.Limit)
	}
	if out, err := bfcIn(t, r.dir, "run", r.short); err != nil || !strings.Contains(out, resumeCommand) || isFile(r.argsLog) {
		t.Errorf("bfc run started it without a resume: %v\n%s", err, out)
	}

	deadTry(t, d, both[0], both[1])
	mustBfc(t, r.dir, "config", "set", autoOn, "on")
	r.start()
	r.eventually("the first session", func() bool { return isFile(r.argsLog) })
	time.Sleep(5 * stopPoll)
	if n := len(r.starts("T-1")) + len(r.starts("T-2")); n != 1 {
		t.Errorf("%d try at once", n)
	}
	r.open("T-1")
	r.open("T-2")
	r.wait()
	if got := taskStates(t, r.dir, r.id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Errorf("states = %v", got)
	}
}

// AC-12: the same for a question.
func TestAQuestionGoesOnAfterItsTryDied(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, `if [ -f "$GATES/limit" ]; then `+refusal(t, "seven_day", time.Time{})+`; else `+reportsAnswer+`; fi`)
	r.open("limit")
	one := r.spawn()
	eventually(t, one, func() bool {
		_, alive, _ := r.runDir().questionRun(one).readLock(staleAfter)
		return !alive && r.show(one).State == crewQueued
	})
	if err := os.Remove(filepath.Join(r.gates, "limit")); err != nil {
		t.Fatal(err)
	}
	deadTry(t, r.runDir(), one)
	r.must("config", "set", autoOn, "on")
	r.becomes(one, crewAnswered)
}

// AC-12: a try of the pull request step whose push fails is over, so that what
// else waits tries next.
func TestAFailedPushEndsTheTry(t *testing.T) {
	t.Parallel()
	ana, short := stepsRepo(t)
	log := reviewSessions(t, passAnswer)
	d := runDirIn(t, ana)
	mark, other := filepath.Join(t.TempDir(), "limit.json"), "bfc-aaaa/T-1"
	var m limitMark
	m.refuse(other, time.Time{}, time.Now().UTC().Add(-time.Hour))
	if err := writeJSON(mark, m); err != nil {
		t.Fatal(err)
	}
	setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in
"You review the change"*) mv '`+filepath.ToSlash(mark)+`' '`+filepath.ToSlash(d.limitFile())+`';;
esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	hook := filepath.Join(gitIn(t, ana, "remote", "get-url", "origin"), "hooks", "update")
	writeFile(t, hook, "#!/bin/sh\ncase \"$1\" in refs/heads/*) exit 1;; esac\n")
	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}
	mustBfc(t, ana, "config", "set", autoOn, "on")
	if out, err := bfcIn(t, ana, "run", short); err == nil || !strings.Contains(out+err.Error(), "pushing") {
		t.Fatalf("run: %v\n%s", err, out)
	}
	if m := d.readLimit(); len(m.Waiting) != 1 || m.Waiting[0].ID != other {
		t.Errorf("the mark after the failed push = %+v", m)
	}
	for _, s := range startsOf(t, log) {
		if strings.HasPrefix(s.prompt, "Every Task of the plan") {
			t.Error("a session for the pull request ran")
		}
	}
}

// AC-12: the same for a Task that tries and waits for room when its plan is
// closed: no session of it ever ends.
func TestAClosedPlanEndsTheTry(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	d := runDirIn(t, r.dir)
	setRoom(t, func() (room.Reading, error) { return roomFor(0) })
	release := holdRoom(t, d)
	one, other := r.short+"/T-1", "bfc-aaaa/T-1"
	if err := d.changeLimit(func(m *limitMark) bool {
		at := time.Now().UTC().Add(-time.Hour)
		m.refuse(one, time.Time{}, at)
		m.add(other, at)
		return true
	}); err != nil {
		t.Fatal(err)
	}
	mustBfc(t, r.dir, "config", "set", autoOn, "on")
	r.start()
	r.eventually("the try that waits for room", func() bool {
		return d.readLimit().tries(one) && slices.ContainsFunc(d.readRoom().Line, byID(one))
	})
	mustBfc(t, r.dir, "close", r.short, "-m", "Not needed.")
	release()
	r.wait()
	if m := d.readLimit(); len(m.Waiting) != 1 || m.Waiting[0].ID != other || isFile(r.argsLog) {
		t.Errorf("the mark after the plan was closed = %+v", m)
	}
}
