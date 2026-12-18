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

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/tui"
)

// implementRepo returns a repository with an approved plan of two Tasks
// that is the Current plan (bfc use), set up to run the fake Claude Code
// that replays hello.jsonl and records its arguments.
func implementRepo(t *testing.T) (dir, short string, id ulid.ULID, argsFile string) {
	t.Helper()
	dir = newLocalRepo(t)
	short, id = approvedTwoTasks(t, dir, "Payments")
	mustBfc(t, dir, "use", short)
	commit(t, dir) // the Task worktrees start from HEAD
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"),
		"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '"+fakeClaude(t)+"'\n")
	argsFile = filepath.Join(t.TempDir(), "args")
	setEnv(t, "FAKECLAUDE_ARGS", argsFile)
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	return dir, short, id, argsFile
}

// implementIn returns the Implementer of the TUI in dir.
func implementIn(t *testing.T, dir string) *tuiImplement {
	t.Helper()
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, dir))
	return &tuiImplement{cmd: cmd}
}

// runImplement runs r to its end and returns its events.
func runImplement(t *testing.T, im *tuiImplement, r tui.ImplementRun) []tui.ImplementEvent {
	t.Helper()
	ch, err := im.Run(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	var out []tui.ImplementEvent
	for e := range ch {
		out = append(out, e)
	}
	return out
}

// AC-4: the prompt names the plan and the rules of the work.
func TestImplementPromptNamesThePlanAndTheRules(t *testing.T) {
	t.Parallel()
	p := implementPrompt("bfc-k11a")
	for _, want := range []string{
		"bfc-k11a",
		"`bfc prime implement bfc-k11a`",
		"every open or Paused Task",
		"one at a time",
		"`bfc claim",
		"`bfc handoff",
		"`bfc push`",
		"`bfc ask",
		"plan author",
		"Paused",
		"Gate",
		"pull request",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the prompt lacks %q:\n%s", want, p)
		}
	}
}

// bfc-cvxz AC-4: both prompts tell the agent to run bfc start when the plan
// is not the Current plan, to stop on uncommitted changes, and to push a
// branch bfc start created at once.
func TestPromptsStartThePlan(t *testing.T) {
	t.Parallel()
	for name, p := range map[string]string{"implementPrompt": implementPrompt("bfc-cvxz")} {
		for _, want := range []string{
			"`bfc prime` does not name bfc-cvxz as the Current plan",
			"run `bfc start bfc-cvxz`",
			"uncommitted changes, stop and tell the person",
			"without changing anything",
			"created the branch, push it at once",
			"`git push -u`",
		} {
			if !strings.Contains(p, want) {
				t.Errorf("%s lacks %q:\n%s", name, want, p)
			}
		}
		if i, j := strings.Index(p, "bfc start bfc-cvxz"), strings.Index(p, "`bfc claim"); i < 0 || j < 0 || i > j {
			t.Errorf("%s does not start the plan before the first Claim:\n%s", name, p)
		}
	}
}

// #217 (ADR 0036): the prompt of a session names its Task, its worktree
// branch and the plan branch, leaves the claim, the merge and the hand-off
// as completed to bfc, and forbids what reaches beyond the worktree.
func TestTaskPromptLeavesTheMergeToBfc(t *testing.T) {
	t.Parallel()
	p := taskPrompt("bfc-k4m7", "T-2", "bfc-k4m7-pay--T-2", "bfc-k4m7-pay")
	for _, want := range []string{
		"Task T-2 of the plan bfc-k4m7",
		"bfc has claimed T-2 for you",
		"the branch bfc-k4m7-pay--T-2",
		"the plan branch bfc-k4m7-pay",
		"`bfc prime implement bfc-k4m7`",
		"Do not run `bfc start`, `bfc claim` or `bfc handoff bfc-k4m7 T-2 --done`",
		"do not push, switch branches",
		"`git merge bfc-k4m7-pay`",
		"`bfc ask bfc-k4m7`",
		"hand the Task off without `--done`",
		"Gate",
		"Do not open a pull request",
		"becomes the Handoff's note",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the Task prompt lacks %q:\n%s", want, p)
		}
	}
}

// bfc-k4m7 AC-3, AC-4, ADR 0021: the last session of the run opens the
// pull request of the plan branch, finds an existing one first, never
// merges it, and ends with its URL.
func TestPullRequestPromptOpensThePullRequest(t *testing.T) {
	t.Parallel()
	p := pullRequestPrompt("bfc-k4m7", "bfc-k4m7-pay")
	for _, want := range []string{
		"`gh pr view bfc-k4m7-pay`",
		"`gh pr create --head bfc-k4m7-pay`",
		"`Plan: bfc-k4m7`",
		"do not ask",
		"push, merge the pull request",
		"last line",
		"URL",
		"`bfc check run`",
		"check.run: auto",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the pull request prompt lacks %q:\n%s", want, p)
		}
	}
}

