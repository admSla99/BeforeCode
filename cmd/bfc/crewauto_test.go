package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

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

// Plan bfc-qyk7 (#345): work that is interrupted while it tries again waits at
// the limit as before.

// begins makes every session of the fake Claude Code print text, which keeps its
// ID and is no answer yet, then more, and hang.
func begins(t *testing.T, more ...string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "begun.jsonl")
	writeFile(t, path, strings.Join(append([]string{`{"type":"assistant","message":{"content":[{"type":"text","text":"I look."}]},"session_id":"try-1"}`}, more...), "\n")+"\n")
	setEnv(t, "FAKECLAUDE_EXEC", "")
	setEnv(t, "FAKECLAUDE_FIXTURE", filepath.ToSlash(path))
	setEnv(t, "FAKECLAUDE_HANG", "1")
}

// interruptedOnce runs the runner on the plan and interrupts it once cond holds.
func interruptedOnce(t *testing.T, dir, short, what string, cond func() bool) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := goRunner(ctx, t, dir, short)
	eventually(t, what, cond)
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("the interrupted runner ended with %v", err)
	}
}

// waitsForResume checks that exactly this work waits for the developer, and
// that nothing of it tries.
func waitsForResume(t *testing.T, dir string, ids ...string) {
	t.Helper()
	if l := statusOf(t, dir).Limit; l == nil || !slices.Equal(l.Waiting, ids) {
		t.Errorf("bfc crew status has the limit %+v, want %q waiting", l, ids)
	}
	if l := inboxOf(t, dir).Limit; l == nil || !slices.Equal(l.Waiting, ids) {
		t.Errorf("the Inbox has the limit %+v, want %q waiting", l, ids)
	}
	if data, err := os.ReadFile(runDirIn(t, dir).limitFile()); err != nil || strings.Contains(string(data), `"trying"`) {
		t.Errorf("a try is noted: %v\n%s", err, data)
	}
}

// bfc-qyk7 AC-4, AC-5: only an interrupt keeps the work at the limit. Its try
// is over while the process still lives, and a try of another process stays.
func TestOnlyAnInterruptKeepsTheWorkAtTheLimit(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		cause error // nil: the context did not end
		keeps bool
	}{
		{"an interrupt", context.Canceled, true},
		{"a lost lock", errLockLost, true},
		{"bfc run stop", errStopped, false},
		{"bfc crew stop", errHalted, false},
		{"any other end", nil, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			d := runDir(t.TempDir())
			lock, _, err := d.acquire(os.Getpid(), staleAfter)
			if err != nil || lock == nil {
				t.Fatalf("no lock: %v", err)
			}
			t.Cleanup(lock.release)
			const one, other = "bfc-aaaa/T-1", "bfc-bbbb/T-1"
			deadTry(t, d, one, other)
			mark := func(id, token string) {
				t.Helper()
				if err := d.changeLimit(func(m *limitMark) bool {
					m.Trying = &roomEntry{ID: id, At: time.Now(), Token: token}
					return true
				}); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			if c.cause != nil {
				cancel(c.cause)
			}

			// Another process may try, also the same work after a lost lock.
			theirs := &implementWork{ctx: ctx, dir: d, token: "of another process"}
			mark(one, lock.token)
			if err := theirs.endTry(one); err != nil || !d.readLimit().tries(one) {
				t.Errorf("it ended the try of another process: %v, %+v", err, d.readLimit())
			}

			w := &implementWork{ctx: ctx, dir: d, token: lock.token}
			before := d.readLimit()
			if err := w.endTry(one); err != nil {
				t.Fatal(err)
			}
			m := d.readLimit()
			if m.Trying != nil || !m.waits(other) || m.waits(one) != c.keeps || !m.free(time.Now()) {
				t.Errorf("the mark = %+v", m)
			}
			if c.keeps && !m.Waiting[0].At.Equal(before.Waiting[0].At) {
				t.Errorf("it waits since %v, before since %v", m.Waiting[0].At, before.Waiting[0].At)
			}
		})
	}
}

// bfc-qyk7 AC-1: the try waits for room.
func TestATryThatWaitsForRoomIsInterrupted(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	d, one := runDirIn(t, r.dir), r.short+"/T-1"
	setRoom(t, func() (room.Reading, error) { return roomFor(0) })
	holdRoom(t, d)
	deadTry(t, d, one)
	mustBfc(t, r.dir, "config", "set", autoOn, "on")
	interruptedOnce(t, r.dir, r.short, "the try that waits for room", func() bool {
		return d.readLimit().tries(one) && slices.ContainsFunc(d.readRoom().Line, byID(one))
	})
	waitsForResume(t, r.dir, one)
	if out := resumeIn(t, r.dir); !slices.Equal(out.Resumed, []string{r.short}) || isFile(d.limitFile()) {
		t.Errorf("resumed %q, the mark is there: %v", out.Resumed, isFile(d.limitFile()))
	}
}

