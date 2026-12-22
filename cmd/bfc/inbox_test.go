package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
)

// inboxFixture: Ada's plan with an unacknowledged check on PR 7, Jana's
// plan in review that Ada may approve, and a Question from Ben to Ada.
func inboxFixture(t *testing.T) (dir, mine, theirs, check, question string) {
	t.Helper()
	dir, mine, _ = draftWithPlan(t)
	check = strings.TrimSpace(recordResult(t, dir, mine, "7", sampleResult))
	as(t, dir, benP)
	question = strings.TrimSpace(mustBfc(t, dir, "ask", mine, "--to", "ada@example.com", "-m", "Which cards fail?"))
	as(t, dir, janaP)
	theirs, id := newPlan(t, dir, "Refunds")
	writeRef(t, dir, "plan", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(validPlan)})
	mustBfc(t, dir, "submit", theirs)
	as(t, dir, adaP)
	return dir, mine, theirs, check, question
}

// Issue #106 AC-2: bfc inbox prints the three lists, and --json has them
// with the git author, as lists that are never null.
func TestInboxListsWhatWaitsOnMe(t *testing.T) {
	t.Parallel()
	dir, mine, theirs, check, question := inboxFixture(t)

	out := mustBfc(t, dir, "inbox")
	for _, want := range []string{
		"Findings (2)\n",
		"  " + mine + "  PR #7  AC-1 is not met  (Payments)\n",
		"  " + mine + "  PR #7  out of scope: Touches the email worker.  (Payments)\n",
		"Reviews (1)\n  " + theirs + "  Refunds\n",
		"Questions (1)\n  " + mine + "  " + question + "  from ben@example.com: Which cards fail?\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("bfc inbox lacks %q:\n%s", want, out)
		}
	}

	var got struct {
		Identity core.Person `json:"identity"`
		Findings []struct {
			ShortID    string `json:"short_id"`
			Title      string `json:"title"`
			PR         int    `json:"pr"`
			Check      string `json:"check"`
			Criterion  string `json:"criterion"`
			OutOfScope string `json:"out_of_scope"`
		} `json:"findings"`
		Reviews []struct {
			Plan    string `json:"plan"`
			ShortID string `json:"short_id"`
		} `json:"reviews"`
		Questions []struct {
			ID      string `json:"id"`
			ShortID string `json:"short_id"`
			Body    string `json:"body"`
		} `json:"questions"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "inbox", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if got.Identity.Email != adaP.Email || len(got.Findings) != 2 || got.Findings[0].Check != check || got.Findings[0].Criterion != "AC-1" ||
		got.Findings[1].OutOfScope != "Touches the email worker." || got.Findings[0].PR != 7 {
		t.Errorf("findings = %+v", got.Findings)
	}
	if len(got.Reviews) != 1 || got.Reviews[0].ShortID != theirs || len(got.Reviews[0].Plan) != 26 {
		t.Errorf("reviews = %+v", got.Reviews)
	}
	if len(got.Questions) != 1 || got.Questions[0].ID != question || got.Questions[0].ShortID != mine {
		t.Errorf("questions = %+v", got.Questions)
	}
}

// Issue #106 AC-1, AC-4: an Acknowledgement or a clean newer check takes
// the Findings out; nothing waiting is one line, and [] in JSON.
func TestInboxEmptiesWhenFindingsAreSettled(t *testing.T) {
	t.Parallel()
	dir, mine, theirs, check, question := inboxFixture(t)
	mustBfc(t, dir, "acknowledge", check, "-m", "Agreed.")
	recordResult(t, dir, mine, "8", sampleResult)
	recordResult(t, dir, mine, "8", `{"criteria": {"AC-1": "met"}, "summary": "Clean."}`)
	mustBfc(t, dir, "reply", question, "-m", "Visa.")
	mustBfc(t, dir, "close", theirs)
	// Answered, Ada's draft waits for her to submit it (#265); in review it
	// waits on another person's Approval, not on her.
	mustBfc(t, dir, "submit", mine)

	if out := mustBfc(t, dir, "inbox"); out != "Nothing waits on you.\n" {
		t.Errorf("bfc inbox:\n%s", out)
	}
	js := mustBfc(t, dir, "inbox", "--json")
	for _, want := range []string{`"findings": []`, `"reviews": []`, `"submits": []`, `"questions": []`} {
		if !strings.Contains(js, want) {
			t.Errorf("missing %s in\n%s", want, js)
		}
	}
}

// Issue #106 AC-1: Prime's Waiting on you has the Findings too. Plan
// bfc-1jnh AC-11: it sends the user to the TUI for acknowledge, with K in
// the Inbox or on the plan's checks tab, not to the CLI command.
func TestPrimeListsFindingsWaitingOnMe(t *testing.T) {
	t.Parallel()
	dir, mine, _, check, _ := inboxFixture(t)
	out := mustBfc(t, dir, "prime")
	want := "- Finding in " + mine + " Payments, pull request #7: AC-1 is not met (check " + check + ")."
	if !strings.Contains(out, want) {
		t.Errorf("prime lacks %q:\n%s", want, out)
	}
	if strings.Contains(out, "bfc acknowledge <check>") {
		t.Errorf("prime tells the user to run bfc acknowledge:\n%s", out)
	}
	for _, tui := range []string{
		"so does `acknowledge`. When a plan needs one, tell the user to open `bfc` and take it there: for `acknowledge`, they select the Finding in the Inbox, or the check on the plan's `checks` tab, and press `K`.",
		"accept it on purpose in `bfc`: they select the Finding in the Inbox, or the check on the plan's `checks` tab, press `K` and give the reason.",
	} {
		if !strings.Contains(out, tui) {
			t.Errorf("prime lacks %q:\n%s", tui, out)
		}
	}
}

// Issue #265 AC-2: a draft of mine whose Grill is finished and whose
// plan.md is written and valid waits for me to submit it, in bfc inbox, its
// JSON and Prime alike; an open Question to me, or a plan.md that is still
// the repository's template, keeps it out.
func TestInboxListsADraftReadyToSubmit(t *testing.T) {
	t.Parallel()
	dir, mine, _ := draftWithPlan(t)
	// A repository's template may itself be a valid plan.md; a plan.md
	// that is still that template was not written, so it is not ready.
	template := validPlan + "\n<!-- Replace this example with the plan. -->\n"
	writeFile(t, filepath.Join(dir, ".beforecode", "templates", "plan.md"), template)
	tplShort, tplID := newPlan(t, dir, "Template only")
	writeRef(t, dir, "plan", map[string][]byte{core.PlanDir(tplID) + "/plan.md": []byte(template)})

	if out := mustBfc(t, dir, "inbox"); !strings.Contains(out, "Submits (1)\n  "+mine+"  Payments\n") || strings.Contains(out, tplShort) {
		t.Errorf("bfc inbox:\n%s", out)
	}
	var got struct {
		Submits []struct {
			Plan    string `json:"plan"`
			ShortID string `json:"short_id"`
			Title   string `json:"title"`
		} `json:"submits"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "inbox", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Submits) != 1 || got.Submits[0].ShortID != mine || got.Submits[0].Title != "Payments" || len(got.Submits[0].Plan) != 26 {
		t.Errorf("submits = %+v", got.Submits)
	}
	if js := mustBfc(t, dir, "inbox", "--json"); !strings.Contains(js, `"approve": false`) {
		t.Errorf("one step is offered without self-approval:\n%s", js)
	}
	want := "- Submit " + mine + " Payments: the Grill is finished and plan.md is valid: tell the user to open `bfc`, select it and press `s` to submit."
	if out := mustBfc(t, dir, "prime"); !strings.Contains(out, want) {
		t.Errorf("prime lacks %q:\n%s", want, out)
	}

	as(t, dir, benP)
	mustBfc(t, dir, "ask", mine, "--to", "ada@example.com", "-m", "Which cards fail?")
	as(t, dir, adaP)
	if js := mustBfc(t, dir, "inbox", "--json"); !strings.Contains(js, `"submits": []`) {
		t.Errorf("a draft with an open Question to its author is not ready:\n%s", js)
	}
}

