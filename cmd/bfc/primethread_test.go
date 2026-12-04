package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// threadOf asks a Question to ai about ref, has the agent answer it and the
// person ask a follow-up with bfc reply --to ai. It returns the ULIDs of the
// Question, the answer and the follow-up.
func threadOf(t *testing.T, dir, short, ref string) (q, a, f string) {
	t.Helper()
	q = strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "--ref", ref, "-m", "Does AC-1 cover an expired card?"))
	setEnv(t, agentEnv, "1")
	a = strings.TrimSpace(mustBfc(t, dir, "reply", q, "-m", "Yes: an expired card is invalid."))
	setEnv(t, agentEnv, "")
	f = strings.TrimSpace(mustBfc(t, dir, "reply", a, "--to", "ai", "-m", "And a blocked one?"))
	return q, a, f
}

// bfc-mraj AC-2: the skill, the plan's Short ID, title and state, the text
// the ref points to, the whole Thread oldest first with authors and which
// Questions are open, and the command that answers; within 8 kB.
func TestPrimeThreadOfAnOpenQuestionToAI(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	other := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "Another Thread"))
	q, a, f := threadOf(t, dir, short, "plan.md#AC-1")

	out := mustBfc(t, dir, "prime", "thread", f)
	builtIn := strings.SplitN(readFile(t, filepath.Join(repoSkills, "answer-thread", "SKILL.md")), "---\n", 3)[2]
	at := 0
	for _, want := range []string{
		strings.TrimSpace(builtIn),
		"## Plan: " + short + " Payments",
		"- State: draft",
		"plan.md#AC-1",
		"AC-1: An invalid card returns 402.",
		q, "Ada Lovelace <ada@example.com>", "answered", "Does AC-1 cover an expired card?",
		a, "(through claude-code)", "Yes: an expired card is invalid.",
		f, "open Question to ai", "And a blocked one?",
		"bfc reply " + f + " -m",
	} {
		i := strings.Index(out[at:], want)
		if i < 0 {
			t.Fatalf("missing %q after byte %d in\n%s", want, at, out)
		}
		at += i + len(want)
	}
	if strings.Contains(out, other) || strings.Contains(out, "name: answer-thread") {
		t.Errorf("another Thread or the front matter is printed:\n%s", out)
	}
	if len(out) > primeLimit {
		t.Errorf("%d bytes, more than %d", len(out), primeLimit)
	}
}

// bfc-mraj AC-2: the text a ref points to: a section of plan.md, intent.md,
// and the whole plan.md for plan.md or no ref.
func TestPrimeThreadShowsWhatTheRefPointsTo(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	for ref, want := range map[string][]string{
		"plan.md#affected-areas": {"## Affected areas\n\npayments/\n"},
		"intent.md":              {"title: Payments"},
		"plan.md":                {"## Context", "- AC-1: An invalid card"},
		"":                       {"## Context", "- AC-1: An invalid card"},
	} {
		args := []string{"ask", short, "--to", "ai", "-m", "?"}
		if ref != "" {
			args = append(args, "--ref", ref)
		}
		q := strings.TrimSpace(mustBfc(t, dir, args...))
		out := mustBfc(t, dir, "prime", "thread", q)
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("ref %q: missing %q in\n%s", ref, w, out)
			}
		}
		if ref == "plan.md#affected-areas" && strings.Contains(out, "## Out of scope") {
			t.Errorf("ref %q shows more than its section:\n%s", ref, out)
		}
	}
}

// bfc-mraj AC-2: a ULID that is not an open Question to ai prints a note
// and exits 0.
func TestPrimeThreadOfSomethingElseIsANote(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	toAda := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ada@example.com", "-m", "?"))
	q, a, _ := threadOf(t, dir, short, "plan.md")
	for arg, note := range map[string]string{
		toAda:                "not a Question to ai",
		a:                    "not a Question to ai",
		q:                    "already answered",
		ulid.Make().String(): "no Message",
		"bfc-xxxx":           "not the ULID of a Message",
	} {
		out, err := bfcIn(t, dir, "prime", "thread", arg)
		if err != nil || !strings.Contains(out, note) || strings.Contains(out, "bfc reply "+arg) {
			t.Errorf("bfc prime thread %s: %v\n%s", arg, err, out)
		}
	}
}

// bfc-mraj AC-3: the repository's answer-thread skill replaces the
// built-in one.
func TestPrimeThreadUsesTheRepositorysSkill(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	q := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "?"))
	writeFile(t, filepath.Join(dir, ".beforecode", "skills", "answer-thread", "SKILL.md"), "---\nname: answer-thread\n---\n\n# Our own answers\n")
	out := mustBfc(t, dir, "prime", "thread", q)
	if !strings.HasPrefix(out, "# Our own answers\n") || strings.Contains(out, "# Answer a Question to the AI") {
		t.Errorf("the repository's skill does not win:\n%s", out)
	}
}

// bfc-mraj AC-2: a long plan.md and a long Thread stay within 8 kB; the
// Question and the command that answers it are kept.
func TestPrimeThreadStaysWithinTheLimit(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)
	long := validPlan + "\n" + strings.Repeat("A long line of the plan that goes on.\n", 400)
	writeRef(t, dir, "long plan", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(long)})
	last := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "First"))
	for range 12 {
		last = strings.TrimSpace(mustBfc(t, dir, "reply", last, "-m", strings.Repeat("A long reply. ", 80)))
	}
	q := strings.TrimSpace(mustBfc(t, dir, "reply", last, "--to", "ai", "-m", "The last Question"))

	out := mustBfc(t, dir, "prime", "thread", q)
	if len(out) > primeLimit {
		t.Errorf("%d bytes, more than %d", len(out), primeLimit)
	}
	for _, want := range []string{"# Answer a Question to the AI", "The last Question", "bfc reply " + q, "First", "bfc show " + short} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
}