// bfc-qyk7 AC-2, AC-7: the session of the try runs and has no answer yet.
func TestATaskIsInterruptedDuringItsTry(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	r.independentTasks()
	works, fixture := mustTestEnv(t, "FAKECLAUDE_EXEC"), mustTestEnv(t, "FAKECLAUDE_FIXTURE")
	d, both := runDirIn(t, r.dir), []string{r.short + "/T-1", r.short + "/T-2"}
	deadTry(t, d, both[0], both[1])
	mustBfc(t, r.dir, "config", "set", autoOn, "on")
	begins(t)
	interruptedOnce(t, r.dir, r.short, "the session of T-1", func() bool {
		rec, _ := d.readRecord(r.short, "T-1")
		return rec.Session == "try-1"
	})
	waitsForResume(t, r.dir, both...)
	if got := taskStates(t, r.dir, r.id); got["T-1"] != core.TaskClaimed {
		t.Errorf("states = %v", got)
	}
	if log := readFile(t, filepath.Join(d.plan(r.short), "T-1.log")); !strings.Contains(log, "T-1 is interrupted") || !strings.Contains(log, resumeCommand) {
		t.Errorf("the line of the interrupt does not name %s:\n%s", resumeCommand, log)
	}

	if out := resumeIn(t, r.dir); !slices.Equal(out.Resumed, []string{r.short}) || isFile(d.limitFile()) {
		t.Errorf("resumed %q, the mark is there: %v", out.Resumed, isFile(d.limitFile()))
	}
	setEnv(t, "FAKECLAUDE_EXEC", works)
	setEnv(t, "FAKECLAUDE_FIXTURE", fixture)
	setEnv(t, "FAKECLAUDE_HANG", "")
	r.start()
	r.wait()
	starts := r.starts("T-1")
	if len(starts) != 2 || !resumes(starts[1]) || !slices.Contains(starts[1].opts, "try-1") {
		t.Errorf("T-1 did not go on in its session: %+v", starts)
	}
	if got := taskStates(t, r.dir, r.id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Errorf("states = %v", got)
	}
}

// bfc-qyk7 AC-6, AC-7: after the first answer of the try the limit is over, and
// the line of the interrupt is that of any run.
func TestAnInterruptAfterTheAnswerLeavesNoLimit(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	d := runDirIn(t, r.dir)
	deadTry(t, d, r.short+"/T-1")
	mustBfc(t, r.dir, "config", "set", autoOn, "on")
	begins(t, `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"toolu_1","name":"Read","input":{"file_path":"a.txt"}}]},"session_id":"try-1"}`)
	interruptedOnce(t, r.dir, r.short, "the first answer", func() bool { return !isFile(d.limitFile()) })
	if isFile(d.limitFile()) || statusOf(t, r.dir).Limit != nil || inboxOf(t, r.dir).Limit != nil {
		t.Errorf("something waits after the answer: %+v", d.readLimit())
	}
	if log := readFile(t, filepath.Join(d.plan(r.short), "T-1.log")); !strings.Contains(log, "T-1 is interrupted; `bfc run "+r.short+"` continues it in the same worktree.") || strings.Contains(log, resumeCommand) {
		t.Errorf("the line of the interrupt changed:\n%s", log)
	}
}

// bfc-qyk7 AC-5: a stop on purpose takes the work that tries out of the mark,
// and what else waits stays.
func TestAStopEndsTheTry(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		stop func(cmd *cobra.Command, short string) error
	}{
		{"the plan", runStop},
		{"the Task", func(cmd *cobra.Command, short string) error { return stopOneTask(cmd, short, "T-1") }},
		{"the crewmate", func(cmd *cobra.Command, short string) error {
			cmd.SetArgs([]string{"crew", "stop", short + "/T-1"})
			return cmd.Execute()
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newCrewRun(t)
			d, other := runDirIn(t, r.dir), "bfc-aaaa/T-1"
			deadTry(t, d, r.short+"/T-1", other)
			mustBfc(t, r.dir, "config", "set", autoOn, "on")
			begins(t)
			r.start()
			r.eventually("the session of T-1", func() bool {
				rec, _ := d.readRecord(r.short, "T-1")
				return rec.Session == "try-1"
			})
			cmd := newRootCmd("dev")
			cmd.SetContext(inPlace(t, r.dir))
			cmd.SetOut(io.Discard)
			if err := c.stop(cmd, r.short); err != nil {
				t.Fatal(err)
			}
			r.wait()
			if m := d.readLimit(); len(m.Waiting) != 1 || m.Waiting[0].ID != other || m.Trying != nil {
				t.Errorf("the mark after the stop = %+v", m)
			}
		})
	}
}

