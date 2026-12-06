package main

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// threadIn returns the thread-turn adapter in dir, with the variables set
// so far.
func threadIn(t *testing.T, dir string) *tuiThread {
	t.Helper()
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, dir))
	return &tuiThread{cmd: cmd}
}

// runThreadTurn runs a turn to its end and returns its events.
func runThreadTurn(t *testing.T, a *tuiThread, ctx context.Context, question string) []tui.ThreadEvent {
	t.Helper()
	ch, err := a.Turn(ctx, question)
	if err != nil {
		t.Fatal(err)
	}
	var evs []tui.ThreadEvent
	for ev := range ch {
		evs = append(evs, ev)
	}
	return evs
}

func threadText(evs []tui.ThreadEvent) string {
	var b strings.Builder
	for _, e := range evs {
		b.WriteString(e.Text)
	}
	return b.String()
}

func threadAnswered(evs []tui.ThreadEvent) bool {
	return slices.ContainsFunc(evs, func(e tui.ThreadEvent) bool { return e.Answered })
}

func threadErr(evs []tui.ThreadEvent) error {
	for _, e := range evs {
		if e.Err != nil {
			return e.Err
		}
	}
	return nil
}

// bfc-mraj AC-5: a turn is a new Claude Code session in the clone, with
// the allow list of the plan and a prompt that names bfc prime thread
// <ULID>; its text streams. A turn without a reply says so.
func TestThreadTurnRunsClaudeCodeWithTheAllowList(t *testing.T) {
	t.Parallel()
	dir, short, _, argsFile := grillRepo(t)
	q := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "Why EUR?"))

	evs := runThreadTurn(t, threadIn(t, dir), context.Background(), q)
	if err := threadErr(evs); err != nil || threadText(evs) != "hi" || threadAnswered(evs) {
		t.Fatalf("turn: %+v", evs)
	}
	opts, prompt := claudeArgs(t, argsFile)
	if !strings.Contains(prompt, "bfc prime thread "+q) || !strings.Contains(prompt, short) {
		t.Errorf("prompt %q", prompt)
	}
	if slices.Contains(opts, "--resume") {
		t.Errorf("a turn resumed a session: %q", opts)
	}
	tools := opts[slices.Index(opts, "--allowedTools")+1:]
	want := []string{"Bash(bfc prime:*)", "Bash(bfc show:*)", "Bash(bfc reply:*)", "Read", "Grep", "Glob"}
	for _, tool := range want {
		if !slices.Contains(tools, tool) {
			t.Errorf("allow list lacks %s: %q", tool, opts)
		}
	}
	for _, tool := range []string{"Bash(bfc ask:*)", "Bash(bfc edit:*)", "Edit", "Write"} {
		if slices.Contains(opts, tool) {
			t.Errorf("allow list has %s: %q", tool, opts)
		}
	}
	if d := strings.TrimPrefix(strings.SplitN(readFile(t, argsFile), "\n", 2)[0], "dir="); !sameDir(t, d, dir) {
		t.Errorf("the agent ran in %s, not the clone %s", d, dir)
	}
}

// bfc-mraj AC-7: the agent's bfc reply is written by the person's clone:
// author the git author, agent claude-code. The turn reports the Question
// answered.
func TestThreadTurnReportsTheAgentsReply(t *testing.T) {
	t.Parallel()
	dir, short, id, _ := grillRepo(t)
	q := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "Why EUR?"))
	setEnv(t, "FAKECLAUDE_EXEC", "CLAUDECODE=1 '"+bfcBinary(t)+"' reply "+q+" -m 'Because the shop sells in EUR.'")

	evs := runThreadTurn(t, threadIn(t, dir), context.Background(), q)
	if err := threadErr(evs); err != nil || !threadAnswered(evs) {
		t.Fatalf("turn: %+v", evs)
	}
	msgs := openQuestionIDs(t, dir, short)
	if len(msgs) != 0 {
		t.Errorf("the Question is still open: %v", msgs)
	}
	var reply core.Message
	for _, name := range strings.Fields(gitIn(t, dir, "ls-tree", "--name-only", plansRef+":"+core.PlanDir(id)+"/messages")) {
		if m := message(t, dir, id, strings.TrimSuffix(name, ".md")); m.ReplyTo == q {
			reply = m
		}
	}
	if reply.Author != adaP || reply.Agent != "claude-code" || reply.Body != "Because the shop sells in EUR." {
		t.Errorf("reply: %+v", reply)
	}
}

// bfc-mraj AC-6: a failed turn reports the first line of its error; a
// stopped one ends without an answer and writes nothing.
func TestThreadTurnFailsAndStops(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := grillRepo(t)
	q := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "Why EUR?"))
	setEnv(t, "FAKECLAUDE_STDERR", "rate limited\nretry later")
	setEnv(t, "FAKECLAUDE_EXIT", "1")
	evs := runThreadTurn(t, threadIn(t, dir), context.Background(), q)
	if err := threadErr(evs); err == nil || !strings.Contains(err.Error(), "rate limited") || strings.Contains(err.Error(), "retry later") {
		t.Errorf("failed turn: %+v", evs)
	}

	setEnv(t, "FAKECLAUDE_STDERR", "")
	setEnv(t, "FAKECLAUDE_EXIT", "0")
	setEnv(t, "FAKECLAUDE_HANG", "1")
	before := gitIn(t, dir, "rev-parse", plansRef)
	ctx, cancel := context.WithCancel(context.Background())
	ch, err := threadIn(t, dir).Turn(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	// The agent runs (and hangs) once Turn returned; stop it then.
	time.AfterFunc(200*time.Millisecond, cancel)
	evs = nil
	for ev := range ch {
		evs = append(evs, ev)
	}
	if threadAnswered(evs) {
		t.Errorf("stopped turn: %+v", evs)
	}
	if gitIn(t, dir, "rev-parse", plansRef) != before {
		t.Error("a stopped turn wrote to the plans ref")
	}
}

// A ULID that names no Message cannot start a turn.
func TestThreadTurnNeedsAMessage(t *testing.T) {
	t.Parallel()
	dir, _, _, _ := grillRepo(t)
	for _, q := range []string{"nope", "01JD3K8Q2W5V7X9Y0Z1A2B3C4E"} {
		if _, err := threadIn(t, dir).Turn(context.Background(), q); err == nil {
			t.Errorf("Turn(%q) started", q)
		}
	}
}
