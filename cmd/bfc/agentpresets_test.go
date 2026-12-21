package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/tui"
	"github.com/oklog/ulid/v2"
)

// Issue #260 AC-4 owns the command-line permissions of every role preset.
func TestAgentPresetsCommandLine(t *testing.T) {
	t.Parallel()
	const short = "bfc-7k2m"
	const model = "sonnet"
	r := grillRun{plan: index.Plan{ShortID: short}, model: model}
	su := implementSetup{plan: index.Plan{ShortID: short}, model: model, branch: switchBranch{name: "bfc-7k2m-payments"}}
	tests := []struct {
		name    string
		task    agent.Task
		allowed []string
		mode    string
	}{
		{"Grill", r.grillTask(""), []string{"Bash(bfc prime:*)", "Bash(bfc show:*)", "Bash(bfc ask:*)"}, ""},
		{"write-plan", (grillRun{plan: r.plan, model: model, turn: tui.GrillTurn{Kind: tui.TurnWritePlan}}).writePlanTask(""), []string{"Bash(bfc prime:*)", "Bash(bfc show:*)", "Bash(bfc edit:*)"}, ""},
		{"thread", threadTask(ulid.MustParse("01JD3K8Q2W5V7X9Y0Z1A2B3C4D"), short, model, ""), []string{"Bash(bfc prime:*)", "Bash(bfc show:*)", "Bash(bfc reply:*)", "Read", "Grep", "Glob"}, ""},
		{"plan-check", planCheckTask(short, 42, model, ""), []string{"Bash(gh pr view:*)", "Bash(git fetch:*)", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)", "Bash(git cat-file:*)", "Bash(bfc prime:*)", "Bash(bfc pull:*)", "Bash(bfc bootstrap:*)", "Bash(bfc check record:*)", "Bash(bfc check find:*)", "Bash(bfc push:*)", "Read", "Grep", "Glob"}, ""},
		{"implementation", su.sessionTask("T-1", ""), []string{"Bash(bfc:*)", "Bash(git status:*)", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)", "Bash(git add:*)", "Bash(git commit:*)", "Bash(git merge:*)"}, "acceptEdits"},
		{"Change-review", changeReviewTask(short, "head", "base", nil, model, ""), []string{"Read", "Grep", "Glob", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)", "Bash(git range-diff:*)", "Bash(bfc show:*)"}, ""},
		{"review-fix", reviewFixTask(short, 1, "fix", "plan", nil, model, ""), []string{"Bash(bfc:*)", "Bash(git status:*)", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)", "Bash(git add:*)", "Bash(git commit:*)", "Bash(git merge:*)"}, "acceptEdits"},
		{"pull-request", pullRequestTask(short, "plan", model, ""), []string{"Bash(gh pr create:*)", "Bash(gh pr view:*)", "Bash(git log:*)", "Bash(git diff:*)", "Bash(bfc show:*)"}, ""},
		{"shell-gate", shellGateTask("judge command", model, ""), nil, "plan"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			record := filepath.Join(t.TempDir(), "args")
			tt.task.Dir = t.TempDir()
			a := claude.New(claude.Options{Command: fakeClaude(t), Env: []string{"FAKECLAUDE_ARGS=" + record, "FAKECLAUDE_FIXTURE=" + claudeFixture("hello.jsonl")}})
			events, err := a.Run(t.Context(), tt.task)
			if err != nil {
				t.Fatal(err)
			}
			for e := range events {
				if e.Kind == agent.Error {
					t.Fatal(e.Text)
				}
			}
			data, err := os.ReadFile(record)
			if err != nil {
				t.Fatal(err)
			}
			_, args, _ := strings.Cut(string(data), "\n")
			want := []string{"-p", "--output-format", "stream-json", "--verbose", "--model", model}
			if tt.mode != "" {
				want = append(want, "--permission-mode", tt.mode)
			}
			if len(tt.allowed) > 0 {
				want = append(want, "--allowedTools")
				want = append(want, tt.allowed...)
			}
			want = append(want, "--", tt.task.Prompt)
			if args != strings.Join(want, "\n")+"\n" {
				t.Fatalf("claude arguments = %q, want %q", args, want)
			}
			t.Logf("permissions: %q", want[:len(want)-2])
		})
	}
}