// bfc-qyk7 AC-3: the steps of the runner. An interrupted Change review stores no
// round.
func TestAStepIsInterruptedDuringItsTry(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		step string
		// before is the case of the session in which the limit is reached, hangs
		// that of the step.
		before, hangs string
		rounds        []string
	}{
		{core.StepChangeReview, `*:*T-2)`, `"You review the change"*)`, nil},
		{core.StepPullRequest, `"You review the change"*)`, `"Every Task of the plan"*)`, []string{"1:pass"}},
	} {
		t.Run(c.step, func(t *testing.T) {
			t.Parallel()
			ana, short := stepsRepo(t)
			reviewSessions(t, passAnswer)
			d, id := runDirIn(t, ana), short+"/"+c.step
			tmp := filepath.ToSlash(t.TempDir())
			var m limitMark
			m.refuse("bfc-aaaa/T-1", time.Time{}, time.Now().UTC().Add(-time.Hour))
			if err := writeJSON(tmp+"/limit.json", m); err != nil {
				t.Fatal(err)
			}
			setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT:$PWD" in
`+c.before+` [ -f '`+tmp+`/limit.json' ] && mv '`+tmp+`/limit.json' '`+filepath.ToSlash(d.limitFile())+`';;
`+c.hangs+` touch '`+tmp+`/began'; until [ -f '`+tmp+`/gate' ]; do sleep 0.05; done;;
esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
			mustBfc(t, ana, "config", "set", autoOn, "on")
			interruptedOnce(t, ana, short, "the session of "+id, func() bool { return isFile(tmp + "/began") })
			writeFile(t, tmp+"/gate", "")
			waitsForResume(t, ana, id)
			if got := verdictsOf(shownReviews(t, ana, short)); !slices.Equal(got, c.rounds) {
				t.Errorf("rounds = %q, want %q", got, c.rounds)
			}

			if out := resumeIn(t, ana); !slices.Contains(out.Resumed, short) || isFile(d.limitFile()) {
				t.Errorf("resumed %q, the mark is there: %v", out.Resumed, isFile(d.limitFile()))
			}
			if out, err := bfcIn(t, ana, "run", short); err != nil {
				t.Fatalf("the last run: %v\n%s", err, out)
			}
			if st, _ := d.readState(short); st.State != runFinished {
				t.Errorf("state = %+v", st)
			}
			if got := verdictsOf(shownReviews(t, ana, short)); !slices.Equal(got, []string{"1:pass"}) {
				t.Errorf("rounds at the end = %q", got)
			}
		})
	}
}

// bfc-qyk7 AC-3, AC-7: a question, also what it says without a limit.
func TestAQuestionIsInterruptedDuringItsTry(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, refusal(t, "seven_day", time.Time{}))
	fixture := mustTestEnv(t, "FAKECLAUDE_FIXTURE")
	one := r.spawn()
	d := r.runDir()
	eventually(t, one, func() bool {
		_, alive, _ := d.questionRun(one).readLock(staleAfter)
		return !alive && r.show(one).State == crewQueued
	})
	// interrupted works on it in this process and returns what that printed.
	interrupted := func() string {
		t.Helper()
		rec, _ := d.readQuestion(one)
		rec.Session = ""
		if err := d.writeRecord(questionDir, one, rec); err != nil {
			t.Fatal(err)
		}
		begins(t)
		var out strings.Builder
		cmd := &cobra.Command{}
		cmd.SetContext(inPlace(t, r.dir))
		cmd.SetOut(&out)
		ctx, cancel := context.WithCancel(cmd.Context())
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- workQuestion(ctx, cmd, one) }()
		eventually(t, "the session of "+one, func() bool {
			rec, _ := d.readQuestion(one)
			return rec.Session == "try-1"
		})
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("the interrupted process ended with %v", err)
		}
		return out.String()
	}

	if err := os.Remove(d.limitFile()); err != nil {
		t.Fatal(err)
	}
	if out := interrupted(); !strings.Contains(out, one+" is interrupted; words start it again.") || strings.Contains(out, resumeCommand) {
		t.Errorf("without a limit it says:\n%s", out)
	}

	// No process takes it up when auto resume is turned on this way.
	writeFile(t, personalFile(r.dir), "roles:\n  crewmate:\n    auto_resume: on\n")
	deadTry(t, d, one)
	if out := interrupted(); !strings.Contains(out, one+" is interrupted") || !strings.Contains(out, resumeCommand) {
		t.Errorf("the line of the interrupt does not name %s:\n%s", resumeCommand, out)
	}
	waitsForResume(t, r.dir, one)

	setEnv(t, "FAKECLAUDE_FIXTURE", fixture)
	setEnv(t, "FAKECLAUDE_HANG", "")
	r.script(reportsAnswer)
	if out := r.must("crew", "resume"); !strings.Contains(out, "resumed "+one) || isFile(d.limitFile()) {
		t.Errorf("bfc crew resume says %q, the mark is there: %v", out, isFile(d.limitFile()))
	}
	r.becomes(one, crewAnswered)
}

