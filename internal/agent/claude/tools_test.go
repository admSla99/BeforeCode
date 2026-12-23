package claude_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
)

// Issue #260 AC-2 distinguishes offered tools from pre-approved tools.
func TestOfferedToolsCommandLine(t *testing.T) {
	t.Parallel()
	for _, tools := range [][]string{nil, {}, agent.NoTools, {"Bash", "Read", "Grep", "Glob"}} {
		t.Run(strings.Join(tools, ","), func(t *testing.T) {
			t.Parallel()
			record := filepath.Join(t.TempDir(), "args")
			a := claude.New(claude.Options{Command: fakeClaude, Env: []string{"FAKECLAUDE_ARGS=" + record, "FAKECLAUDE_FIXTURE=" + fixture(t, "hello.jsonl")}})
			got := collect(t.Context(), t, a, agent.Task{Prompt: "Reply with exactly: hi", Tools: tools, AllowedTools: []string{"Read"}, Dir: t.TempDir()})
			assertEvents(t, got, []agent.Event{{Kind: agent.Text, Text: "hi", Session: "af62e7a3-81bf-4feb-8823-550215fc2f29"}, {Kind: agent.Result, Text: "hi", Session: "af62e7a3-81bf-4feb-8823-550215fc2f29"}})
			data, err := os.ReadFile(record)
			if err != nil {
				t.Fatal(err)
			}
			_, args, _ := strings.Cut(string(data), "\n")
			want := "-p\n--output-format\nstream-json\n--verbose\n--strict-mcp-config\n"
			if len(tools) > 0 {
				want += "--tools\n" + strings.Join(tools, "\n") + "\n"
			}
			want += "--allowedTools\nRead\n--\nReply with exactly: hi\n"
			if args != want {
				t.Fatalf("arguments = %q, want %q", args, want)
			}
		})
	}
}
