package claude_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
)

// Issue #324, plan bfc-nkp3: words during a turn.

// wordTurn is a running turn that takes words.
type wordTurn struct {
	t      *testing.T
	words  chan agent.Words
	events <-chan agent.Event
	got    []agent.Event
	stdin  string
}

func startWords(ctx context.Context, t *testing.T, env ...string) *wordTurn {
	t.Helper()
	w := &wordTurn{t: t, words: make(chan agent.Words), stdin: filepath.Join(t.TempDir(), "stdin")}
	a := claude.New(claude.Options{Command: fakeClaude, Env: append(env, "FAKECLAUDE_STDIN_LOG="+w.stdin)})
	events, err := a.Run(ctx, agent.Task{Prompt: "--go", Words: w.words, Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	w.events = events
	return w
}

func (w *wordTurn) say(id, text string) {
	w.t.Helper()
	select {
	case w.words <- agent.Words{ID: id, Text: text}:
	case <-time.After(10 * time.Second):
		w.t.Fatalf("the turn did not take %s", id)
	}
}

// until reads Events up to the first one of the kind.
func (w *wordTurn) until(kind agent.Kind) {
	w.t.Helper()
	timeout := time.After(20 * time.Second)
	for {
		select {
		case e, ok := <-w.events:
			if !ok {
				w.t.Fatalf("the turn ended before a %s; got %+v", kind, w.got)
			}
			w.got = append(w.got, e)
			if e.Kind == kind {
				return
			}
		case <-timeout:
			w.t.Fatalf("no %s; got %+v", kind, w.got)
		}
	}
}

func (w *wordTurn) end() []agent.Event {
	w.t.Helper()
	timeout := time.After(20 * time.Second)
	for {
		select {
		case e, ok := <-w.events:
			if !ok {
				return w.got
			}
			w.got = append(w.got, e)
		case <-timeout:
			w.t.Fatalf("the turn did not end; got %+v", w.got)
		}
	}
}

// kinds are the Events in short: the kind, with the ID for words.
func kinds(events []agent.Event) []string {
	var out []string
	for _, e := range events {
		out = append(out, strings.TrimSpace(string(e.Kind)+" "+e.WordsID))
	}
	return out
}

func wantKinds(t *testing.T, got []agent.Event, want ...string) {
	t.Helper()
	if !slices.Equal(kinds(got), want) {
		t.Errorf("events = %q, want %q", kinds(got), want)
	}
}

// waitFor is a shell command that runs until the file exists.
func waitFor(file string) string {
	return "until [ -f '" + filepath.ToSlash(file) + "' ]; do sleep 0.05; done"
}

func touch(t *testing.T, file string) {
	t.Helper()
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

// AC-1: two words said while a command runs are read once each, in order, in
// the same turn of the same process.
func TestWordsDuringACommandAreReadInTheSameTurn(t *testing.T) {
	t.Parallel()
	gate := filepath.Join(t.TempDir(), "gate")
	w := startWords(t.Context(), t, "FAKECLAUDE_FIXTURE="+fixture(t, "hello.jsonl"), "FAKECLAUDE_EXEC="+waitFor(gate))
	w.say("one", "Use tabs.\nAnd \"quotes\".")
	w.say("two", "No, spaces.")
	// Both are in the input before the command ends.
	for deadline := time.Now().Add(10 * time.Second); ; {
		if data, _ := os.ReadFile(w.stdin); strings.Count(string(data), "\n") == 3 {
			break
		} else if time.Now().After(deadline) {
			t.Fatalf("the input has:\n%s", data)
		}
		time.Sleep(20 * time.Millisecond)
	}
	touch(t, gate)

	wantKinds(t, w.end(), "words one", "words two", "text", "result")

	data, err := os.ReadFile(w.stdin)
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var m struct {
			Type, UUID string
			Message    struct {
				Role    string
				Content []struct{ Type, Text string }
			}
		}
		if err := json.Unmarshal([]byte(row), &m); err != nil || m.Type != "user" || len(m.UUID) != 36 || m.Message.Role != "user" || len(m.Message.Content) != 1 {
			t.Fatalf("message %s: %v", row, err)
		}
		texts = append(texts, m.Message.Content[0].Text)
	}
	if want := []string{"--go", "Use tabs.\nAnd \"quotes\".", "No, spaces."}; !slices.Equal(texts, want) {
		t.Errorf("Claude Code got %q, want %q", texts, want)
	}
}

// AC-2: words that come between the last command and the result are read in
// one more turn, and the turn after it takes no more.
func TestWordsAtTheEndOfATurnGetOneMore(t *testing.T) {
	t.Parallel()
	w := startWords(t.Context(), t, "FAKECLAUDE_FIXTURE="+fixture(t, "hello.jsonl"), "FAKECLAUDE_LINGER=1s")
	w.until(agent.Text)
	w.say("late", "One more thing.")

	wantKinds(t, w.end(), "text", "result", "words late", "text", "result")
}

// A turn without words ends by itself, though nobody closes the channel.
func TestATurnThatGetsNoWordsEnds(t *testing.T) {
	t.Parallel()
	w := startWords(t.Context(), t, "FAKECLAUDE_FIXTURE="+fixture(t, "hello.jsonl"))
	wantKinds(t, w.end(), "text", "result")
}

// AC-3: a cancelled turn ends with an interrupt, which ends its command too,
// and still says what it used.
func TestCancellingATurnWithWordsInterruptsIt(t *testing.T) {
	t.Parallel()
	for _, unread := range []bool{false, true} {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		w := startWords(ctx, t, "FAKECLAUDE_FIXTURE="+fixture(t, "hello.jsonl"), "FAKECLAUDE_HANG=1")
		w.until(agent.Text)
		if unread {
			// Without a kill these would start another turn.
			w.say("unread", "Wait.")
		}
		began := time.Now()
		cancel()
		got := w.end()
		if took := time.Since(began); took > 4*time.Second {
			t.Errorf("the turn ended after %s, want an interrupt and no kill", took)
		}
		wantKinds(t, got, "text", "error", "error")
		if u := got[1].Usage; u == nil || len(u.Models) != 1 || u.Models[0].Output != 7 {
			t.Errorf("the interrupted turn used %+v", u)
		}
		if last := got[len(got)-1]; !errors.Is(last.Err, context.Canceled) {
			t.Errorf("last event = %+v, want context.Canceled", last)
		}
		if data, _ := os.ReadFile(w.stdin); !strings.Contains(string(data), `"interrupt"`) {
			t.Errorf("no interrupt in the input:\n%s", data)
		}
	}
}

// AC-3: the command ends too when unread words would start another turn and
// the process is killed: Claude Code ends the command only after the result.
func TestCancellingATurnWithUnreadWordsEndsItsCommand(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ticks := filepath.Join(t.TempDir(), "ticks")
	size := func() int {
		data, _ := os.ReadFile(ticks)
		return len(data)
	}
	w := startWords(ctx, t, "FAKECLAUDE_FIXTURE="+fixture(t, "hello.jsonl"),
		"FAKECLAUDE_EXEC=[ \"$FAKECLAUDE_PROMPT\" = --go ] || exit 0; i=0; while [ $i -lt 100 ]; do i=$((i+1)); echo >> '"+filepath.ToSlash(ticks)+"'; sleep 0.1; done")
	for deadline := time.Now().Add(10 * time.Second); size() == 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the command did not start")
		}
	}
	w.say("unread", "Wait.")
	// The words are in the input before the interrupt.
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if data, _ := os.ReadFile(w.stdin); strings.Contains(string(data), "Wait.") {
			break
		} else if time.Now().After(deadline) {
			t.Fatalf("the input has:\n%s", data)
		}
	}
	cancel()
	wantKinds(t, w.end(), "error", "error")
	before := size()
	time.Sleep(time.Second)
	if after := size(); after != before {
		t.Errorf("the command went on after the turn ended: %d lines, then %d", before, after)
	}
}

