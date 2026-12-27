package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Issue #326, plan bfc-1716 T-4: the First mate starts a crewmate for a
// question on the developer's words, and hears what it found.

// turns are the prompts that the First mate got.
func (r questionRepo) turns() []string {
	r.t.Helper()
	if !isFile(r.argLog) {
		return nil
	}
	var out []string
	for _, i := range invocations(r.t, r.argLog) {
		if strings.EqualFold(filepath.ToSlash(i.dir), filepath.ToSlash(realPath(r.dir))) {
			out = append(out, i.prompt)
		}
	}
	return out
}

// firstmate makes the turns of the First mate run mate, and those of every
// crewmate run crew.
func (r questionRepo) firstmate(mate, crew string) {
	r.t.Helper()
	r.script(`if [ "$BFC_RUN" = firstmate ]; then ` + mate + `
exit 0; fi; ` + crew)
}

// wake runs bfc firstmate wake and returns what the turn was told, "" when
// nothing woke it.
func (r questionRepo) wake() string {
	r.t.Helper()
	before := len(r.turns())
	out := strings.TrimSpace(r.must("firstmate", "wake", "--json"))
	all := r.turns()
	if out == asleep || len(all) == before {
		if out != asleep || len(all) != before {
			r.t.Errorf("wake said %s after %d turns", out, len(all)-before)
		}
		return ""
	}
	return all[len(all)-1]
}

// AC-7: the First mate starts one only with whole sentences of the message that
// its turn answers. Its gate lets it start, read and close one, and not allow
// more.
func TestTheFirstMateSpawnsOnlyInTheDevelopersWords(t *testing.T) {
	t.Parallel()
	const spawn = `$BFC crew spawn --goal 'Why does CI fail?' --words `
	log := `>> "$GATES/spawn" 2>&1`
	r := newQuestionRepo(t, "true")
	said := func() string { t.Helper(); return readFile(t, filepath.Join(r.gates, "spawn")) }
	d := r.runDir()

	r.firstmate(spawn+`'Look at why CI fails.' `+log, reportsAnswer)
	r.must("firstmate", "-m", "Good morning! Look at why CI fails. Then we talk.")
	ids := d.questionIDs()
	if len(ids) != 1 {
		t.Fatalf("the words of the message started %q:\n%s", ids, said())
	}
	if q := r.becomes(ids[0], crewAnswered); q.Words != "Look at why CI fails." {
		t.Errorf("words = %q", q.Words)
	}
	for _, c := range []struct{ mate, message, want string }{
		{spawn + `'Look at why CI'`, "Look at why CI fails.", "whole sentences"},
		{spawn + `'Yes, look.'`, "What is new?", "did not write"},
		{spawn + `'Look at why CI fails.'`, "What is new?", "in the message of this turn"}, // an older message
		{`$BFC crew allow ` + ids[0], "Allow it more.", "for people"},
	} {
		r.firstmate(c.mate+" "+log+" || true", reportsAnswer)
		r.must("firstmate", "-m", c.message)
		if got := said(); !strings.Contains(got, c.want) || len(d.questionIDs()) != 1 {
			t.Errorf("%s after %q: %d crewmates, want an error with %q:\n%s", c.mate, c.message, len(d.questionIDs()), c.want, got)
		}
	}
	// In a wake nobody asked for one: only the words are missing.
	r.firstmate("true", `$BFC crew report stuck -m 'Which log?'`)
	r.steer(ids[0], "And the lint?")
	r.becomes(ids[0], crewStuck)
	r.firstmate(spawn+`'Look at why CI fails.' `+log+" || true", reportsAnswer)
	if r.wake() == "" {
		t.Fatal("a stuck question did not wake")
	}
	if got := said(); !strings.Contains(got, "no message of the developer started this turn") || len(d.questionIDs()) != 1 {
		t.Errorf("a wake started one: %q\n%s", d.questionIDs(), got)
	}

	mayRun(t, r.dir, map[string]string{
		`bfc crew spawn --goal "Why does /tmp fill up?" --words "Look at /tmp."`: "",
		"bfc crew show crew-ab12":                    "",
		"bfc crew close crew-ab12":                   "",
		"bfc crew allow crew-ab12":                   "is not one of its commands",
		"bfc crew work crew-ab12":                    "is not one of its commands",
		"bfc config set crewmate.max_cost 100":       "is not one of its commands",
		"bfc crew spawn --goal x --words y; go test": "is not one of its commands",
		// With the real one the First mate offered a plan until the refusal named the way.
		"./check.sh": "To find something out with another command, it starts a crewmate for the question: bfc crew spawn",
	})
}

