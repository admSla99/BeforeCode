package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/spf13/cobra"
)

// Issue #225 AC-1, AC-2: the adapter reads actual runner JSONL, not raw
// protocol, and ignores a partial append until the record is complete.
func TestTaskRunLines(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "T-1.log")
	data, _ := json.Marshal(logLine{Kind: "text", Text: "Reading checkout\nPayment tests passed"})
	partial := `{"kind":"text","text":"next`
	if err := os.WriteFile(path, append(append(data, '\n'), []byte(partial)...), 0o600); err != nil {
		t.Fatal(err)
	}
	lines, err := readRunLines(path)
	if err != nil || strings.Join(lines, "|") != "Reading checkout|Payment tests passed" {
		t.Fatalf("lines = %v, %v", lines, err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString(` step"}` + "\n")
	_ = f.Close()
	if err != nil {
		t.Fatal(err)
	}
	lines, err = readRunLines(path)
	if err != nil || lines[len(lines)-1] != "next step" {
		t.Fatalf("append = %v, %v", lines, err)
	}
}

// Issue #225 AC-3: stopping one Task releases its Claim with a Handoff,
// while the second session remains claimed in its own worktree.
func TestTaskRunStopOnlySelected(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _ := implementedRepo(t)
	doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,\n  behind the setting.", "- T-2: Separate.\n  after: none", 1)
	writeRef(t, dir, "independent Tasks", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(doc)})
	as(t, dir, janaP)
	mustBfc(t, dir, "approve", short)
	as(t, dir, adaP)
	commit(t, dir)
	setEnv(t, "FAKECLAUDE_HANG", "1")
	ctx, cancel := parallelRunContext(t)
	defer cancel()
	done := goRunner(ctx, t, dir, short)
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("runner cleanup: %v", err)
			}
		case <-time.After(20 * time.Second):
			t.Error("runner cleanup timed out")
		}
	})
	waitSession(t, dir, short, "T-1")
	waitSession(t, dir, short, "T-2")
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, dir))
	p := &tuiPlans{cmd: cmd}
	runs, err := p.TaskRuns(cmd.Context(), short)
	if err != nil {
		t.Fatal(err)
	}
	running := 0
	for _, r := range runs {
		if r.Running {
			running++
		}
		if len(r.Lines) == 0 {
			t.Errorf("%s has no log", r.Task)
		}
	}
	t.Logf("Actual runner: %d running Tasks; JSONL logs contain session output", running)
	if running != 2 {
		t.Fatalf("running = %d", running)
	}
	if err := p.StopTask(context.Background(), short, "T-1"); err != nil {
		t.Fatal(err)
	}
	states := taskStates(t, dir, id)
	if states["T-1"] != core.TaskPaused || states["T-2"] != core.TaskClaimed {
		t.Fatalf("states = %v", states)
	}
	_, h := handoffOf(t, dir, id)
	t.Logf("After stopping T-1: states=%v; Handoff=%q; completed=%v", states, h.Note, h.Done)
	if h.Done || !strings.Contains(h.Note, "stopped") {
		t.Fatalf("handoff = %+v", h)
	}
	if !strings.Contains(mustBfc(t, dir, "worktree", "list"), "T-1") {
		t.Fatal("stopped worktree was removed")
	}
}
