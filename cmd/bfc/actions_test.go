package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
)

// shownActions returns viewer and actions of bfc show --json in dir.
func shownActions(t *testing.T, dir, short string) (core.Person, []actionJSON) {
	t.Helper()
	var got struct {
		Viewer  core.Person  `json:"viewer"`
		Actions []actionJSON `json:"actions"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &got); err != nil {
		t.Fatal(err)
	}
	return got.Viewer, got.Actions
}

func findAction(t *testing.T, actions []actionJSON, name string) actionJSON {
	t.Helper()
	for _, a := range actions {
		if a.Name == name {
			return a
		}
	}
	t.Fatalf("no action %s in %+v", name, actions)
	return actionJSON{}
}

// allowedGates are the allowed actions without comment, in order.
func allowedGates(actions []actionJSON) []string {
	var out []string
	for _, a := range actions {
		if a.Allowed && a.Name != actionComment {
			out = append(out, a.Name)
		}
	}
	return out
}

// AC-1, AC-5: in review the plan author may not approve and is told why,
// another person may; viewer is the current git author. A reason is only
// given for an action that is not allowed.
func TestShowJSONActionsOfAuthorAndReviewer(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	mustBfc(t, dir, "submit", short)

	viewer, actions := shownActions(t, dir, short)
	if viewer != adaP {
		t.Errorf("viewer %+v", viewer)
	}
	if a := findAction(t, actions, actionApprove); a.Allowed || a.Reason == "" {
		t.Errorf("author's approve: %+v", a)
	}
	var names []string
	for _, a := range actions {
		names = append(names, a.Name)
		if a.Allowed && a.Reason != "" {
			t.Errorf("allowed %s has a reason", a.Name)
		}
	}
	if want := "submit approve request-changes close done comment"; strings.Join(names, " ") != want {
		t.Errorf("actions %q, want %q", names, want)
	}

	as(t, dir, benP)
	viewer, actions = shownActions(t, dir, short)
	if viewer != benP || !findAction(t, actions, actionApprove).Allowed {
		t.Errorf("reviewer: %+v %+v", viewer, actions)
	}
}

// AC-1: under self-approval the author may approve.
func TestShowJSONActionsUnderSelfApproval(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	cfg := filepath.Join(dir, ".beforecode", "config.yaml")
	writeFile(t, cfg, strings.Replace(readFile(t, cfg), "version: 3", "version: 4", 1))
	requireApprovals(t, dir, "0")
	mustBfc(t, dir, "submit", short)
	if _, actions := shownActions(t, dir, short); !findAction(t, actions, actionApprove).Allowed {
		t.Errorf("self-approval: %+v", actions)
	}
}

// AC-2: an open Question keeps approve from being allowed, and the reason
// names it.
func TestShowJSONApproveBlockedByAnOpenQuestion(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	mustBfc(t, dir, "submit", short)
	as(t, dir, benP)
	q := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ada@example.com", "-m", "Why?"))
	a := findAction(t, mustActions(t, dir, short), actionApprove)
	if a.Allowed || !strings.Contains(a.Reason, "open Question") || !strings.Contains(a.Reason, q) {
		t.Errorf("approve with an open Question: %+v", a)
	}
}

func mustActions(t *testing.T, dir, short string) []actionJSON {
	_, a := shownActions(t, dir, short)
	return a
}

// AC-4: inside an agent no Gate is listed; comment stays.
func TestShowJSONListsNoGateInsideAnAgent(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	mustBfc(t, dir, "submit", short)
	as(t, dir, benP)
	setEnv(t, "CLAUDECODE", "1")
	actions := mustActions(t, dir, short)
	if len(actions) != 1 || actions[0].Name != actionComment || !actions[0].Allowed {
		t.Errorf("inside an agent: %+v", actions)
	}
}

// AC-3: in every Plan state, for the author and another person, the
// allowed actions of bfc show --json are exactly the TUI's keys.
func TestShowJSONActionsMatchTheTUI(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	ctx := context.Background()
	compare := func(state string) {
		t.Helper()
		for _, p := range []core.Person{adaP, benP} {
			as(t, dir, p)
			d, err := reviewAdapter(t, dir).Detail(ctx, short)
			if err != nil {
				t.Fatal(err)
			}
			var tuiNames []string
			for _, a := range d.Actions {
				tuiNames = append(tuiNames, string(a))
			}
			if got := allowedGates(mustActions(t, dir, short)); !slices.Equal(got, tuiNames) {
				t.Errorf("%s as %s: show --json %q, TUI %q", state, p.Email, got, tuiNames)
			}
		}
		as(t, dir, adaP)
	}
	compare("draft")
	mustBfc(t, dir, "submit", short)
	compare("in-review")
	as(t, dir, benP)
	mustBfc(t, dir, "approve", short)
	compare("approved")
	as(t, dir, adaP)
	mustBfc(t, dir, "claim", short, "T-1")
	compare("in-progress")
	mustBfc(t, dir, "close", short)
	compare("closed")
	if a := findAction(t, mustActions(t, dir, short), actionComment); a.Allowed || a.Reason == "" {
		t.Errorf("comment on a closed plan: %+v", a)
	}
}

// AC-6: bfc approve -m writes the approved Event and the note as a Message
// in one commit; the Event names the Message and bfc show lists it.
func TestApproveWithANote(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)
	mustBfc(t, dir, "submit", short)
	as(t, dir, benP)
	before := gitIn(t, dir, "rev-parse", plansRef)
	mustBfc(t, dir, "approve", short, "-m", "looks good")
	if gitIn(t, dir, "rev-parse", plansRef+"~1") != before {
		t.Fatal("bfc approve -m wrote more than one commit")
	}
	e := last(t, dir, id)
	if e.Type != core.Approved || e.Message == "" {
		t.Fatalf("event %+v", e)
	}
	if m := message(t, dir, id, e.Message); m.Body != "looks good" || m.Author != benP || len(m.To) != 0 {
		t.Errorf("note %+v", m)
	}
	if out := mustBfc(t, dir, "show", short); !strings.Contains(out, "looks good") {
		t.Errorf("bfc show lacks the note:\n%s", out)
	}
}

// AC-7: without -m bfc approve writes only the Event, and --json prints the
// state and the Approvals.
func TestApproveWithoutANoteAndJSON(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)
	mustBfc(t, dir, "submit", short)
	as(t, dir, benP)
	before := gitIn(t, dir, "rev-parse", plansRef)
	out := mustBfc(t, dir, "approve", short, "--json")
	var got struct {
		ShortID           string   `json:"short_id"`
		State             string   `json:"state"`
		Approvals         int      `json:"approvals"`
		RequiredApprovals int      `json:"required_approvals"`
		Approvers         []string `json:"approvers"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if got.ShortID != short || got.State != "approved" || got.Approvals != 1 || got.RequiredApprovals != 1 || !slices.Equal(got.Approvers, []string{"ben@example.com"}) {
		t.Errorf("JSON %+v", got)
	}
	changed := strings.Fields(gitIn(t, dir, "diff", "--name-only", before, plansRef))
	if len(changed) != 1 || !strings.Contains(changed[0], "/events/") || last(t, dir, id).Message != "" {
		t.Errorf("bfc approve without -m changed %q", changed)
	}
}
