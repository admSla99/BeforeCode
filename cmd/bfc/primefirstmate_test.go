package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// firstmateSkillBody is the built-in firstmate skill without its front
// matter, as bfc prime firstmate prints it.
func firstmateSkillBody(t *testing.T) string {
	t.Helper()
	return strings.TrimSpace(strings.SplitN(readFile(t, filepath.Join(repoSkills, "firstmate", "SKILL.md")), "---\n", 3)[2])
}

// firstmateClone is the claimed plan "Payments" (in progress, Ada holds T-1)
// with three more plans: "Search", Ada's draft with an open Question to ai
// and one to her from Jana; "Old", Ada's plan that she closed; and "Jana's
// idea", which is Jana's and which Ada has no Claim on. Ada is the git author.
func firstmateClone(t *testing.T) (dir, payments, search, old, jana string) {
	t.Helper()
	dir, payments, _ = claimedPlan(t)
	search, _ = newPlan(t, dir, "Search")
	mustBfc(t, dir, "ask", search, "--to", "ai", "-m", "Which index?")
	old, _ = newPlan(t, dir, "Old")
	mustBfc(t, dir, "close", old)
	as(t, dir, janaP)
	jana, _ = newPlan(t, dir, "Jana's idea")
	mustBfc(t, dir, "ask", search, "--to", "ada@example.com", "-m", "Which currency?")
	as(t, dir, adaP)
	return dir, payments, search, old, jana
}

// #261 AC-1: the skill, the git author, each plan the developer authors or
// holds a Claim on that is not done or closed with its state and what it
// waits for, the items of bfc inbox --json and the runner's plans; within 8 kB.
func TestPrimeFirstmatePrintsTheSkillAndTheDevelopersContext(t *testing.T) {
	t.Parallel()
	dir, payments, search, old, jana := firstmateClone(t)
	d := runDirIn(t, dir)
	lock, _, err := d.acquire(os.Getpid(), staleAfter)
	if err != nil || lock == nil {
		t.Fatalf("lock: %v", err)
	}
	t.Cleanup(lock.release)
	if err := d.writeState(planState{ShortID: payments, State: runRunning, Message: "working T-2"}); err != nil {
		t.Fatal(err)
	}

	out := mustBfc(t, dir, "prime", "firstmate")

	at := 0
	for _, want := range []string{
		firstmateSkillBody(t),
		"Ada Lovelace <ada@example.com>",
		"- " + search + " Search (draft): waits for 1 open Question to ai, 1 open Question to ada@example.com (your developer)",
		"- " + payments + " Payments (in-progress): waits for 0/2 Tasks completed; ada@example.com to finish T-1, a Claim on T-2",
		"## The runner",
		"- " + payments + " Payments: running: working T-2",
		"## Inbox",
		"```json",
		`"short_id":"` + search + `"`,
		`"body":"Which currency?"`,
	} {
		i := strings.Index(out[at:], want)
		if i < 0 {
			t.Fatalf("missing %q after byte %d in\n%s", want, at, out)
		}
		at += i + len(want)
	}
	for _, not := range []string{"name: firstmate", old + " Old", jana, "Jana's idea"} {
		if strings.Contains(out, not) {
			t.Errorf("the output has %q:\n%s", not, out)
		}
	}
	// bfc-4m57 AC-6: the form that the shell gate lets pass.
	if want := "bfc edit <id> --intent --stdin <<'EOF'"; !strings.Contains(out, want) {
		t.Errorf("the skill does not show %q", want)
	}
	if len(out) > primeLimit {
		t.Errorf("%d bytes, more than %d", len(out), primeLimit)
	}
}