// AC-8: an answer and a stuck report wake the First mate once each, with the
// whole report. It helps a stuck one once; one that it does not help stays
// stuck. The report of the limit wakes nobody.
func TestTheReportsOfAQuestionWakeTheFirstMate(t *testing.T) {
	t.Parallel()
	r := newQuestionRepo(t, "true")
	r.must("firstmate", "-m", "Good morning.") // its first snapshot
	r.firstmate("true", reportsAnswer)
	id := r.spawn()
	r.becomes(id, crewAnswered)
	told := r.wake()
	for _, want := range []string{"Crewmate " + id + " (“Why does CI fail?”) reports answer, how sure: medium: The cache is stale.", "## Evidence", "ci.yml:12", "## Not checked", "Tell the developer the answer and how sure it is"} {
		if !strings.Contains(told, want) {
			t.Errorf("the turn is not told %q:\n%s", want, told)
		}
	}
	if told := r.wake(); told != "" {
		t.Errorf("the same answer woke again:\n%s", told)
	}

	// Stuck, helped once in the wake, and stuck again.
	r.firstmate(`$BFC crew steer `+id+` -m 'See ci.yml.' >> "$GATES/steer" 2>&1 || true`, `$BFC crew report stuck -m 'Which log?

I tried two.'`)
	r.steer(id, "And the lint?")
	r.becomes(id, crewStuck)
	n := len(r.show(id).Reports)
	if told := r.wake(); !strings.Contains(told, "reports stuck: Which log?") || !strings.Contains(told, "I tried two.") || !strings.Contains(told, "Help it once") {
		t.Errorf("a stuck one: told\n%s", told)
	}
	for len(r.show(id).Reports) == n { // it was helped, and is stuck again
	}
	r.becomes(id, crewStuck)
	if told := r.wake(); !strings.Contains(told, "You helped it once already") {
		t.Errorf("stuck again: told\n%s", told)
	}
	if got := readFile(t, filepath.Join(r.gates, "steer")); !strings.Contains(got, "you helped "+id+" once already") {
		t.Errorf("a second help in a wake: %s", got)
	}
	if q := r.show(id); q.State != crewStuck {
		t.Errorf("without help it is %s", q.State)
	}
	if told := r.wake(); told != "" {
		t.Errorf("the same stuck report woke again:\n%s", told)
	}

	// Words of the developer give a new attempt; the limit is told, not woken for.
	setLimit(t, r.dir, "0.01")
	r.firstmate("true", reportsAnswer)
	refusedWith(t, r.dir, []string{"crew", "steer", id, "-m", "Go on."}, "bfc crew allow "+id)
	r.must("crew", "allow", id)
	r.becomes(id, crewStopped)
	if told := r.wake(); told != "" {
		t.Errorf("the limit woke:\n%s", told)
	}
	r.must("firstmate", "-m", "How is it?")
	all := r.turns()
	if told := all[len(all)-1]; !strings.Contains(told, id+" (“Why does CI fail?”) reports limit: It reached its cost limit") || !strings.Contains(told, "waits for the developer, not for you") {
		t.Errorf("the next turn is told:\n%s", told)
	}
	if in := inboxOf(t, r.dir); len(in.Blocked)+len(in.Questions) != 0 {
		t.Errorf("a question is in the Inbox: %+v", in)
	}
}

// AC-8: the skill says when to start one, that a change needs a plan, and what
// to tell the developer.
func TestTheFirstmateSkillOnAQuestion(t *testing.T) {
	t.Parallel()
	skill := firstmateSkillBody(t)
	for _, want := range []string{
		"`bfc crew spawn --goal", "--words \"<their sentence>\"", "no plan and no short read has it", "Never start one for a change: for \"fix it\" offer a plan",
		"tell the developer the answer and how sure it is", "say why it is stuck", "`bfc crew close <crew-ID>` when the developer goes on to something else", "Only the developer lets a crewmate at its cost limit go on",
		"Only when the developer asks: `bfc crew resume --words", // plan bfc-8dfc AC-13
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("the skill lacks %q", want)
		}
	}
}
