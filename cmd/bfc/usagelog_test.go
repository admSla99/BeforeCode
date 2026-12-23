package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// usageFile is the usage log of the clone dir.
func usageFile(dir string) string {
	return filepath.Join(dir, ".git", "beforecode", "usage.jsonl")
}

// loggedUsage returns the lines of the usage log of the clone dir.
func loggedUsage(t *testing.T, dir string) []usageLine {
	t.Helper()
	data, err := os.ReadFile(usageFile(dir))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []usageLine
	for _, l := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		var u usageLine
		if err := json.Unmarshal([]byte(l), &u); err != nil {
			t.Fatalf("usage log line %q: %v", l, err)
		}
		out = append(out, u)
	}
	return out
}

// loggedWork is each line as role plan/task.
func loggedWork(lines []usageLine) []string {
	var out []string
	for _, l := range lines {
		out = append(out, strings.TrimSuffix(l.Role+" "+l.Plan+"/"+l.Task, "/"))
	}
	return out
}

// helloUsage is what hello.jsonl reports.
var helloUsage = usageModel{Model: "claude-opus-5-5", Input: 2, CacheRead: 26774, CacheWrite: 11183, Output: 4, CostUSD: 0.0949068}

// bfc-h5m2 AC-4, AC-6: every session that bfc starts appends one line with
// its role, plan, Task and usage to the log of the clone, also from a
// worktree, and nothing that the developer or the agent wrote.
func TestEverySessionAppendsItsUsage(t *testing.T) {
	t.Parallel()
	check := func(t *testing.T, dir string, want ...string) {
		t.Helper()
		lines := loggedUsage(t, dir)
		if got := loggedWork(lines); !slices.Equal(got, want) {
			t.Fatalf("logged sessions = %q, want %q", got, want)
		}
		for _, l := range lines {
			if l.At.IsZero() || time.Since(l.At) > time.Hour {
				t.Errorf("%s: at = %s", l.Role, l.At)
			}
			if !l.Reported || l.DurationMS != 2399 || !slices.Equal(l.Models, []usageModel{helloUsage}) {
				t.Errorf("%s: %+v, want what hello.jsonl reports", l.Role, l)
			}
		}
		text := readFile(t, usageFile(dir))
		for _, not := range []string{"@", "Reply", "Payments", "hi\"", "claude -p"} {
			if strings.Contains(text, not) {
				t.Errorf("the log holds %q:\n%s", not, text)
			}
		}
	}
	t.Run("the Tasks, the reviews and a fix of a run", func(t *testing.T) {
		t.Parallel()
		dir, short, _, _ := reviewedRepo(t, blockAnswer, passAnswer)
		if out, err := bfcIn(t, dir, "run", short); err != nil {
			t.Fatalf("bfc run: %v\n%s", err, out)
		}
		lines := loggedUsage(t, dir)
		if got, want := loggedWork(lines), []string{"task " + short + "/T-1", "task " + short + "/T-2", "review " + short, "review-fix " + short, "review " + short}; !slices.Equal(got, want) {
			t.Fatalf("logged sessions = %q, want %q", got, want)
		}
		for _, i := range []int{0, 1, 3} { // the answers of the reviews are written by hand, without usage
			if !lines[i].Reported || !slices.Equal(lines[i].Models, []usageModel{helloUsage}) {
				t.Errorf("%s: %+v, want what hello.jsonl reports", lines[i].Role, lines[i])
			}
		}
	})
	t.Run("the pull request", func(t *testing.T) {
		t.Parallel()
		ana, _, _ := twoClones(t)
		commit(t, ana)
		gitIn(t, ana, "push", "-q", "origin", "HEAD")
		short, _ := approvedTwoTasks(t, ana, "Payments")
		mustBfc(t, ana, "push")
		writeFile(t, filepath.Join(ana, ".beforecode", "config.yaml"),
			"version: 9\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\nclaude:\n  command: '"+fakeClaude(t)+"'\n")
		setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
		setEnv(t, "FAKECLAUDE_EXEC", sessionScript(filepath.Join(t.TempDir(), "sessions")))
		if _, ev := prepareAndRun(t, ana, short); ev.Err != nil {
			t.Fatalf("the run failed: %v", ev.Err)
		}
		got := loggedWork(loggedUsage(t, ana))
		if len(got) == 0 || got[len(got)-1] != "pull-request "+short {
			t.Errorf("logged sessions = %q, want the pull request last", got)
		}
	})
	t.Run("a plan check", func(t *testing.T) {
		t.Parallel()
		dir, short, _, _ := checkRunRepo(t, "")
		useFakeGh(t, openPR(short))
		setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
		if stdout, stderr, err := bfcSplit(t, dir, "check", "run", short); err != nil {
			t.Fatalf("check run: %v\n%s%s", err, stdout, stderr)
		}
		check(t, dir, "plan-check "+short)
	})
	t.Run("the Grill and an answer in a Thread", func(t *testing.T) {
		t.Parallel()
		dir, short, _, _ := grillRepo(t)
		tip := gitIn(t, dir, "rev-parse", plansRef)
		if _, err := runTurn(t, grillIn(t, dir), short, tui.GrillTurn{Kind: tui.TurnAsk}); err != nil {
			t.Fatal(err)
		}
		if _, err := runTurn(t, grillIn(t, dir), short, tui.GrillTurn{Kind: tui.TurnWritePlan}); err != nil {
			t.Fatal(err)
		}
		if now := gitIn(t, dir, "rev-parse", plansRef); now != tip {
			t.Error("the usage changed the Plans ref")
		}
		q := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "Why EUR?"))
		runThreadTurn(t, threadIn(t, dir), context.Background(), q)
		check(t, dir, "grill "+short, "write-plan "+short, "thread "+short)
	})
	t.Run("the First mate in a worktree, and bfc doctor", func(t *testing.T) {
		t.Parallel()
		dir, _, _, _ := grillRepo(t)
		commit(t, dir)
		wt := filepath.Join(t.TempDir(), "wt")
		gitIn(t, dir, "worktree", "add", "-q", wt)
		writeFile(t, filepath.Join(wt, ".beforecode", "config.yaml"),
			"version: 8\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '"+fakeClaude(t)+"'\n  models: [sonnet, opus]\n")
		mustBfc(t, wt, "firstmate", "-m", "Explain Payments")
		_, _ = bfcIn(t, wt, "doctor")
		check(t, dir, "firstmate ", "doctor ", "doctor ")
	})
}

