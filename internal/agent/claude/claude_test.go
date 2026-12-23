package claude_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
)

// fakeClaude is the path of the fake Claude Code built by TestMain.
var fakeClaude string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fakeclaude")
	if err != nil {
		panic(err)
	}
	fakeClaude = filepath.Join(dir, "claude")
	if runtime.GOOS == "windows" {
		fakeClaude += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", fakeClaude, "./testdata/fakeclaude").CombinedOutput(); err != nil {
		panic("building fakeclaude: " + err.Error() + "\n" + string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// fixture returns the absolute path of a recorded stream-json file.
func fixture(t *testing.T, name string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// collect runs a and returns every Event until the channel closes.
func collect(ctx context.Context, t *testing.T, a agent.Agent, task agent.Task) []agent.Event {
	t.Helper()
	events, err := a.Run(ctx, task)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	var got []agent.Event
	timeout := time.After(30 * time.Second)
	for {
		select {
		case e, ok := <-events:
			if !ok {
				return got
			}
			got = append(got, e)
		case <-timeout:
			t.Fatalf("the event channel did not close; got %+v", got)
		}
	}
}

func TestARecordedTurnBecomesTextAndAResultWithTheSession(t *testing.T) {
	t.Parallel()
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{"FAKECLAUDE_FIXTURE=" + fixture(t, "hello.jsonl")}})
	got := collect(t.Context(), t, a, agent.Task{Prompt: "Reply with exactly: hi", Dir: t.TempDir()})
	const session = "af62e7a3-81bf-4feb-8823-550215fc2f29"
	want := []agent.Event{
		{Kind: agent.Text, Text: "hi", Session: session},
		{Kind: agent.Result, Text: "hi", Session: session},
	}
	assertEvents(t, got, want)
}

func assertEvents(t *testing.T, got, want []agent.Event) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d events, want %d:\n got %+v\nwant %+v", len(got), len(want), got, want)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Kind != w.Kind || g.Text != w.Text || g.Session != w.Session || g.Tool != w.Tool || string(g.Input) != string(w.Input) {
			t.Errorf("event %d = %+v, want %+v", i, g, w)
		}
	}
}

func TestAResumedTurnPassesTheSessionToolsAndDirectoryAndReportsTheToolUse(t *testing.T) {
	t.Parallel()
	const session = "af62e7a3-81bf-4feb-8823-550215fc2f29"
	record := filepath.Join(t.TempDir(), "args")
	dir := t.TempDir()
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{
		"FAKECLAUDE_FIXTURE=" + fixture(t, "tool.jsonl"),
		"FAKECLAUDE_ARGS=" + record,
	}})
	got := collect(t.Context(), t, a, agent.Task{
		Prompt:       "Read notes.txt with the Read tool and tell me its first word.",
		Session:      session,
		AllowedTools: []string{"Read", "Bash(bfc show:*)"},
		Dir:          dir,
	})
	answer := "The first word of `notes.txt` is **hello**."
	assertEvents(t, got, []agent.Event{
		{Kind: agent.ToolUse, Tool: "Read", Input: []byte(`{"file_path":"/work/notes.txt"}`), Session: session},
		{Kind: agent.Text, Text: answer, Session: session},
		{Kind: agent.Result, Text: answer, Session: session},
	})
	if got[0].ToolID != "toolu_011hiLm6ThKFG499rmAjZnAt" {
		t.Errorf("tool use id = %q", got[0].ToolID)
	}

	data, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	// The process may name the same directory differently: through a
	// symbolic link (macOS) or by its 8.3 short name (Windows).
	firstLine, gotArgs, _ := strings.Cut(string(data), "\n")
	if !sameDir(t, strings.TrimPrefix(firstLine, "dir="), dir) {
		t.Errorf("claude ran in %s, want %s", firstLine, dir)
	}
	want := "-p\n--output-format\nstream-json\n--verbose\n--strict-mcp-config\n" +
		"--resume\n" + session + "\n" +
		"--allowedTools\nRead\nBash(bfc show:*)\n" +
		"--\nRead notes.txt with the Read tool and tell me its first word.\n"
	if gotArgs != want {
		t.Errorf("claude was started with\n%s\nwant\n%s", gotArgs, want)
	}
}

// sameDir reports whether the paths a and b name the same directory.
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