// bfc-qyk7 AC-5: a try that fails by itself is no interrupt, although the context
// of its Task is cancelled then too.
func TestAFailedSessionEndsTheTry(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	d, other := runDirIn(t, r.dir), "bfc-aaaa/T-1"
	deadTry(t, d, r.short+"/T-1", other)
	mustBfc(t, r.dir, "config", "set", autoOn, "on")
	setEnv(t, "FAKECLAUDE_EXEC", "exit 1")
	r.start()
	r.eventually("the end of the run", func() bool { st, _ := d.readState(r.short); return st.State == runFailed })
	<-r.ended
	if m := d.readLimit(); len(m.Waiting) != 1 || m.Waiting[0].ID != other || m.Trying != nil {
		t.Errorf("the mark after the failed session = %+v", m)
	}
}

// bfc-qyk7 AC-4: the try of a Task that waits for room is over while a session
// of the interrupted run still ends.
func TestAnInterruptedTryIsOverBeforeTheSessionsEnd(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	r.independentTasks()
	d, two := runDirIn(t, r.dir), r.short+"/T-2"
	mustBfc(t, r.dir, "config", "set", autoOn, "on")
	setRoom(t, func() (room.Reading, error) { return roomFor(0) })
	begins(t)
	setEnv(t, "FAKECLAUDE_HANG", "deaf") // it ends only by the kill after 5 seconds
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := goRunner(ctx, t, r.dir, r.short)
	eventually(t, "T-1 at work and T-2 in the line", func() bool {
		rec, _ := d.readRecord(r.short, "T-1")
		return rec.Session == "try-1" && slices.ContainsFunc(d.readRoom().Line, byID(two))
	})
	deadTry(t, d, two)
	// Words make the runner look at its Tasks again.
	if err := os.WriteFile(d.wake(r.short, "T-2"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the try of T-2", func() bool { return d.readLimit().tries(two) })
	cancel()
	eventually(t, "the end of the try", func() bool { return d.readLimit().Trying == nil })
	select {
	case err := <-done:
		t.Fatalf("the try ended only with the process: %v", err)
	default:
	}
	if !d.readLimit().waits(two) {
		t.Error("T-2 does not wait any more")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("the interrupted runner ended with %v", err)
	}
}

// writerFunc is a function that gets what is written.
type writerFunc func(p []byte)

func (f writerFunc) Write(p []byte) (int, error) { f(p); return len(p), nil }

// bfc-qyk7 AC-1: an interrupt while the runner looks at its Tasks, so that it
// cannot see that T-3 may start, takes nothing out of the mark.
func TestAnInterruptWhileTheRunnerLooksAtItsTasks(t *testing.T) {
	t.Parallel()
	r := newCrewRun(t)
	doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,\n  behind the setting.", "- T-2: Wire the flag.\n  after: none\n- T-3: Combine.\n  after: T-1", 1)
	writeRef(t, r.dir, "three Tasks", map[string][]byte{core.PlanDir(r.id) + "/plan.md": []byte(doc)})
	as(t, r.dir, janaP)
	mustBfc(t, r.dir, "approve", r.short)
	as(t, r.dir, adaP)
	mustBfc(t, r.dir, "claim", r.short, "T-1")
	mustBfc(t, r.dir, "handoff", r.short, "T-1", "--done", "--no-checks", "none here", "-m", "Done.")
	d, both := runDirIn(t, r.dir), []string{r.short + "/T-2", r.short + "/T-3"}
	setRoom(t, func() (room.Reading, error) { return roomFor(0) })
	holdRoom(t, d)
	deadTry(t, d, both[0], both[1])
	mustBfc(t, r.dir, "config", "set", autoOn, "on")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cut := false
	out := writerFunc(func(p []byte) {
		if strings.Contains(string(p), "T-2 "+waitsForRoom) {
			cut = true
			cancel() // T-3 comes after T-2 in the same pass
		}
	})
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, r.dir))
	if err := runRunner(ctx, cmd, d, r.short, out); !errors.Is(err, context.Canceled) || !cut {
		t.Errorf("the interrupted runner ended with %v, interrupted as T-2 waited: %v", err, cut)
	}
	waitsForResume(t, r.dir, both...)
}