// startLogged starts one session on the fake Claude Code with the log file
// and returns its Events. With stop it cancels the session once it runs.
func startLogged(t *testing.T, log usageLog, stop bool, env ...string) []agent.Event {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	a := claude.New(claude.Options{Command: fakeClaude(t), Env: env})
	events, err := log.start(ctx, a, work{role: roleTask, plan: "bfc-1abc", task: "T-1"}, agent.Task{Prompt: "go", Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if stop {
		time.AfterFunc(500*time.Millisecond, cancel)
	}
	var out []agent.Event
	for e := range events {
		if last := e.Kind == agent.Result || e.Kind == agent.Error; last && log != "" {
			if _, err := os.Stat(string(log)); err != nil && !strings.Contains(string(log), "blocked") {
				t.Errorf("the %s came before the line was written", e.Kind)
			}
		}
		out = append(out, e)
	}
	return out
}

// bfc-h5m2 AC-5: a session that is stopped, or that exits without a report,
// has one line that says so. The line stands before the caller learns the
// end, because a caller may end the process with it.
func TestASessionWithoutAReportIsLoggedAsNotReported(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		env  []string
		stop bool
	}{
		"exits":         {env: []string{"FAKECLAUDE_EXIT=1", "FAKECLAUDE_STDERR=no login"}},
		"says nothing":  {},
		"is stopped":    {env: []string{"FAKECLAUDE_HANG=1"}, stop: true},
		"no usage told": {env: []string{"FAKECLAUDE_FIXTURE=" + claudeFixture("review-pass.jsonl")}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			log := usageLog(filepath.Join(t.TempDir(), "sub", "usage.jsonl"))
			events := startLogged(t, log, c.stop, c.env...)
			if c.stop && (len(events) != 1 || events[0].Kind != agent.Error) {
				t.Errorf("events = %+v, want the Error of the stop", events)
			}
			var l usageLine
			if err := json.Unmarshal([]byte(readFile(t, string(log))), &l); err != nil {
				t.Fatalf("not one line: %v", err)
			}
			if l.Reported || len(l.Models) != 0 || l.Role != "task" || l.Task != "T-1" || c.stop && l.DurationMS < 400 {
				t.Errorf("line = %+v, want a Task's session that reported nothing", l)
			}
		})
	}
}

// bfc-h5m2 AC-7: a log that cannot be written changes nothing for the
// session: its Events are the same as with a log.
func TestALogThatCannotBeWrittenLeavesTheSessionAlone(t *testing.T) {
	t.Parallel()
	env := "FAKECLAUDE_FIXTURE=" + claudeFixture("hello.jsonl")
	want := startLogged(t, usageLog(filepath.Join(t.TempDir(), "usage.jsonl")), false, env)
	if len(want) != 2 || want[1].Kind != agent.Result {
		t.Fatalf("events = %+v", want)
	}
	file := filepath.Join(t.TempDir(), "blocked")
	writeFile(t, file, "a file where the log needs a directory")
	for _, log := range []usageLog{"", usageLog(filepath.Join(file, "usage.jsonl")), usageLog(filepath.Dir(file))} {
		got := startLogged(t, log, false, env)
		if len(got) != len(want) || got[0].Text != want[0].Text || got[1].Kind != want[1].Kind || got[1].Text != want[1].Text {
			t.Errorf("log %q: events = %+v, want %+v", log, got, want)
		}
	}

	// A whole command, with a directory where the log should be.
	dir, _, _, _ := grillRepo(t)
	if err := os.MkdirAll(usageFile(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if out := mustBfc(t, dir, "firstmate", "-m", "Explain Payments"); !strings.Contains(out, "hi") {
		t.Errorf("the First mate's answer = %q", out)
	}
}