func TestAFailedRunEndsWithOneErrorNamingTheCause(t *testing.T) {
	t.Parallel()
	stderr, err := os.ReadFile(fixture(t, "badresume.stderr"))
	if err != nil {
		t.Fatal(err)
	}
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{
		"FAKECLAUDE_FIXTURE=" + fixture(t, "badresume.jsonl"),
		"FAKECLAUDE_STDERR=" + string(stderr),
		"FAKECLAUDE_EXIT=1",
	}})
	got := collect(t.Context(), t, a, agent.Task{Prompt: "hi", Session: "00000000-0000-4000-8000-000000000000", Dir: t.TempDir()})
	assertEvents(t, got, []agent.Event{{
		Kind:    agent.Error,
		Text:    "No conversation found with session ID: 00000000-0000-4000-8000-000000000000",
		Session: "00000000-0000-4000-8000-000000000000",
	}})
	if got[0].Err == nil {
		t.Error("the Error Event has no Err")
	}
}

func TestAProcessThatExitsNonZeroWithoutAResultBecomesAnErrorWithItsStderr(t *testing.T) {
	t.Parallel()
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{
		"FAKECLAUDE_STDERR=Invalid API key · Please run /login\n",
		"FAKECLAUDE_EXIT=1",
	}})
	got := collect(t.Context(), t, a, agent.Task{Prompt: "hi", Dir: t.TempDir()})
	assertEvents(t, got, []agent.Event{{Kind: agent.Error, Text: "claude exited with status 1: Invalid API key · Please run /login"}})
}

func TestALineThatIsNotJSONBecomesAnError(t *testing.T) {
	t.Parallel()
	assertEvents(t, runLines(t, "Welcome to Claude Code\n"), []agent.Event{{Kind: agent.Error, Text: `claude printed a line that is not JSON: "Welcome to Claude Code"`}})
}

// runLines runs a turn of the fake whose standard output is lines.
func runLines(t *testing.T, lines string) []agent.Event {
	t.Helper()
	file := filepath.Join(t.TempDir(), "lines.jsonl")
	if err := os.WriteFile(file, []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{"FAKECLAUDE_FIXTURE=" + file}})
	return collect(t.Context(), t, a, agent.Task{Prompt: "hi", Dir: t.TempDir()})
}

// #93: a line of a type the adapter does not read is ignored, even when
// its fields have other types than in the lines it reads, and so is JSON
// that is not an object or has no string type.
func TestLinesOfOtherTypesAreIgnoredWhateverTheirFields(t *testing.T) {
	t.Parallel()
	hello, err := os.ReadFile(fixture(t, "hello.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	const session = "af62e7a3-81bf-4feb-8823-550215fc2f29"
	odd := []string{
		`{"type":"system","subtype":"permission_denied","message":"Bash(cat greet.go) is not allowed","session_id":"` + session + `"}`,
		`{"type":"system","subtype":"status","errors":[{"code":"denied"}],"result":{"ok":false},"is_error":"no","session_id":"` + session + `"}`,
		`{"type":"rate_limit_event","message":["x"],"session_id":7}`,
		`{"type":5}`, `[1]`, `"x"`, `42`, `null`,
	}
	// Between the lines of hello.jsonl: after its first line.
	first, rest, _ := strings.Cut(string(hello), "\n")
	got := runLines(t, first+"\n"+strings.Join(odd, "\n")+"\n"+rest)
	assertEvents(t, got, []agent.Event{
		{Kind: agent.Text, Text: "hi", Session: session},
		{Kind: agent.Result, Text: "hi", Session: session},
	})
}

// #93: an assistant or result line that bfc cannot read is an error that
// says so, not "not JSON".
func TestAnUnreadableAssistantOrResultLineBecomesAnError(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]string{
		`{"type":"result","result":{"text":"hi"}}`: `claude printed a "result" line that bfc cannot read: json: cannot unmarshal object into Go struct field line.result of type string: "{\"type\":\"result\",\"result\":{\"text\":\"hi\"}}"`,
		`{"type":"assistant","session_id":5}`:      `claude printed a "assistant" line that bfc cannot read: json: cannot unmarshal number into Go struct field line.session_id of type string: "{\"type\":\"assistant\",\"session_id\":5}"`,
	} {
		assertEvents(t, runLines(t, line+"\n"), []agent.Event{{Kind: agent.Error, Text: want}})
	}
}

func TestCancellingTheContextStopsTheProcess(t *testing.T) {
	t.Parallel()
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{
		"FAKECLAUDE_FIXTURE=" + fixture(t, "hello.jsonl"),
		"FAKECLAUDE_HANG=1",
	}})
	ctx, cancel := context.WithCancel(t.Context())
	events, err := a.Run(ctx, agent.Task{Prompt: "hi", Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	var got []agent.Event
	for e := range events {
		got = append(got, e)
		if e.Kind == agent.Result {
			cancel() // the fake now sleeps for an hour
		}
	}
	cancel()
	last := got[len(got)-1]
	if last.Kind != agent.Error || !errors.Is(last.Err, context.Canceled) {
		t.Errorf("last event = %+v, want an Error caused by context.Canceled", last)
	}
}

func TestACommandThatDoesNotExistFailsToStart(t *testing.T) {
	t.Parallel()
	a := claude.New(claude.Options{Command: filepath.Join(t.TempDir(), "no-claude")})
	if _, err := a.Run(t.Context(), agent.Task{Prompt: "hi", Dir: t.TempDir()}); err == nil {
		t.Error("Run succeeded")
	}
}

func TestAPromptThatLooksLikeAFlagIsPassedAsThePrompt(t *testing.T) {
	t.Parallel()
	record := filepath.Join(t.TempDir(), "args")
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{"FAKECLAUDE_ARGS=" + record}})
	collect(t.Context(), t, a, agent.Task{Prompt: "--help", Dir: t.TempDir()})
	data, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(data), "\n--\n--help\n") {
		t.Errorf("the prompt does not follow --:\n%s", data)
	}
}

