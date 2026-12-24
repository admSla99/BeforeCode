package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/agent/claude"
)

// refusedBeside runs an ask that must be refused without writing, and
// returns what it printed.
func refusedBeside(t *testing.T, dir string, args ...string) string {
	t.Helper()
	tip := gitIn(t, dir, "rev-parse", plansRef)
	out, err := bfcIn(t, dir, append([]string{"ask"}, args...)...)
	if err == nil {
		t.Fatalf("bfc ask %v was not refused: %s", args, out)
	}
	if got := gitIn(t, dir, "rev-parse", plansRef); got != tip {
		t.Fatalf("the refused bfc ask %v wrote to the plans", args)
	}
	return out
}

// Plan bfc-sq6g AC-7: the First mate does not ask what an agent already asks
// the same person about the same part, unless it names each such Question.
func TestAskRefusesTheFirstMateAnOpenQuestion(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, id := newPlan(t, dir, "Payments")
	setEnv(t, agentEnv, "1")
	ask := func(args ...string) string {
		t.Helper()
		return strings.TrimSpace(mustBfc(t, dir, append([]string{"ask", short, "--to", "ada@example.com"}, args...)...))
	}
	q1 := ask("--ref", "plan.md#AC-1", "-m", "Which currency?\nEUR is used today.")
	q2 := ask("-m", "Who pays the fee?")
	asFirstmate(t, true)
	again := []string{short, "--to", "ada@example.com", "--ref", "plan.md#AC-1", "-m", "Is EUR enough?"}

	out := refusedBeside(t, dir, again...)
	for _, want := range []string{q1, "plan.md#AC-1", "Which currency?", q2, "Who pays the fee?", "--ref", "--beside " + q1 + " --beside " + q2} {
		if !strings.Contains(out, want) {
			t.Errorf("the refusal lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "EUR is used today.") {
		t.Errorf("the refusal has more than the first line:\n%s", out)
	}
	if out := refusedBeside(t, dir, append(again, "--beside", q1)...); !strings.Contains(out, q2) {
		t.Errorf("the refusal does not name the missing %s:\n%s", q2, out)
	}

	q3 := strings.TrimSpace(mustBfc(t, dir, append([]string{"ask"}, append(again, "--beside", q1, "--beside", strings.ToLower(q2))...)...))
	if m := message(t, dir, id, q3); m.Body != "Is EUR enough?" {
		t.Errorf("written: %+v", m)
	}
}

// AC-8: the First mate may ask about another part, another person, ai, and
// again after the answer; a Task's and a person's Question is never refused.
func TestAskRefusesNothingElse(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, _ := newPlan(t, dir, "Payments")
	setEnv(t, agentEnv, "1")
	first := []string{"ask", short, "--to", "ada@example.com", "--ref", "plan.md#AC-1", "-m", "Which currency?"}
	q := strings.TrimSpace(mustBfc(t, dir, first...))
	setEnv(t, runEnv, short+"/T-1")
	setEnv(t, claude.StartedEnv, "1")
	repeat := strings.TrimSpace(mustBfc(t, dir, first...))

	asFirstmate(t, true)
	refusedBeside(t, dir, first[1:]...)
	mustBfc(t, dir, "ask", short, "--to", "ada@example.com", "--ref", "plan.md#AC-2", "-m", "Which fee?")
	mustBfc(t, dir, "ask", short, "--to", "jana@example.com", "--ref", "plan.md#AC-1", "-m", "Which currency?")
	mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "Which currency?")
	mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "Which currency?")
	asFirstmate(t, false)

	mustBfc(t, dir, first...) // a person
	answer(t, dir, q)
	answer(t, dir, repeat)
	asFirstmate(t, true)
	mustBfc(t, dir, first...)
}

// AC-8: the Grill the First mate starts inherits its BFC_RUN, and still
// records a round of several Questions about one part.
func TestGrillOfTheFirstMateAsksAWholeRound(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := grillRepo(t)
	asFirstmate(t, true)
	setEnv(t, "FAKECLAUDE_EXEC", agentScript(t, short, []string{`-m "Which cards fail?"`, `-m "Who pays the fee?"`}, filepath.Join(t.TempDir(), "plan.md")))

	out, progress, err := bfcGrill(t, dir, short, "--json")
	if err != nil {
		t.Fatalf("%v\n%s", err, progress)
	}
	if res := decodeGrill(t, out); len(res.Questions) != 2 {
		t.Errorf("the round has %d Questions, want 2: %s", len(res.Questions), out)
	}
}

// AC-9: the skill tells the First mate not to repeat an open Question.
func TestPrimeFirstmateSaysNotToRepeatAnOpenQuestion(t *testing.T) {
	t.Parallel()
	dir, _, _, _, _ := firstmateClone(t)
	out := mustBfc(t, dir, "prime", "firstmate")
	for _, want := range []string{"already open", "--beside"} {
		if !strings.Contains(out, want) {
			t.Errorf("bfc prime firstmate lacks %q:\n%s", want, out)
		}
	}
	if len(out) > primeLimit {
		t.Errorf("%d bytes, more than %d", len(out), primeLimit)
	}
}
