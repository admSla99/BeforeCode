package claude_test

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
)

// lastEvent replays fixture file as the turn t and returns the last Event.
func lastEvent(t *testing.T, file string, task agent.Task) agent.Event {
	t.Helper()
	task.Dir = t.TempDir()
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{"FAKECLAUDE_FIXTURE=" + file}})
	got := collect(t.Context(), t, a, task)
	if len(got) == 0 {
		t.Fatal("no events")
	}
	for _, e := range got[:len(got)-1] {
		if e.Usage != nil {
			t.Errorf("%s event has a usage: %+v", e.Kind, e.Usage)
		}
	}
	return got[len(got)-1]
}

func wantUsage(t *testing.T, got *agent.Usage, want agent.Usage) {
	t.Helper()
	if got == nil || got.Duration != want.Duration || !slices.Equal(got.Models, want.Models) {
		t.Errorf("usage = %+v, want %+v", got, want)
	}
}

// bfc-h5m2 AC-1: the Result of a new session has the tokens and the cost of
// each model of the turn, the helper model included, and its duration.
func TestAResultHasTheUsageOfEachModel(t *testing.T) {
	t.Parallel()
	e := lastEvent(t, fixture(t, "usage-new.jsonl"), agent.Task{Prompt: "go"})
	if e.Kind != agent.Result {
		t.Fatalf("event = %+v, want a Result", e)
	}
	wantUsage(t, e.Usage, agent.Usage{Duration: 2020 * time.Millisecond, Models: []agent.ModelUsage{
		{Model: "claude-haiku-5-5", Input: 1235, Output: 18, CostUSD: 0.0001325},
		{Model: "claude-sonnet-5-6", Input: 2, CacheRead: 17405, CacheWrite: 21693, Output: 164, CostUSD: 0.0901565},
	}})
}

// bfc-h5m2 AC-2: in a resumed session the usage is that of the turn, not the
// sum of the conversation that total_cost_usd and modelUsage hold.
func TestAResumedTurnHasTheUsageOfThatTurnAlone(t *testing.T) {
	t.Parallel()
	file := fixture(t, "usage-resumed.jsonl")
	e := lastEvent(t, file, agent.Task{Prompt: "go", Session: "17d34fb6-0384-4155-9dfe-d9a760a3cbc2"})
	wantUsage(t, e.Usage, agent.Usage{Duration: 587 * time.Millisecond, Models: []agent.ModelUsage{
		{Model: "claude-haiku-5-5", Input: 2, CacheRead: 976, CacheWrite: 179, Output: 4, CostUSD: 4.776e-05},
	}})

	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	var result map[string]any
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &result); err != nil {
		t.Fatal(err)
	}
	if total := result["total_cost_usd"].(float64); math.Abs(total-0.00031716) > 1e-9 || e.Usage == nil || e.Usage.Models[0].CostUSD >= total {
		t.Errorf("total_cost_usd = %v, usage = %+v; want the turn to cost less than the session", total, e.Usage)
	}

	// An older Claude Code names no usage of the turn alone. Of a new
	// session modelUsage is the turn; of a resumed one it is unknown.
	delete(result, "model_usage_since_last_result")
	old, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	oldFile := filepath.Join(t.TempDir(), "old.jsonl")
	if err := os.WriteFile(oldFile, append(old, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	if e := lastEvent(t, oldFile, agent.Task{Prompt: "go", Session: "x"}); e.Kind != agent.Result || e.Usage != nil {
		t.Errorf("a resumed turn of an older Claude Code: %+v, usage %+v; want a Result without usage", e, e.Usage)
	}
	if e := lastEvent(t, oldFile, agent.Task{Prompt: "go"}); e.Usage == nil || len(e.Usage.Models) != 1 || e.Usage.Models[0].CacheWrite != 1155 {
		t.Errorf("a new turn of an older Claude Code: usage = %+v, want modelUsage", e.Usage)
	}
}

// bfc-h5m2 AC-3: a turn that failed with a result line has its usage.
func TestAFailedTurnHasTheUsageOfItsResultLine(t *testing.T) {
	t.Parallel()
	e := lastEvent(t, fixture(t, "usage-failed.jsonl"), agent.Task{Prompt: "go"})
	if e.Kind != agent.Error || !strings.Contains(e.Text, "no-such-model") {
		t.Fatalf("event = %+v, want an Error that names the model", e)
	}
	wantUsage(t, e.Usage, agent.Usage{Duration: 934 * time.Millisecond, Models: []agent.ModelUsage{
		{Model: "claude-haiku-5-5", Input: 1235, Output: 17, CostUSD: 0.00013199999999999998},
	}})
}

// A result line without any usage, as in a hand-written answer, reports
// none, which is not the same as a usage of zero.
func TestAResultWithoutUsageReportsNone(t *testing.T) {
	t.Parallel()
	if e := lastEvent(t, fixture(t, "review-pass.jsonl"), agent.Task{Prompt: "go"}); e.Kind != agent.Result || e.Usage != nil {
		t.Errorf("event = %+v, usage = %+v; want a Result without usage", e, e.Usage)
	}
}

// bfc-1716 AC-10: a turn that --max-budget-usd ended is told from every other
// failure, and has what it cost.
func TestATurnAtItsCostLimitHasItsOwnCause(t *testing.T) {
	t.Parallel()
	a := claude.New(claude.Options{Command: fakeClaude, Env: []string{"FAKECLAUDE_FIXTURE=" + fixture(t, "usage-limit.jsonl"), "FAKECLAUDE_EXIT=1"}})
	got := collect(t.Context(), t, a, agent.Task{Prompt: "go", Dir: t.TempDir(), MaxCostUSD: 0.0001})
	if len(got) != 2 || got[0].Kind != agent.Error || !errors.Is(got[0].Err, agent.ErrMaxCost) || !strings.Contains(got[0].Text, "maximum budget") {
		t.Fatalf("events = %+v, want the two errors of the limit", got)
	}
	wantUsage(t, got[0].Usage, agent.Usage{Duration: 971 * time.Millisecond, Models: []agent.ModelUsage{
		{Model: "claude-haiku-5-5", Input: 1225, CacheRead: 2667, CacheWrite: 4896, Output: 22, CostUSD: 0.00113937},
	}})
	wantUsage(t, got[1].Usage, agent.Usage{Duration: 5 * time.Millisecond})
	if e := lastEvent(t, fixture(t, "usage-failed.jsonl"), agent.Task{Prompt: "go"}); errors.Is(e.Err, agent.ErrMaxCost) {
		t.Errorf("another failure has the cause of the limit: %+v", e)
	}
	for limit, want := range map[float64]string{5: "5", 0.01: "0.01", 0.000001: "0.000001"} {
		if line := strings.Join(a.CommandLine(agent.Task{MaxCostUSD: limit, Prompt: "go"}), " "); !strings.Contains(line, "--strict-mcp-config --max-budget-usd "+want+" -- go") {
			t.Errorf("a limit of %v: %s", limit, line)
		}
	}
	if line := a.CommandLine(agent.Task{Prompt: "go"}); slices.Contains(line, "--max-budget-usd") {
		t.Errorf("without a limit: %q", line)
	}
}
