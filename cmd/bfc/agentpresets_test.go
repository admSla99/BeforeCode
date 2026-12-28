package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/tui"
	"github.com/oklog/ulid/v2"
)

// Issue #260 AC-4 owns the command-line permissions of every role preset, and
// plan bfc-p4jw AC-1 and AC-3 its tools and effort: no session starts with the
// developer's MCP servers, every tool of Claude Code or their effort.
func TestAgentPresetsCommandLine(t *testing.T) {
	t.Parallel()
	const short = "bfc-7k2m"
	const model = "sonnet"
	r := grillRun{plan: index.Plan{ShortID: short}, model: model}
	su := implementSetup{plan: index.Plan{ShortID: short}, model: model, branch: switchBranch{name: "bfc-7k2m-payments"}}
	reads := []string{"Bash", "Read", "Grep", "Glob"}
	edits := []string{"Bash", "Read", "Edit", "Write", "Grep", "Glob"}
	first := []string{"Read", "Grep", "Glob"}
	for _, c := range []string{"prime", "show", "list", "inbox", "new", "edit", "ask", "comment", "grill", "run", "sync", "submit", "approve", "request-changes", "withdraw", "close", "done", "crew steer", "crew stop", "crew spawn", "crew close", "crew resume"} { // the last five from bfc-nkp3 AC-7, bfc-1716 AC-7 and bfc-8dfc AC-13
		first = append(first, "Bash(bfc "+c+":*)")
	}
	for _, c := range readingCommands { // plan bfc-p4jw AC-3, AC-12
		first = append(first, "Bash("+c+":*)")
	}
	// bfc-zb1v AC-4: the rtk form of every command, after the preset's list.
	firstRtk := []string{}
	for _, tool := range first[3:] {
		firstRtk = append(firstRtk, strings.Replace(tool, "Bash(", "Bash(rtk ", 1))
		if tool == "Bash(head:*)" {
			firstRtk = append(firstRtk, "Bash(rtk read:*)")
		}
	}
	first = append(first, firstRtk...)
	// bfc-1716 AC-3: a crewmate for a question edits and runs what reads, and no
	// tool of its list commits, pushes or writes a plan.
	lab := []string{}
	for _, c := range []string{
		"bfc prime", "bfc show", "bfc list", "bfc search", "bfc inbox", "bfc work", "bfc ready", "bfc usage", "bfc run status",
		"bfc crew status", "bfc crew log", "bfc crew show", "bfc crew report", "bfc check find", "bfc worktree list", "bfc version", "bfc help",
		"git status", "git log", "git diff", "git show", "git blame", "git grep", "git ls-files",
		"gh pr view", "gh pr list", "gh pr checks", "gh pr diff", "gh run view", "gh run list", "gh issue view", "gh issue list",
	} {
		lab = append(lab, "Bash("+c+":*)")
	}
	for _, tool := range lab {
		lab = append(lab, strings.Replace(tool, "Bash(", "Bash(rtk ", 1))
	}
	tests := []struct {
		name    string
		role    string
		task    agent.Task
		tools   []string
		effort  string
		allowed []string
		mode    string
	}{
		{"Grill", roleGrill, r.grillTask(""), reads, "high", []string{"Bash(bfc prime:*)", "Bash(bfc show:*)", "Bash(bfc ask:*)"}, ""},
		{"write-plan", roleWritePlan, (grillRun{plan: r.plan, model: model, turn: tui.GrillTurn{Kind: tui.TurnWritePlan}}).writePlanTask(""), reads, "high", []string{"Bash(bfc prime:*)", "Bash(bfc show:*)", "Bash(bfc edit:*)"}, ""},
		{"thread", roleThread, threadTask(ulid.MustParse("01JD3K8Q2W5V7X9Y0Z1A2B3C4D"), short, model, ""), reads, "medium", []string{"Bash(bfc prime:*)", "Bash(bfc show:*)", "Bash(bfc reply:*)", "Read", "Grep", "Glob"}, ""},
		{"plan-check", rolePlanCheck, planCheckTask(short, 42, model, ""), reads, "medium", []string{"Bash(gh pr view:*)", "Bash(git fetch:*)", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)", "Bash(git cat-file:*)", "Bash(bfc prime:*)", "Bash(bfc pull:*)", "Bash(bfc bootstrap:*)", "Bash(bfc check record:*)", "Bash(bfc check find:*)", "Bash(bfc push:*)", "Read", "Grep", "Glob", "Bash(rtk gh pr view:*)", "Bash(rtk git fetch:*)", "Bash(RTK_DISABLED=1 git diff:*)", "Bash(RTK_DISABLED=1 git log:*)", "Bash(RTK_DISABLED=1 git show:*)", "Bash(rtk git cat-file:*)", "Bash(rtk bfc prime:*)", "Bash(rtk bfc pull:*)", "Bash(rtk bfc bootstrap:*)", "Bash(rtk bfc check record:*)", "Bash(rtk bfc check find:*)", "Bash(rtk bfc push:*)"}, "dontAsk"},
		{"implementation", roleTask, su.sessionTask("T-1", ""), edits, "medium", []string{"Bash(bfc:*)", "Bash(git status:*)", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)", "Bash(git add:*)", "Bash(git commit:*)", "Bash(git merge:*)", "Bash(rtk bfc:*)", "Bash(rtk git status:*)", "Bash(rtk git diff:*)", "Bash(rtk git log:*)", "Bash(rtk git show:*)", "Bash(rtk git add:*)", "Bash(rtk git commit:*)", "Bash(rtk git merge:*)"}, "acceptEdits"},
		{"question", roleCrewmate, questionTask("go", "crew-7k2m", model, ""), edits, "medium", lab, "acceptEdits"},
		{"Change-review", roleReview, changeReviewTask(short, "head", "base", nil, model, ""), reads, "high", []string{"Read", "Grep", "Glob", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)", "Bash(git range-diff:*)", "Bash(bfc show:*)", "Bash(RTK_DISABLED=1 git diff:*)", "Bash(RTK_DISABLED=1 git log:*)", "Bash(RTK_DISABLED=1 git show:*)", "Bash(RTK_DISABLED=1 git range-diff:*)", "Bash(rtk bfc show:*)"}, "dontAsk"},
		{"review-fix", roleReviewFix, reviewFixTask(short, 1, "fix", "plan", nil, model, ""), edits, "medium", []string{"Bash(bfc:*)", "Bash(git status:*)", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)", "Bash(git add:*)", "Bash(git commit:*)", "Bash(git merge:*)", "Bash(rtk bfc:*)", "Bash(rtk git status:*)", "Bash(rtk git diff:*)", "Bash(rtk git log:*)", "Bash(rtk git show:*)", "Bash(rtk git add:*)", "Bash(rtk git commit:*)", "Bash(rtk git merge:*)"}, "acceptEdits"},
		{"pull-request", rolePullRequest, pullRequestTask(short, "plan", model, ""), []string{"Bash"}, "low", []string{"Bash(gh pr create:*)", "Bash(gh pr view:*)", "Bash(git log:*)", "Bash(git diff:*)", "Bash(bfc show:*)", "Bash(rtk gh pr create:*)", "Bash(rtk gh pr view:*)", "Bash(rtk git log:*)", "Bash(rtk git diff:*)", "Bash(rtk bfc show:*)"}, ""},
		{"First-mate", roleFirstmate, firstmateTask("go", "", model, "", false), reads, "medium", first, "dontAsk"},
		{"First-mate-wake", roleFirstmate, firstmateTask("go", "", model, "", true), reads, "low", first, "dontAsk"},
		{"doctor", roleDoctor, agent.Task{Prompt: "go", Model: model}, []string{""}, "low", nil, ""},
	}
	for _, tt := range tests {
		for _, session := range []string{"", "17d34fb6-0384-4155-9dfe-d9a760a3cbc2"} {
			t.Run(tt.name+map[bool]string{true: "-resumed"}[session != ""], func(t *testing.T) {
				t.Parallel()
				record := filepath.Join(t.TempDir(), "args")
				task := tt.task
				task.Dir, task.Session = t.TempDir(), session
				a := claude.New(claude.Options{Command: fakeClaude(t), Env: []string{"FAKECLAUDE_ARGS=" + record, "FAKECLAUDE_FIXTURE=" + claudeFixture("hello.jsonl")}})
				events, err := sessions{}.start(t.Context(), a, work{role: tt.role}, task)
				if err != nil {
					t.Fatal(err)
				}
				for e := range events {
					if e.Kind == agent.Error {
						t.Fatal(e.Text)
					}
				}
				_, args, _ := strings.Cut(readFile(t, record), "\n")
				want := []string{"-p", "--output-format", "stream-json", "--verbose", "--strict-mcp-config"}
				if session != "" {
					want = append(want, "--resume", session)
				}
				want = append(want, "--model", model, "--effort", tt.effort)
				if tt.mode != "" {
					want = append(want, "--permission-mode", tt.mode)
				}
				want = append(append(want, "--tools"), tt.tools...)
				if len(tt.allowed) > 0 {
					want = append(append(want, "--allowedTools"), tt.allowed...)
				}
				want = append(want, "--", task.Prompt)
				if args != strings.Join(want, "\n")+"\n" {
					t.Fatalf("claude arguments = %q, want %q", args, want)
				}
			})
		}
	}
}

// bfc-zb1v AC-5: rtk cuts a long diff, so the prompts of the sessions that
// judge one write each command that prints it in the form that rtk leaves
// alone.
func TestTheJudgesReadTheWholeDiff(t *testing.T) {
	t.Parallel()
	prev := &core.ChangeReview{Round: 1, Head: "prev"}
	review := reviewPrompt("bfc-7k2m", "head", "base", prev)
	for _, want := range []string{"`RTK_DISABLED=1 git diff base head`", "`RTK_DISABLED=1 git log --stat base..head`", "`RTK_DISABLED=1 git diff prev head`", "`RTK_DISABLED=1 git range-diff base prev head`"} {
		if !strings.Contains(review, want) {
			t.Errorf("the prompt of the review lacks %s", want)
		}
	}
	for name, prompt := range map[string]string{"review": review, "plan check": checkPrompt("bfc-7k2m", 42)} {
		if !strings.Contains(prompt, wholeOutput) {
			t.Errorf("the prompt of the %s does not say how to read the whole diff:\n%s", name, prompt)
		}
	}
}
