package main

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/store"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// modelsConfig is a version 8 config that runs the fake Claude Code and
// lists models (issue #251).
func modelsConfig(t *testing.T, dir string, models string) {
	t.Helper()
	cfg := "version: 8\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '" + fakeClaude(t) + "'\n"
	if models != "" {
		cfg += "  models: " + models + "\n"
	}
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"), cfg)
}

// modelOf returns the model the fake Claude Code was started with, "" when
// it got no --model.
func modelOf(opts []string) string {
	i := slices.Index(opts, "--model")
	if i < 0 || i+1 >= len(opts) {
		return ""
	}
	return opts[i+1]
}

// Issue #251 AC-3: the Grill, the answers of ai, the plan check and i run on
// the first model of claude.models; without the list they name no model.
func TestGrillTurnRunsOnTheFirstModel(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ models, want string }{{"[sonnet, opus]", "sonnet"}, {"", ""}} {
		dir, short, _, argsFile := grillRepo(t)
		modelsConfig(t, dir, c.models)
		if _, err := runTurn(t, grillIn(t, dir), short, tui.GrillTurn{Kind: tui.TurnAsk}); err != nil {
			t.Fatal(err)
		}
		opts, _ := claudeArgs(t, argsFile)
		if got := modelOf(opts); got != c.want {
			t.Errorf("models %q: the Grill ran on %q, want %q (%q)", c.models, got, c.want, opts)
		}
	}
}

func TestThreadTurnRunsOnTheFirstModel(t *testing.T) {
	t.Parallel()
	dir, short, _, argsFile := grillRepo(t)
	modelsConfig(t, dir, "[opus, sonnet]")
	q := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "Why EUR?"))
	runThreadTurn(t, threadIn(t, dir), context.Background(), q)
	opts, _ := claudeArgs(t, argsFile)
	if got := modelOf(opts); got != "opus" {
		t.Errorf("the answer of ai ran on %q, want opus (%q)", got, opts)
	}
}

func TestImplementRunsOnTheFirstModel(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ models, want string }{{"[sonnet, opus]", "sonnet"}, {"", ""}} {
		dir, short, _, argsFile := implementRepo(t)
		modelsConfig(t, dir, c.models)
		im := implementIn(t, dir)
		r, err := im.Prepare(context.Background(), short)
		if err != nil {
			t.Fatal(err)
		}
		runImplement(t, im, r)
		opts, _ := claudeArgs(t, argsFile)
		if got := modelOf(opts); got != c.want {
			t.Errorf("models %q: i ran on %q, want %q (%q)", c.models, got, c.want, opts)
		}
	}
}

func TestACheckTurnRunsOnTheFirstModel(t *testing.T) {
	t.Parallel()
	dir, short, _ := autoCheckRepo(t, "auto")
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"),
		"version: 8\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '"+fakeClaude(t)+"'\n  models: [haiku, opus]\ncheck:\n  required: true\n  run: auto\n")
	s, err := store.Open(dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	v, err := resolvePlan(context.Background(), s, short)
	if err != nil {
		t.Fatal(err)
	}
	turn, err := newCheckTurn(context.Background(), envOf(t), s, v, 7)
	if err != nil {
		t.Fatal(err)
	}
	if turn.task.Model != "haiku" {
		t.Errorf("the plan check runs on %q, want haiku", turn.task.Model)
	}
}

// Issue #251 AC-4: bfc doctor starts each listed model with the shortest
// turn and reports the one Claude Code refuses; without the list it skips.
func TestDoctorReportsAModelClaudeCodeRefuses(t *testing.T) {
	t.Parallel()
	repo := newLocalRepo(t)
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	setEnv(t, "FAKECLAUDE_REFUSE_MODEL", "nosuch")

	modelsConfig(t, repo, "")
	wantDoctor(t, mustBfc(t, repo, "doctor"), "skip", "claude models", "claude.models")

	modelsConfig(t, repo, "[sonnet, opus]")
	wantDoctor(t, mustBfc(t, repo, "doctor"), "ok", "claude models", "sonnet, opus")

	modelsConfig(t, repo, "[sonnet, nosuch]")
	out, err := bfcIn(t, repo, "doctor")
	if err == nil {
		t.Errorf("doctor succeeded with a refused model:\n%s", out)
	}
	wantDoctor(t, out, "FAIL", "claude models", "1 of 2 models refused")
	if !strings.Contains(out, "nosuch: ") || strings.Contains(out, "sonnet: ") {
		t.Errorf("doctor does not name only the refused model:\n%s", out)
	}
}