// #261 AC-1: the Inbox block holds what bfc inbox --json prints.
func TestPrimeFirstmateInboxIsTheInboxJSON(t *testing.T) {
	t.Parallel()
	dir, _, search, _, _ := firstmateClone(t)
	out := mustBfc(t, dir, "prime", "firstmate")
	_, block, _ := strings.Cut(out, "## Inbox")
	_, block, _ = strings.Cut(block, "```json\n")
	block, _, _ = strings.Cut(block, "```")
	var got, want inboxJSON
	if err := json.Unmarshal([]byte(block), &got); err != nil {
		t.Fatalf("%v\n%s", err, block)
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "inbox", "--json")), &want); err != nil {
		t.Fatal(err)
	}
	if len(want.Questions) != 1 || want.Questions[0].ShortID != search {
		t.Fatalf("the fixture's Inbox = %+v", want)
	}
	gotJSON, _ := json.Marshal(got)
	wantJSON, _ := json.Marshal(want)
	if string(gotJSON) != string(wantJSON) {
		t.Errorf("Inbox in prime:\n%s\nbfc inbox --json:\n%s", gotJSON, wantJSON)
	}
}

// #261 AC-1: a plan of someone else with a Claim of the developer is listed
// with its author.
func TestPrimeFirstmateListsAPlanHeldByAClaim(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	as(t, dir, benP)
	mine, _ := approvedTwoTasks(t, dir, "Ben's payments")
	as(t, dir, benP)
	mustBfc(t, dir, "claim", mine, "T-1")
	as(t, dir, adaP)
	mustBfc(t, dir, "claim", mine, "T-2")

	out := mustBfc(t, dir, "prime", "firstmate")
	if !strings.Contains(out, "- "+mine+" Ben's payments (in-progress, by ben@example.com): waits for 0/2 Tasks completed; ben@example.com to finish T-1, ada@example.com to finish T-2") {
		t.Errorf("the plan Ada holds a Claim on is not listed:\n%s", out)
	}
}

// #261 AC-1, ADR 0044 decision 2: a repository's copy of the skill wins over
// the built-in one.
func TestPrimeFirstmateRepositoryCopyWins(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	writeFile(t, filepath.Join(dir, ".beforecode", "skills", "firstmate", "SKILL.md"), "---\nname: firstmate\n---\n\n# Our own first mate\n")

	out := mustBfc(t, dir, "prime", "firstmate")
	if !strings.HasPrefix(out, "# Our own first mate\n") || strings.Contains(out, "## What you never do") {
		t.Errorf("the repository's copy does not win:\n%s", out)
	}
	if !strings.Contains(out, "## Their plans") || !strings.Contains(out, "None.") {
		t.Errorf("no context after the skill:\n%s", out)
	}
}

