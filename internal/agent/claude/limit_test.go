package claude_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
)

// The lines of a turn at a limit. That of the event has the shape of
// hello.jsonl; a refusal and what follows it were not seen in Claude Code
// (testdata/README.md).
const (
	refusedResult = `{"type":"result","subtype":"success","is_error":true,"result":"You've hit your limit","session_id":"s1"}`
	goodResult    = `{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"s1"}`
)

func rateLimit(info string) string {
	return `{"type":"rate_limit_event","rate_limit_info":{` + info + `},"session_id":"s1"}`
}

// limitTurn replays the lines as one turn that exits with the code.
func limitTurn(t *testing.T, code string, lines ...string) []agent.Event {
	t.Helper()
	file := filepath.Join(t.TempDir(), "turn.jsonl")
	if err := os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{"FAKECLAUDE_FIXTURE=" + file, "FAKECLAUDE_EXIT=" + code}})
	return collect(t.Context(), t, a, agent.Task{Prompt: "go", Dir: t.TempDir()})
}

// Plan bfc-8dfc AC-8, AC-14: only the top-level status refuses, and its type
// says whether the limit resets by itself.
func TestATurnRefusedAtALimitHasItsCause(t *testing.T) {
	t.Parallel()
	const five = `"status":"rejected","resetsAt":1798294800,"rateLimitType":"five_hour"`
	for name, c := range map[string]struct {
		lines []string
		code  string
		usage bool
		spend bool
		reset bool
	}{
		"five hours":            {[]string{rateLimit(five), refusedResult}, "1", true, false, true},
		"weekly":                {[]string{rateLimit(`"status":"rejected","rateLimitType":"seven_day_opus"`), refusedResult}, "1", true, false, false},
		"without a result":      {[]string{rateLimit(five)}, "1", true, false, true},
		"credits":               {[]string{rateLimit(`"status":"rejected","resetsAt":1798294800,"rateLimitType":"overage"`), refusedResult}, "1", false, true, false},
		"a type of later":       {[]string{rateLimit(`"status":"rejected"`), refusedResult}, "1", false, true, false},
		"only a window":         {[]string{rateLimit(`"status":"allowed","rateLimitType":"five_hour","unifiedWindows":{"seven_day":{"status":"rejected"}}`), refusedResult}, "1", false, false, false},
		"allowed since":         {[]string{rateLimit(five), rateLimit(`"status":"allowed_warning","rateLimitType":"five_hour"`), refusedResult}, "1", false, false, false},
		"an answer since":       {[]string{rateLimit(five), goodResult, refusedResult}, "1", false, false, false},
		"no event":              {[]string{refusedResult}, "1", false, false, false},
		"the cost limit of bfc": {[]string{rateLimit(five), `{"type":"result","subtype":"error_max_budget_usd","is_error":true,"errors":["Reached maximum budget ($1)"],"session_id":"s1"}`}, "1", false, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := limitTurn(t, c.code, c.lines...)
			last := got[len(got)-1]
			if last.Kind != agent.Error || errors.Is(last.Err, agent.ErrUsageLimit) != c.usage || errors.Is(last.Err, agent.ErrSpendLimit) != c.spend {
				t.Fatalf("events = %+v", got)
			}
			var limit *agent.LimitError
			if errors.As(last.Err, &limit) != (c.usage || c.spend) {
				t.Fatalf("cause = %#v", last.Err)
			}
			if c.reset && !limit.Reset.Equal(time.Unix(1798294800, 0)) || limit != nil && !c.reset && !limit.Reset.IsZero() {
				t.Errorf("reset = %v", limit.Reset)
			}
			if c.usage && len(c.lines) > 1 && last.Text != "You've hit your limit" {
				t.Errorf("text = %q, want the message of Claude Code", last.Text)
			}
		})
	}
}

// Plan bfc-8dfc AC-8: the raw event of a refusal is an Event of its own, and
// one that refuses nothing is none.
func TestTheRefusalIsAnEventWithItsLine(t *testing.T) {
	t.Parallel()
	line := rateLimit(`"status":"rejected","rateLimitType":"five_hour","new":"field"`)
	got := limitTurn(t, "0", rateLimit(`"status":"allowed","rateLimitType":"five_hour"`), rateLimit(`"status":"allowed_warning"`), line, goodResult)
	if len(got) != 2 || got[0].Kind != agent.Limit || got[0].Text != line || got[0].Session != "s1" || got[1].Kind != agent.Result {
		t.Errorf("events = %+v", got)
	}
}
