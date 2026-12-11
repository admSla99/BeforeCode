package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"
)

// bfcSplit runs bfc like bfcIn, with stdout and stderr apart.
func bfcSplit(t *testing.T, dir string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := newRootCmd("dev")
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.ExecuteContext(inPlace(t, dir))
	return out.String(), errOut.String(), err
}

// AC-4: bfc answer runs Claude Code with the prompt and the tools of the
// TUI's thread turn, streams its text to stderr and prints the reply the
// agent wrote; the Question is answered then.
func TestAnswerPrintsTheAgentsReply(t *testing.T) {
	t.Parallel()
	dir, short, id, argsFile := grillRepo(t)
	q := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "--ref", "plan.md#AC-1", "-m", "Why EUR?"))
	setEnv(t, "FAKECLAUDE_EXEC", "CLAUDECODE=1 '"+bfcBinary(t)+"' reply "+q+" -m 'Because the shop sells in EUR.'")

	stdout, stderr, err := bfcSplit(t, dir, "answer", q, "--json")
	if err != nil {
		t.Fatalf("bfc answer: %v\n%s%s", err, stdout, stderr)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	reply := message(t, dir, id, got["id"].(string))
	if reply.ReplyTo != q || reply.Agent != "claude-code" || reply.Body != "Because the shop sells in EUR." {
		t.Errorf("reply: %+v", reply)
	}
	if got["reply_to"] != q || got["short_id"] != short || got["agent"] != "claude-code" {
		t.Errorf("JSON: %s", stdout)
	}
	if !strings.Contains(stderr, "hi") {
		t.Errorf("the agent's text is not on stderr: %q", stderr)
	}
	if open := openQuestionIDs(t, dir, short); len(open) != 0 {
		t.Errorf("the Question is still open: %v", open)
	}
	opts, prompt := claudeArgs(t, argsFile)
	if prompt != threadPrompt(ulid.MustParseStrict(q), short) {
		t.Errorf("prompt %q", prompt)
	}
	tools := opts[slices.Index(opts, "--allowedTools")+1:]
	for _, tool := range threadTools {
		if !slices.Contains(tools, tool) {
			t.Errorf("allow list lacks %s: %q", tool, opts)
		}
	}
	// Without --json it prints the ULID of the reply.
	q2 := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "And USD?"))
	setEnv(t, "FAKECLAUDE_EXEC", "CLAUDECODE=1 '"+bfcBinary(t)+"' reply "+q2+" -m 'Later.'")
	stdout, _, err = bfcSplit(t, dir, "answer", q2)
	if err != nil || message(t, dir, id, strings.TrimSpace(stdout)).Body != "Later." {
		t.Errorf("bfc answer: %v\n%s", err, stdout)
	}
}

// AC-5: bfc answer refuses what is no open Question to ai, before any agent
// runs, and fails when the turn ends without a reply or claude is missing.
func TestAnswerRefuses(t *testing.T) {
	t.Parallel()
	dir, short, _, argsFile := grillRepo(t)
	comment := strings.TrimSpace(mustBfc(t, dir, "comment", short, "-m", "Fine."))
	toBen := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ben@example.com", "-m", "Ben?"))
	answered := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "Done?"))
	setEnv(t, "CLAUDECODE", "1")
	mustBfc(t, dir, "reply", answered, "-m", "Yes.")
	setEnv(t, "CLAUDECODE", "")

	for _, c := range []struct{ arg, want string }{
		{"nope", "not the ULID"},
		{"01JD3K8Q2W5V7X9Y0Z1A2B3C4E", "no Message"},
		{comment, "not a Question"},
		{toBen, "not addressed to ai"},
		{answered, "already answered"},
	} {
		if out, err := bfcIn(t, dir, "answer", c.arg); err == nil || !strings.Contains(out, c.want) {
			t.Errorf("bfc answer %s: %v\n%s\nwant %q", c.arg, err, out, c.want)
		}
	}
	if _, err := os.Stat(argsFile); err == nil {
		t.Error("a refused bfc answer ran the agent")
	}

	// The fake agent writes no reply.
	open := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "Why?"))
	if out, err := bfcIn(t, dir, "answer", open); err == nil || !strings.Contains(out, "without a reply") {
		t.Errorf("turn without a reply: %v\n%s", err, out)
	}
	// The agent fails.
	setEnv(t, "FAKECLAUDE_STDERR", "rate limited")
	setEnv(t, "FAKECLAUDE_EXIT", "1")
	if out, err := bfcIn(t, dir, "answer", open); err == nil || !strings.Contains(out, "rate limited") {
		t.Errorf("failed turn: %v\n%s", err, out)
	}
	// No claude command.
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"),
		"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: no-such-claude-bfc-test\n")
	if out, err := bfcIn(t, dir, "answer", open); err == nil || !strings.Contains(out, "no-such-claude-bfc-test") || !strings.Contains(out, "not installed") {
		t.Errorf("missing claude: %v\n%s", err, out)
	}
}