func TestAPermissionModeIsPassedBeforeTheTools(t *testing.T) {
	t.Parallel()
	record := filepath.Join(t.TempDir(), "args")
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{"FAKECLAUDE_ARGS=" + record}})
	collect(t.Context(), t, a, agent.Task{
		Prompt: "go", PermissionMode: "acceptEdits",
		AllowedTools: []string{"Bash(bfc:*)", "Bash(git:*)"}, Dir: t.TempDir(),
	})
	data, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	_, gotArgs, _ := strings.Cut(string(data), "\n")
	want := "-p\n--output-format\nstream-json\n--verbose\n--strict-mcp-config\n" +
		"--permission-mode\nacceptEdits\n" +
		"--allowedTools\nBash(bfc:*)\nBash(git:*)\n" +
		"--\ngo\n"
	if gotArgs != want {
		t.Errorf("claude was started with\n%s\nwant\n%s", gotArgs, want)
	}
}

func TestTheCommandLineIsWhatRunStarts(t *testing.T) {
	t.Parallel()
	a := claude.New(claude.Options{Command: "claude"})
	got := a.CommandLine(agent.Task{Prompt: "go", PermissionMode: "acceptEdits", AllowedTools: []string{"Bash(bfc:*)"}})
	want := []string{"claude", "-p", "--output-format", "stream-json", "--verbose", "--strict-mcp-config", "--permission-mode", "acceptEdits", "--allowedTools", "Bash(bfc:*)", "--", "go"}
	if !slices.Equal(got, want) {
		t.Errorf("CommandLine = %q, want %q", got, want)
	}
}

func TestALongStderrIsCutInTheError(t *testing.T) {
	t.Parallel()
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{
		"FAKECLAUDE_STDERR=" + strings.Repeat("x", 100_000),
		"FAKECLAUDE_EXIT=3",
	}})
	got := collect(t.Context(), t, a, agent.Task{Prompt: "hi", Dir: t.TempDir()})
	if len(got) != 1 || got[0].Kind != agent.Error {
		t.Fatalf("got %+v, want one Error", got)
	}
	if !strings.HasPrefix(got[0].Text, "claude exited with status 3: xxx") || len(got[0].Text) > 5000 {
		t.Errorf("error text of %d bytes starts %.60q", len(got[0].Text), got[0].Text)
	}
}