// AC-3: a session that does not answer the interrupt is killed.
func TestASessionThatIgnoresTheInterruptIsKilled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	w := startWords(ctx, t, "FAKECLAUDE_FIXTURE="+fixture(t, "hello.jsonl"), "FAKECLAUDE_HANG=deaf")
	w.until(agent.Text)
	began := time.Now()
	cancel()
	got := w.end()
	if took := time.Since(began); took < 4*time.Second || took > 9*time.Second {
		t.Errorf("killed after %s, want about 5s", took)
	}
	wantKinds(t, got, "text", "error")
}

// AC-10: the usage of a second result is that of its own turn; modelUsage is
// the sum of the session.
func TestASecondResultHasTheUsageOfItsTurn(t *testing.T) {
	t.Parallel()
	file := fixture(t, "usage-two-results.jsonl")
	outputs := func(file string) []any {
		t.Helper()
		a := claude.New(claude.Options{Command: fakeClaude, Env: []string{"FAKECLAUDE_FIXTURE=" + file}})
		var out []any
		for _, e := range collect(t.Context(), t, a, agent.Task{Prompt: "go", Dir: t.TempDir()}) {
			if e.Usage == nil {
				out = append(out, nil)
				continue
			}
			out = append(out, e.Usage.Models[0].Output)
		}
		return out
	}
	if got := outputs(file); !slices.Equal(got, []any{int64(4), int64(17)}) {
		t.Errorf("output tokens = %v, want 4 and 17", got)
	}
	// An older Claude Code names only the sum, which would count the first
	// turn twice.
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(t.TempDir(), "old.jsonl")
	if err := os.WriteFile(old, []byte(strings.ReplaceAll(string(data), "model_usage_since_last_result", "other")), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := outputs(old); !slices.Equal(got, []any{int64(4), nil}) {
		t.Errorf("without the usage of the turn: %v, want 4 and none", got)
	}
}

// A session that ends by itself without a result ends the turn, although its
// input is still open.
func TestASessionWithWordsThatFailsEndsTheTurn(t *testing.T) {
	t.Parallel()
	w := startWords(t.Context(), t, "FAKECLAUDE_STDERR=no credits left", "FAKECLAUDE_EXIT=1")
	got := w.end()
	wantKinds(t, got, "error")
	if !strings.Contains(got[0].Text, "no credits left") {
		t.Errorf("error = %q", got[0].Text)
	}
}

func TestACommandLineWithWordsHasNoPrompt(t *testing.T) {
	t.Parallel()
	got := claude.New(claude.Options{Command: "claude"}).CommandLine(agent.Task{Prompt: "go", Words: make(chan agent.Words), Model: "opus"})
	want := []string{"claude", "-p", "--input-format", "stream-json", "--replay-user-messages", "--output-format", "stream-json", "--verbose", "--strict-mcp-config", "--model", "opus"}
	if !slices.Equal(got, want) {
		t.Errorf("CommandLine = %q, want %q", got, want)
	}
}