// Issue #265 AC-1: a Question in bfc inbox --json carries the options and
// the recommended one it was asked with, and says whether it is a Grill
// Question, the only kind bfc reply --skip takes.
func TestInboxQuestionsCarryOptionsAndGrill(t *testing.T) {
	t.Parallel()
	dir, mine, _ := draftWithPlan(t)
	setEnv(t, agentEnv, "1")
	grill := strings.TrimSpace(mustBfc(t, dir, "ask", mine, "--to", "ada@example.com", "--option", "Per user", "--option", "Per repository", "--recommend", "Per user", "-m", "Count the limit per user or per repository?"))
	setEnv(t, agentEnv, "")
	as(t, dir, benP)
	plain := strings.TrimSpace(mustBfc(t, dir, "ask", mine, "--to", "ada@example.com", "-m", "Refunds too?"))
	as(t, dir, adaP)

	var got struct {
		Questions []struct {
			ID          string   `json:"id"`
			Options     []string `json:"options"`
			Recommended *string  `json:"recommended"`
			Grill       bool     `json:"grill"`
		} `json:"questions"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "inbox", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Questions) != 2 {
		t.Fatalf("questions = %+v", got.Questions)
	}
	g, p := got.Questions[0], got.Questions[1]
	if g.ID != grill || len(g.Options) != 2 || g.Options[0] != "Per user" || g.Options[1] != "Per repository" || g.Recommended == nil || *g.Recommended != "Per user" || !g.Grill {
		t.Errorf("Grill Question = %+v", g)
	}
	if p.ID != plain || p.Options == nil || len(p.Options) != 0 || p.Recommended != nil || p.Grill {
		t.Errorf("a person's Question without options = %+v", p)
	}
}
