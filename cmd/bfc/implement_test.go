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

	"github.com/admSla99/BeforeCode/internal/core"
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
	if strings.Contains(p, "bfc start") {
		t.Errorf("the prompt must not tell the agent to switch the branch:\n%s", p)
	}
}

// bfc-k4m7 AC-3, AC-4: the prompt of the non-interactive run opens one
// pull request after the last completed Task, none after a Paused one.
func TestRunPromptOpensThePullRequest(t *testing.T) {
	t.Parallel()
	p := runPrompt("bfc-k4m7")
	for _, want := range []string{
		"`bfc prime implement bfc-k4m7`",
		"every open or Paused Task",
		"push the code branch",
		"`gh pr view`",
		"`gh pr create`",
		"`Plan: bfc-k4m7`",
		"last line",
		"URL",
		"Paused",
		"open no pull request",
		"Never merge",
		"Gate",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the run prompt lacks %q:\n%s", want, p)
		}
	}
	for _, unwanted := range []string{"Do not open a pull request", "bfc start"} {
		if strings.Contains(p, unwanted) {
			t.Errorf("the run prompt must not say %q:\n%s", unwanted, p)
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
	for _, want := range []string{fakeClaude(t), " -p ", "--permission-mode acceptEdits", "--allowedTools 'Bash(bfc:*)' 'Bash(git:*)'", "-- <implementation prompt>"} {
		if !strings.Contains(r.CommandLine, want) {
			t.Errorf("command line lacks %q: %s", want, r.CommandLine)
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

// AC-2: Prepare refuses a plan that is not the Current plan, naming
// bfc start, and a plan inside an agent.
func TestImplementPrepareRefuses(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := implementRepo(t)
	mustBfc(t, dir, "use", "--clear")
	_, err := implementIn(t, dir).Prepare(context.Background(), short)
	if !errors.Is(err, core.ErrNotCurrentPlan) || !strings.Contains(err.Error(), "bfc start "+short) {
		t.Errorf("not the Current plan: %v", err)
	}

	mustBfc(t, dir, "use", short)
	setEnv(t, agentEnv, "1")
	if _, err := implementIn(t, dir).Prepare(context.Background(), short); !errors.Is(err, core.ErrGateForPeople) {
		t.Errorf("inside an agent: %v", err)
	}
}

// AC-6, AC-7, AC-8: the run starts Claude Code in the repository root with
// the prompt, acceptEdits and the allow list, reports its result and
// writes every Event to the log, and nothing to the working tree.
func TestImplementRunStartsClaudeAndKeepsTheLog(t *testing.T) {
	t.Parallel()
	dir, short, _, argsFile := implementRepo(t)
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	im := implementIn(t, sub)
	r, err := im.Prepare(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	status := gitIn(t, dir, "status", "--porcelain")

	got := runImplement(t, im, r)

	if len(got) != 1 || got[0].Result != "hi" || got[0].Err != nil {
		t.Errorf("events = %+v, want the result hi", got)
	}
	opts, prompt := claudeArgs(t, argsFile)
	if prompt != runPrompt(short) {
		t.Errorf("prompt = %q", prompt)
	}
	for _, want := range [][]string{{"--permission-mode", "acceptEdits"}, {"--allowedTools", "Bash(bfc:*)", "Bash(git:*)", "Bash(gh pr create:*)", "Bash(gh pr view:*)"}} {
		if i := slices.Index(opts, want[0]); i < 0 || !slices.Equal(opts[i:i+len(want)], want) {
			t.Errorf("options lack %q: %q", want, opts)
		}
	}
	firstLine, _, _ := strings.Cut(readFile(t, argsFile), "\n")
	if !sameDir(t, strings.TrimPrefix(firstLine, "dir="), dir) {
		t.Errorf("claude ran in %s, want the root %s", firstLine, dir)
	}
	log := readFile(t, r.Log)
	if lines := strings.Split(strings.TrimSpace(log), "\n"); len(lines) < 2 || !strings.Contains(log, `"kind":"result"`) || !strings.Contains(log, `"kind":"text"`) {
		t.Errorf("log:\n%s", log)
	}
	if after := gitIn(t, dir, "status", "--porcelain"); after != status {
		t.Errorf("the run changed the working tree:\n%s", after)
	}
}

// AC-7: a failed run reports the error and keeps it in the log.
func TestImplementRunReportsAFailure(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := implementRepo(t)
	setEnv(t, "FAKECLAUDE_FIXTURE", "")
	setEnv(t, "FAKECLAUDE_STDERR", "no credits left")
	setEnv(t, "FAKECLAUDE_EXIT", "1")
	im := implementIn(t, dir)
	r, err := im.Prepare(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	got := runImplement(t, im, r)
	if len(got) != 1 || got[0].Err == nil || !strings.Contains(got[0].Err.Error(), "no credits left") {
		t.Errorf("events = %+v, want the error", got)
	}
	if log := readFile(t, r.Log); !strings.Contains(log, "no credits left") {
		t.Errorf("log lacks the error:\n%s", log)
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

// AC-1, AC-2: the detail offers the run on the Current plan only, names
// bfc start for another plan and offers nothing inside an agent.
func TestDetailOffersImplementOnTheCurrentPlan(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := implementRepo(t)
	ctx := context.Background()
	d, err := reviewAdapter(t, dir).Detail(ctx, short)
	if err != nil || !d.CanImplement || d.ImplementHint != "" {
		t.Errorf("Current plan: CanImplement %v, hint %q, %v", d.CanImplement, d.ImplementHint, err)
	}

	mustBfc(t, dir, "use", "--clear")
	d, _ = reviewAdapter(t, dir).Detail(ctx, short)
	if d.CanImplement || !strings.Contains(d.ImplementHint, "run bfc start "+short+" first") {
		t.Errorf("not the Current plan: CanImplement %v, hint %q", d.CanImplement, d.ImplementHint)
	}

	mustBfc(t, dir, "use", short)
	setEnv(t, agentEnv, "1")
	d, _ = reviewAdapter(t, dir).Detail(ctx, short)
	if d.CanImplement || d.ImplementHint != "" {
		t.Errorf("inside an agent: CanImplement %v, hint %q", d.CanImplement, d.ImplementHint)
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