// Plan bfc-0q9e AC-4: a variable named in Unset does not reach Claude Code,
// even when Env sets it.
func TestUnsetVariablesDoNotReachClaudeCode(t *testing.T) {
	t.Parallel()
	seen := filepath.ToSlash(filepath.Join(t.TempDir(), "seen"))
	a := claude.New(claude.Options{Command: fakeClaude, Unset: []string{"BFC_TEST_DROPPED"}, Env: []string{
		"BFC_TEST_DROPPED=1", "BFC_TEST_KEPT=1",
		"FAKECLAUDE_EXEC=echo \"${BFC_TEST_DROPPED-unset} ${BFC_TEST_KEPT-unset}\" > '" + seen + "'",
	}})
	collect(t.Context(), t, a, agent.Task{Prompt: "hi", Dir: t.TempDir()})
	data, err := os.ReadFile(seen)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(data)); got != "unset 1" {
		t.Errorf("Claude Code saw %q, want %q", got, "unset 1")
	}
}

// Issue #251 AC-2, ADR 0041: a Model is passed as --model, an empty one
// passes no flag.
func TestAModelIsPassedAsTheModelFlag(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		model string
		want  string
	}{
		"named": {"sonnet", "-p\n--output-format\nstream-json\n--verbose\n--strict-mcp-config\n--model\nsonnet\n--\ngo\n"},
		"empty": {"", "-p\n--output-format\nstream-json\n--verbose\n--strict-mcp-config\n--\ngo\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			record := filepath.Join(t.TempDir(), "args")
			a := claude.New(claude.Options{Command: fakeClaude, Env: []string{"FAKECLAUDE_ARGS=" + record}})
			collect(t.Context(), t, a, agent.Task{Prompt: "go", Model: c.model, Dir: t.TempDir()})
			data, err := os.ReadFile(record)
			if err != nil {
				t.Fatal(err)
			}
			_, gotArgs, _ := strings.Cut(string(data), "\n")
			if gotArgs != c.want {
				t.Errorf("claude was started with\n%s\nwant\n%s", gotArgs, c.want)
			}
		})
	}
}

func TestACommandLineNamesTheModel(t *testing.T) {
	t.Parallel()
	a := claude.New(claude.Options{Command: "claude"})
	got := a.CommandLine(agent.Task{Prompt: "go", Model: "opus", PermissionMode: "acceptEdits"})
	want := []string{"claude", "-p", "--output-format", "stream-json", "--verbose", "--strict-mcp-config", "--model", "opus", "--permission-mode", "acceptEdits", "--", "go"}
	if !slices.Equal(got, want) {
		t.Errorf("CommandLine = %q, want %q", got, want)
	}
}

// A model that Claude Code refuses ends the turn with an Error that names it.
func TestAModelThatClaudeRefusesEndsWithAnError(t *testing.T) {
	t.Parallel()
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{"FAKECLAUDE_REFUSE_MODEL=nosuch"}})
	got := collect(t.Context(), t, a, agent.Task{Prompt: "go", Model: "nosuch", Dir: t.TempDir()})
	if len(got) != 1 || got[0].Kind != agent.Error || !strings.Contains(got[0].Text, "nosuch") {
		t.Errorf("events = %+v, want one Error naming nosuch", got)
	}
}

// Plan bfc-p4jw: an Effort is passed as --effort, and no session loads the
// developer's MCP servers.
func TestACommandLineNamesTheEffort(t *testing.T) {
	t.Parallel()
	a := claude.New(claude.Options{Command: "claude"})
	got := a.CommandLine(agent.Task{Prompt: "go", Session: "s1", Model: "opus", Effort: "high", PermissionMode: "dontAsk"})
	want := []string{"claude", "-p", "--output-format", "stream-json", "--verbose", "--strict-mcp-config", "--resume", "s1", "--model", "opus", "--effort", "high", "--permission-mode", "dontAsk", "--", "go"}
	if !slices.Equal(got, want) {
		t.Errorf("CommandLine = %q, want %q", got, want)
	}
}

// Plan bfc-p4jw AC-7: the servers of a Task are the only ones of its session.
func TestACommandLineHasTheMCPServersOfTheTask(t *testing.T) {
	t.Parallel()
	const servers = `{"mcpServers":{"docs":{"command":"docs"}}}`
	got := claude.New(claude.Options{Command: "claude"}).CommandLine(agent.Task{Prompt: "go", MCPConfig: servers})
	want := []string{"claude", "-p", "--output-format", "stream-json", "--verbose", "--strict-mcp-config", "--mcp-config", servers, "--", "go"}
	if !slices.Equal(got, want) {
		t.Errorf("CommandLine = %q, want %q", got, want)
	}
}
