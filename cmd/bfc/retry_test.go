package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Issue #252 AC-2–5: a person's retry is a fresh runner session in the kept
// worktree; the ladder stops after two presses, and an agent cannot press it.
func TestStrongerRetryRunner(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _ := implementedRepo(t)
	modelsConfig(t, dir, "[haiku, sonnet, opus, stronger]")
	commit(t, dir)
	argsLog := filepath.Join(t.TempDir(), "args.log")
	setEnv(t, "FAKECLAUDE_ARGS_LOG", argsLog)
	setEnv(t, "FAKECLAUDE_EXEC", `echo 'cannot finish payment tests' >&2; exit 1`)
	if _, err := bfcIn(t, dir, "run", short); err == nil {
		t.Fatal("expected failed session")
	}
	_, first := handoffOf(t, dir, id)
	if first.Model != "haiku" {
		t.Fatalf("first Handoff model = %q", first.Model)
	}
	for _, want := range []string{"sonnet", "opus"} {
		adapter := reviewAdapter(t, dir)
		cmd := adapter.cmd
		lock, _, err := runDirIn(t, dir).acquire(os.Getpid(), staleAfter)
		if err != nil || lock == nil {
			t.Fatalf("runner lock: %v", err)
		}
		out, err := bfcIn(t, dir, "run", "retry", short, "T-1")
		lock.release()
		if err != nil || !strings.Contains(out, "Retrying T-1 on model "+want) || !strings.Contains(out, "handed") {
			t.Fatalf("CLI retry: %v\n%s", err, out)
		}
		if _, err := requestTaskRetry(cmd, short, "T-1"); err == nil {
			t.Fatal("duplicate press accepted")
		}
		if _, err := bfcIn(t, dir, "run", short); err == nil {
			t.Fatal("expected failed retry")
		}
		_, h := handoffOf(t, dir, id)
		if h.Model != want {
			t.Fatalf("Handoff model = %q, want %s", h.Model, want)
		}
		calls := invocations(t, argsLog)
		last := calls[len(calls)-1]
		if modelOf(last.opts) != want || strings.Contains(strings.Join(last.opts, " "), "--resume") || last.dir != calls[0].dir || !strings.Contains(last.prompt, "cannot finish payment tests") {
			t.Fatalf("retry = %+v", last)
		}
		text := mustBfc(t, dir, "show", short)
		if !strings.Contains(text, "model "+want) {
			t.Fatalf("show omitted model:\n%s", text)
		}
		var shown struct {
			Handoffs []handoffJSON `json:"handoffs"`
		}
		if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &shown); err != nil {
			t.Fatal(err)
		}
		if len(shown.Handoffs) == 0 || shown.Handoffs[len(shown.Handoffs)-1].Model != want {
			t.Fatalf("JSON Handoffs = %+v", shown.Handoffs)
		}
		t.Logf("Retry on %s: new session, same worktree, previous Handoff in prompt; show records model", want)
	}
	if _, err := requestTaskRetry(reviewAdapter(t, dir).cmd, short, "T-1"); err == nil {
		t.Fatal("third step accepted")
	}
	setEnv(t, "CLAUDECODE", "1")
	out, err := bfcIn(t, dir, "run", "retry", short, "T-1")
	if err == nil || !strings.Contains(out, "for a person") {
		t.Fatalf("agent retry = %v: %s", err, out)
	}
}

// Issue #252 AC-1, AC-2, AC-3: an unanswered Question does not prevent a
// person's retry; the fresh session sees it and the commits already made.
func TestStrongerRetryWithQuestion(t *testing.T) {
	t.Parallel()
	dir, short, id, _, argsLog, _ := blockedRepo(t)
	modelsConfig(t, dir, "[sonnet, opus]")
	commit(t, dir)
	if _, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatal(err)
	}
	_, h := handoffOf(t, dir, id)
	if h.Model != "sonnet" {
		t.Fatalf("session Handoff model = %q", h.Model)
	}
	adapter := reviewAdapter(t, dir)
	in, err := adapter.Inbox(inPlace(t, dir))
	if err != nil || in.Retries[short]["T-1"] != "opus" {
		t.Fatalf("Inbox options = %+v, %v", in.Retries, err)
	}
	detail, err := adapter.Detail(inPlace(t, dir), short)
	if err != nil || detail.Tasks[0].RetryModel != "opus" {
		t.Fatalf("Tasks = %+v, %v", detail.Tasks, err)
	}
	wt := filepath.Join(gitIn(t, dir, "rev-parse", "--absolute-git-dir"), "beforecode", "worktrees", short, "T-1")
	writeFile(t, filepath.Join(wt, "earlier.txt"), "work from first session")
	commit(t, wt)
	if _, err := requestTaskRetry(adapter.cmd, short, "T-1"); err != nil {
		t.Fatal(err)
	}
	setEnv(t, "FAKECLAUDE_EXEC", `test -f earlier.txt || exit 1; echo 'still blocked by the format choice' >&2; exit 1`)
	if _, err := bfcIn(t, dir, "run", short); err == nil {
		t.Fatal("expected failed retry")
	}
	calls := invocations(t, argsLog)
	last := calls[len(calls)-1]
	if modelOf(last.opts) != "opus" || strings.Contains(strings.Join(last.opts, " "), "--resume") || !strings.Contains(last.prompt, "Which format does the export use?") || !strings.Contains(last.prompt, "Not answered yet.") {
		t.Fatalf("retry = %+v", last)
	}
	if _, err := requestTaskRetry(adapter.cmd, short, "T-1"); err == nil {
		t.Fatal("last model retry accepted")
	}
	t.Log("Person retried an unanswered Question on opus; new session read the Question and kept earlier.txt in the same worktree")
}

// Issue #252 AC-1, AC-4, AC-5: absent or exhausted ladders and agent
// invocations offer nothing and write no retry request.
func TestStrongerRetryUnavailable(t *testing.T) {
	t.Parallel()
	dir, short, _, _, _ := implementedRepo(t)
	setEnv(t, "FAKECLAUDE_EXEC", `echo 'cannot finish' >&2; exit 1`)
	if _, err := bfcIn(t, dir, "run", short); err == nil {
		t.Fatal("expected failure")
	}
	adapter := reviewAdapter(t, dir)
	for _, models := range []string{"", "[sonnet]"} {
		modelsConfig(t, dir, models)
		in, err := adapter.Inbox(inPlace(t, dir))
		if err != nil || len(in.Retries[short]) != 0 {
			t.Fatalf("models %q: retries=%v, %v", models, in.Retries, err)
		}
		if _, err := requestTaskRetry(adapter.cmd, short, "T-1"); err == nil {
			t.Fatal("unavailable retry accepted")
		}
	}
	modelsConfig(t, dir, "[sonnet, opus]")
	in, err := adapter.Inbox(inPlace(t, dir))
	if err != nil || in.Retries[short]["T-1"] != "opus" {
		t.Fatalf("person options=%v, %v", in.Retries, err)
	}
	setEnv(t, "CLAUDECODE", "1")
	adapter = reviewAdapter(t, dir)
	in, err = adapter.Inbox(inPlace(t, dir))
	if err != nil || len(in.Retries[short]) != 0 {
		t.Fatalf("agent options=%v, %v", in.Retries, err)
	}
	detail, err := adapter.Detail(inPlace(t, dir), short)
	if err != nil || detail.Tasks[0].RetryModel != "" {
		t.Fatalf("agent tasks=%+v, %v", detail.Tasks, err)
	}
}
