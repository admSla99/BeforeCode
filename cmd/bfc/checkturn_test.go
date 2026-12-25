package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/store"
)

// bfcTerminal runs bfc in dir as if a person typed stdin on a terminal.
func bfcTerminal(t *testing.T, dir, stdin string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd("dev")
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(withPlace(context.Background(), place{dir: dir, env: envOf(t), terminal: true}))
	return out.String(), err
}

// autoCheckRepo is an in-progress plan with pull request 7 and no check,
// under a required, automatic plan check run by the fake Claude Code.
func autoCheckRepo(t *testing.T, run string) (dir, short, argsFile string) {
	t.Helper()
	dir, short, _ = claimedPlan(t)
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"),
		"version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '"+fakeClaude(t)+"'\ncheck:\n  required: true\n  run: "+run+"\n")
	useFakeGh(t, openPR(short))
	argsFile = filepath.Join(t.TempDir(), "args")
	setEnv(t, "FAKECLAUDE_ARGS", argsFile)
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	return dir, short, argsFile
}

// Plan bfc-6ds2 AC-10, AC-14: a check turn is a new session prompted with
// bfc prime check, allowed only to read and to store its result: no file
// edits, and of gh only gh pr view.
func TestACheckTurnOnlyReadsAndRecords(t *testing.T) {
	t.Parallel()
	dir, short, _ := autoCheckRepo(t, "auto")
	s, err := store.Open(dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	v, err := resolvePlan(context.Background(), s, short)
	if err != nil {
		t.Fatal(err)
	}
	turn, err := newCheckTurn(context.Background(), envOf(t), s, v, 7)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"pull request #7", "`bfc prime check " + short + "`", "bfc check record", "bfc push"} {
		if !strings.Contains(turn.task.Prompt, want) {
			t.Errorf("prompt lacks %q:\n%s", want, turn.task.Prompt)
		}
	}
	if turn.task.Session != "" || turn.task.PermissionMode != "dontAsk" { // bfc-zb1v AC-5
		t.Errorf("task = %+v; want a new session that runs only what its list permits", turn.task)
	}
	for _, tool := range turn.task.AllowedTools {
		if strings.HasPrefix(tool, "Bash(gh") && tool != "Bash(gh pr view:*)" {
			t.Errorf("the check may run %s", tool)
		}
		if slices.Contains([]string{"Edit", "Write", "MultiEdit", "NotebookEdit", "Bash(git:*)", "Bash(bfc:*)"}, tool) {
			t.Errorf("the check may use %s", tool)
		}
	}
	if !strings.Contains(filepath.ToSlash(turn.Log), "/beforecode/check/"+v.ID.String()+"-") {
		t.Errorf("log = %s", turn.Log)
	}
}

// Plan bfc-6ds2 AC-11: under run: auto, bfc done on a terminal offers the
// missing check, runs it on yes in a new turn, and evaluates the
// requirement again.
func TestDoneOffersTheMissingCheckOnATerminal(t *testing.T) {
	t.Parallel()
	dir, short, argsFile := autoCheckRepo(t, "auto")

	out, err := bfcTerminal(t, dir, "y\n", "done", short)

	// The fake Claude Code records no check, so done still refuses.
	if err == nil || !strings.Contains(out, "pull request #7 has no plan check") {
		t.Errorf("done: %v\n%s", err, out)
	}
	for _, want := range []string{"Run the plan check of pull request #7 now with Claude Code? [y/N]", "Checking pull request #7 with Claude Code"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	args := readFile(t, argsFile)
	for _, want := range []string{"bfc prime check " + short, "Bash(bfc check record:*)", "Bash(gh pr view:*)"} {
		if !strings.Contains(args, want) {
			t.Errorf("Claude Code started without %q:\n%s", want, args)
		}
	}
	if strings.Contains(args, "--resume") || strings.Contains(args, "acceptEdits") {
		t.Errorf("the check resumed a session or may edit:\n%s", args)
	}
	logs, _ := filepath.Glob(filepath.Join(dir, ".git", "beforecode", "check", "*.log"))
	if len(logs) != 1 {
		t.Errorf("check logs = %q", logs)
	}
}

// Plan bfc-6ds2 AC-11, AC-12: no check starts on no, with --yes, or under
// run: manual.
func TestDoneStartsNoCheckWithoutAYes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, run, stdin string
		args             []string
	}{
		{"no", "auto", "n\n", nil},
		{"--yes", "auto", "y\n", []string{"--yes"}},
		{"manual", "manual", "y\n", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir, short, argsFile := autoCheckRepo(t, c.run)
			out, err := bfcTerminal(t, dir, c.stdin, append([]string{"done", short}, c.args...)...)
			if err == nil || !strings.Contains(out, "pull request #7 has no plan check") {
				t.Errorf("%s: done: %v\n%s", c.name, err, out)
			}
			if _, err := os.Stat(argsFile); err == nil {
				t.Errorf("%s: Claude Code started", c.name)
			}
			if c.name != "no" && strings.Contains(out, "Run the plan check") {
				t.Errorf("%s: bfc offered the check:\n%s", c.name, out)
			}
		})
	}
}