// ADR 0024: the prompt copied with p also opens the pull request when
// every Task is done, none after a Paused Task, and Prompt returns it.
func TestImplementPromptOpensThePullRequest(t *testing.T) {
	t.Parallel()
	p := implementPrompt("bfc-k4m7")
	for _, want := range []string{
		"do not ask",
		"push the code branch",
		"`gh pr view`",
		"`gh pr create`",
		"`Plan: bfc-k4m7`",
		"open no pull request",
		"Never merge",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the p prompt lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "Do not open a pull request") {
		t.Errorf("the p prompt must not leave the pull request to the person:\n%s", p)
	}
	if got := (&tuiImplement{}).Prompt("bfc-k4m7"); got != p {
		t.Errorf("Prompt = %q, want the p prompt", got)
	}
}

// AC-6: the confirmation shows the whole command line and the log.
func TestImplementPrepareShowsTheCommandAndTheLog(t *testing.T) {
	t.Parallel()
	dir, short, id, _ := implementRepo(t)
	r, err := implementIn(t, dir).Prepare(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{fakeClaude(t), " -p ", "--permission-mode acceptEdits", "--allowedTools 'Bash(bfc:*)' 'Bash(git status:*)'", "-- <implementation prompt of the Task>"} {
		if !strings.Contains(r.CommandLine, want) {
			t.Errorf("command line lacks %q: %s", want, r.CommandLine)
		}
	}
	// #217 AC-2: no blanket git, push or switch; the permissions the
	// confirmation lists are the ones on the command line.
	for _, tool := range r.Tools {
		if !strings.Contains(r.CommandLine, shellQuote(tool)) {
			t.Errorf("the tool %q is listed but not on the command line: %s", tool, r.CommandLine)
		}
	}
	for _, bad := range []string{"Bash(git:*)", "git push", "git switch", "git checkout", "git branch", "git reset"} {
		if slices.ContainsFunc(r.Tools, func(tool string) bool { return strings.Contains(tool, bad) }) {
			t.Errorf("the run may use %s: %q", bad, r.Tools)
		}
	}
	prefix := filepath.Join(gitIn(t, dir, "rev-parse", "--absolute-git-dir"), "beforecode", "implement", id.String()+"-")
	if !strings.HasPrefix(r.Log, prefix) || !strings.HasSuffix(r.Log, ".log") {
		t.Errorf("log %s, want %s<ULID>.log", r.Log, prefix)
	}
}

// bfc-rw5r AC-1, AC-2, AC-4: Prepare names the repository's
// .claude/settings.json by its absolute path and says whether it exists,
// and writes nothing.
func TestImplementPrepareNamesTheSettings(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := implementRepo(t)
	want := filepath.Join(filepath.FromSlash(gitIn(t, dir, "rev-parse", "--show-toplevel")), ".claude", "settings.json")
	logs := filepath.Join(gitIn(t, dir, "rev-parse", "--absolute-git-dir"), "beforecode", "implement")

	r, err := implementIn(t, dir).Prepare(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	if r.Settings != want || !filepath.IsAbs(r.Settings) {
		t.Errorf("Settings = %q, want %q", r.Settings, want)
	}
	if r.SettingsFound {
		t.Errorf("SettingsFound with no %s", want)
	}
	if _, err := os.Stat(want); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Prepare created %s: %v", want, err)
	}
	if _, err := os.Stat(logs); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Prepare created %s: %v", logs, err)
	}

	writeFile(t, want, "{}\n")
	r, err = implementIn(t, dir).Prepare(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	if r.Settings != want || !r.SettingsFound {
		t.Errorf("with the file: Settings = %q, SettingsFound = %v", r.Settings, r.SettingsFound)
	}
}

// sameDir reports whether the paths a and b name the same directory; a
// process may name it differently, through a symbolic link (macOS) or by
// its 8.3 short name (Windows).
func sameDir(t *testing.T, a, b string) bool {
	t.Helper()
	fa, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	fb, err := os.Stat(b)
	if err != nil {
		t.Fatal(err)
	}
	return os.SameFile(fa, fb)
}

// AC-1, AC-2, bfc-cvxz AC-1, AC-2: the detail offers the run on the
// Current plan without a branch, on another plan with the branch bfc start
// would pick, and nothing inside an agent.
func TestDetailOffersImplementWithTheBranch(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := implementRepo(t)
	commit(t, dir)
	ctx := context.Background()
	d, err := reviewAdapter(t, dir).Detail(ctx, short)
	if err != nil || !d.CanImplement || d.ImplementHint != "" || d.ImplementBranch != "" || d.ImplementBranchKind != "" {
		t.Errorf("Current plan: CanImplement %v, hint %q, branch %q (%q), %v", d.CanImplement, d.ImplementHint, d.ImplementBranch, d.ImplementBranchKind, err)
	}

	mustBfc(t, dir, "use", "--clear")
	d, _ = reviewAdapter(t, dir).Detail(ctx, short)
	if !d.CanImplement || d.ImplementHint != "" || d.ImplementBranch != short+"-payments" || d.ImplementBranchKind != "new" {
		t.Errorf("no branch yet: CanImplement %v, hint %q, branch %q (%q)", d.CanImplement, d.ImplementHint, d.ImplementBranch, d.ImplementBranchKind)
	}

	gitIn(t, dir, "branch", "feat/"+short)
	d, _ = reviewAdapter(t, dir).Detail(ctx, short)
	if !d.CanImplement || d.ImplementBranch != "feat/"+short || d.ImplementBranchKind != "local" {
		t.Errorf("a local branch: CanImplement %v, branch %q (%q)", d.CanImplement, d.ImplementBranch, d.ImplementBranchKind)
	}

	// bfc-cvxz AC-9: several branches are the error bfc start shows.
	gitIn(t, dir, "branch", "fix/"+short)
	d, _ = reviewAdapter(t, dir).Detail(ctx, short)
	if d.CanImplement || !strings.Contains(d.ImplementHint, "several branches carry "+short) || d.ImplementBranch != "" {
		t.Errorf("several branches: CanImplement %v, hint %q, branch %q", d.CanImplement, d.ImplementHint, d.ImplementBranch)
	}
	gitIn(t, dir, "branch", "-D", "fix/"+short)

	setEnv(t, agentEnv, "1")
	d, _ = reviewAdapter(t, dir).Detail(ctx, short)
	if d.CanImplement || d.ImplementHint != "" || d.ImplementBranch != "" {
		t.Errorf("inside an agent: CanImplement %v, hint %q, branch %q", d.CanImplement, d.ImplementHint, d.ImplementBranch)
	}
}

// bfc-cvxz AC-2, AC-3: on a teammate's clone the detail names the
// remote's branch of the plan, from what the clone knows: without a fetch
// a branch pushed since is not seen, and the detail fetches nothing.
func TestDetailNamesTheRemotesBranchWithoutFetching(t *testing.T) {
	t.Parallel()
	ana, ben, _ := twoClones(t)
	commit(t, ana)
	gitIn(t, ana, "push", "-q", "origin", "main")
	short, _ := approvedTwoTasks(t, ana, "Payments")
	mustBfc(t, ana, "start", short)
	branch := gitIn(t, ana, "symbolic-ref", "--short", "HEAD")
	gitIn(t, ana, "push", "-q", "-u", "origin", branch)
	mustBfc(t, ana, "push")
	mustBfc(t, ben, "pull")
	ctx := context.Background()

	d, err := reviewAdapter(t, ben).Detail(ctx, short)
	if err != nil || !d.CanImplement || d.ImplementBranch != branch || d.ImplementBranchKind != "new" {
		t.Errorf("before a fetch: CanImplement %v, branch %q (%q), %v", d.CanImplement, d.ImplementBranch, d.ImplementBranchKind, err)
	}
	if out, _ := gitTry(ben, "rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+branch); strings.TrimSpace(out) != "" {
		t.Errorf("the detail fetched origin/%s", branch)
	}

	gitIn(t, ben, "fetch", "-q", "origin")
	d, err = reviewAdapter(t, ben).Detail(ctx, short)
	if err != nil || !d.CanImplement || d.ImplementBranch != branch || d.ImplementBranchKind != "from origin" {
		t.Errorf("after a fetch: CanImplement %v, branch %q (%q), %v", d.CanImplement, d.ImplementBranch, d.ImplementBranchKind, err)
	}
}

// AC-9: cancelling a run stops the claude process, and the run's channel
// closes only once the process has ended, which is what the TUI waits for
// before it quits.
func TestImplementRunEndsOnlyAfterTheProcessStopped(t *testing.T) {
	t.Parallel()
	dir, short, _, argsFile := implementRepo(t)
	setEnv(t, "FAKECLAUDE_HANG", "1")
	im := implementIn(t, dir)
	r, err := im.Prepare(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	ch, err := im.Run(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	// The fake writes its arguments first: then it runs, and hangs.
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(argsFile); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("claude did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	done := make(chan struct{})
	go func() {
		for range ch {
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("the run did not end after the cancel")
	}
	if log := readFile(t, r.Log); !strings.Contains(log, "stopped") {
		t.Errorf("the log does not say the run was stopped:\n%s", log)
	}
}

// Plan bfc-0q9e AC-12: the run's prompt tells the agent not to start the
// plan check, which bfc starts after the run; the pasted prompt says
// nothing of it.
func TestOnlyTheRunPromptLeavesThePlanCheckToBfc(t *testing.T) {
	t.Parallel()
	p := pullRequestPrompt("bfc-0q9e", "bfc-0q9e-pay")
	for _, want := range []string{"run `bfc check run`", "check.run: auto", "after this run"} {
		if !strings.Contains(p, want) {
			t.Errorf("the run prompt lacks %q:\n%s", want, p)
		}
	}
	if p := implementPrompt("bfc-0q9e"); p != promptBody("bfc-0q9e")+pullRequestEnd("bfc-0q9e") || strings.Contains(p, "check run") {
		t.Errorf("the pasted prompt changed:\n%s", p)
	}
}