// #261 AC-1: what does not fit in 8 kB is cut, never what waits on the
// developer: a long copy of the skill, many plans and many Questions.
func TestPrimeFirstmateStaysWithin8kB(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	writeFile(t, filepath.Join(dir, ".beforecode", "skills", "firstmate", "SKILL.md"), "# Long\n\n"+strings.Repeat("A rule that goes on and on.\n", 600))
	for i := 0; i < 12; i++ {
		short, _ := newPlan(t, dir, "A plan with a rather long title that goes on and on and on "+strings.Repeat("x", 80))
		as(t, dir, janaP)
		for j := 0; j < 3; j++ {
			mustBfc(t, dir, "ask", short, "--to", "ada@example.com", "-m", strings.Repeat("Which one do you mean? ", 60))
		}
		as(t, dir, adaP)
	}

	out := mustBfc(t, dir, "prime", "firstmate")
	if len(out) > primeLimit {
		t.Fatalf("%d bytes, more than %d", len(out), primeLimit)
	}
	for _, want := range []string{"The skill is cut here", "- … and 4 more: `bfc list --json`", "```json\n", "item", "left out here: run `bfc inbox --json`"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	_, block, _ := strings.Cut(out, "```json\n")
	block, _, _ = strings.Cut(block, "```")
	var in inboxJSON
	if err := json.Unmarshal([]byte(block), &in); err != nil || len(in.Questions) == 0 {
		t.Errorf("the Inbox block is not valid JSON with Questions: %v\n%s", err, block)
	}
}

// #261 AC-4: like bfc prime it never fails: without a Plans ref it says how
// to set one up and exits 0, outside a repository too.
func TestPrimeFirstmateWithoutAPlansRef(t *testing.T) {
	t.Parallel()
	dir, _ := newClone(t)
	out, err := bfcIn(t, dir, "prime", "firstmate")
	if err != nil {
		t.Fatalf("it failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, firstmateSkillBody(t)) || !strings.Contains(out, "## Setup\n\n"+errNotInitialised.Error()) {
		t.Errorf("no skill and set-up note:\n%s", out)
	}

	outside := t.TempDir()
	out, err = bfcIn(t, outside, "prime", "firstmate")
	if err != nil || !strings.Contains(out, "## Setup") {
		t.Errorf("outside a repository: %v\n%s", err, out)
	}
}

// #261 AC-2, AC-3: the skill holds the rules of ADR 0044 decisions 3 and 4:
// what the First mate does, and the commands it never runs.
func TestFirstmateSkillHoldsTheRulesOfADR0044(t *testing.T) {
	t.Parallel()
	skill := firstmateSkillBody(t)
	do, never, ok := strings.Cut(skill, "## What you never do")
	if !ok {
		t.Fatal("the skill has no section What you never do")
	}
	for _, want := range []string{
		"at most three sentences",
		"`bfc ask <id>", "--option", "--recommend",
		"`bfc new --no-edit", "`bfc edit <id> --intent --stdin`", "word for word", "`## The ask`",
		"`bfc grill <id>`",
		"`bfc approve <id> --words", "ask which one", "the ID, the title and the goal",
		"`Read`, `Grep` and `Glob`",
		"`git status`, `log`, `diff` and `show`", "`gh run view <run> --log-failed | tail -n 40`", "`bfc usage`", "`head`, `tail`, `grep` or `wc`", "Never cut `bfc show` or `bfc inbox`", // plan bfc-p4jw
		"`.agents/skills/<name>/SKILL.md`", "The developer's words go into the Intent", "once the merged file is in the developer's checkout", "only when the message of this turn lists it at its end",
		"`bfc run <id> --background`", "as soon as a plan the developer authors is `approved`", "Never on a `draft` or a plan `in-review`",
	} {
		if !strings.Contains(do, want) {
			t.Errorf("What you do lacks %q", want)
		}
	}
	for _, want := range []string{"Take a Gate that no message of your developer asks for", "\"OK\" or \"looks good\"", "`acknowledge`", "`bfc start`", "`bfc claim`", "`bfc handoff`", "Reply to a Question addressed to your developer"} {
		if !strings.Contains(never, want) {
			t.Errorf("What you never do lacks %q", want)
		}
	}
}

// bfc prime firstmate takes no argument.
func TestPrimeFirstmateRefusesAnArgument(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	if _, err := bfcIn(t, dir, "prime", "firstmate", "bfc-abcd"); err == nil {
		t.Error("an argument was accepted")
	}
}

// #261 AC-1 with #265: when the Inbox does not fit, a Submit item is left
// out like any other item; the longest list loses its last item first.
func TestInboxBlockDropsSubmitItems(t *testing.T) {
	t.Parallel()
	in := inboxJSON{Submits: []inboxSubmitJSON{{inboxPlanJSON: inboxPlanJSON{ShortID: "bfc-0001"}}, {inboxPlanJSON: inboxPlanJSON{ShortID: "bfc-0002"}}}, Reviews: []inboxPlanJSON{{ShortID: "bfc-0003"}}}
	if !in.dropLast() || len(in.Submits) != 1 || in.Submits[0].ShortID != "bfc-0001" || len(in.Reviews) != 1 {
		t.Fatalf("after one drop: submits %+v, reviews %+v", in.Submits, in.Reviews)
	}
	second, third := in.dropLast(), in.dropLast()
	if !second || !third || len(in.Submits)+len(in.Reviews) != 0 {
		t.Fatalf("every item drops: submits %+v, reviews %+v", in.Submits, in.Reviews)
	}
	if in.dropLast() {
		t.Error("an empty Inbox reported a drop")
	}
}
