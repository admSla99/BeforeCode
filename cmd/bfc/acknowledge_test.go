package main

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #105 AC-1: bfc acknowledge writes a Message with ref
// checks/<ULID> in the plan that holds the check, found by the ULID alone,
// with the reason from -m or stdin.
func TestAcknowledgeWritesAMessageAboutTheCheck(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)
	newPlan(t, dir, "Another plan") // the check is found in the plan that holds it
	check := strings.TrimSpace(recordResult(t, dir, short, "7", sampleResult))

	out := strings.TrimSpace(mustBfc(t, dir, "acknowledge", check, "-m", "The email worker change is agreed."))

	msgID, err := ulid.ParseStrict(out)
	if err != nil {
		t.Fatalf("output is not a ULID: %q", out)
	}
	m, err := core.ParseMessage(msgID, []byte(gitIn(t, dir, "show", plansRef+":"+core.MessagePath(id, msgID))))
	if err != nil {
		t.Fatal(err)
	}
	if m.Ref != "checks/"+check || m.Body != "The email worker change is agreed." || m.Agent != "" || len(m.To) != 0 || m.Author.Email != adaP.Email {
		t.Errorf("message = %+v", m)
	}

	out = strings.TrimSpace(mustStdin(t, dir, "Also fine.\n", "acknowledge", check))
	if _, err := ulid.ParseStrict(out); err != nil {
		t.Errorf("stdin: %q", out)
	}
}

func TestAcknowledgeRefusesAnUnknownCheckAndAnEmptyReason(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	check := strings.TrimSpace(recordResult(t, dir, short, "7", sampleResult))
	before := planCommits(t, dir)

	if out, err := bfcIn(t, dir, "acknowledge", "01JD3K8Q2W5V7X9Y0Z1A2B3C4E", "-m", "x"); err == nil || !strings.Contains(out, "no plan check 01JD3K8Q2W5V7X9Y0Z1A2B3C4E") {
		t.Errorf("unknown check: %v\n%s", err, out)
	}
	if out, err := bfcIn(t, dir, "acknowledge", "bfc-xxxx", "-m", "x"); err == nil || !strings.Contains(out, "ULID") {
		t.Errorf("not a ULID: %v\n%s", err, out)
	}
	if out, err := bfcStdin(t, dir, "  \n", "acknowledge", check); err == nil || !strings.Contains(out, "empty") {
		t.Errorf("empty reason: %v\n%s", err, out)
	}
	if planCommits(t, dir) != before {
		t.Errorf("a refused acknowledge wrote")
	}
}

// Issue #105 AC-2: acknowledge is for people: it refuses inside an agent,
// and bfc setup claude denies it.
func TestAcknowledgeIsForPeople(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	check := strings.TrimSpace(recordResult(t, dir, short, "7", sampleResult))
	setEnv(t, agentEnv, "1")

	out, err := bfcIn(t, dir, "acknowledge", check, "-m", "x")
	if err == nil || !strings.Contains(out, "bfc acknowledge") {
		t.Errorf("inside an agent: %v\n%s", err, out)
	}

	mustBfc(t, dir, "setup", "claude")
	settings := readFile(t, filepath.Join(dir, ".claude", "settings.json"))
	if !strings.Contains(settings, `"Bash(bfc acknowledge:*)"`) {
		t.Errorf("settings do not deny acknowledge:\n%s", settings)
	}
}

// Issue #105 AC-3: bfc ask --ref takes checks/<ULID>.
func TestAskAboutACheck(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	check := strings.TrimSpace(recordResult(t, dir, short, "7", sampleResult))
	mustBfc(t, dir, "ask", short, "--to", "ben@example.com", "--ref", "checks/"+check, "-m", "Is AC-1 really unmet?")
	if js := mustBfc(t, dir, "show", short, "--json"); !strings.Contains(js, `"acknowledged": null`) {
		t.Errorf("a Question about the check acknowledged it:\n%s", js)
	}
	if out, err := bfcIn(t, dir, "ask", short, "--to", "ben@example.com", "--ref", "checks/nope", "-m", "x"); err == nil {
		t.Errorf("a broken check ref was accepted:\n%s", out)
	}
}

// Issue #105 AC-4, AC-5: show marks an acknowledged check with the reason;
// --json has acknowledged on each check and on its Findings, and a newer
// check of the same pull request needs its own Acknowledgement.
func TestShowMarksAcknowledgedChecks(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	first := strings.TrimSpace(recordResult(t, dir, short, "7", sampleResult))
	ackID := strings.TrimSpace(mustBfc(t, dir, "acknowledge", first, "-m", "Agreed with Ben."))

	out := mustBfc(t, dir, "show", short)
	if !strings.Contains(out, "acknowledged by Ada Lovelace: Agreed with Ben.") {
		t.Errorf("show lacks the Acknowledgement:\n%s", out)
	}
	var got struct {
		Checks []struct {
			ID           string `json:"id"`
			Acknowledged *struct {
				ID     string      `json:"id"`
				Author core.Person `json:"author"`
				At     string      `json:"at"`
				Reason string      `json:"reason"`
			} `json:"acknowledged"`
		} `json:"checks"`
		Findings []struct {
			Acknowledged bool `json:"acknowledged"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Checks) != 1 || got.Checks[0].Acknowledged == nil || got.Checks[0].Acknowledged.ID != ackID ||
		got.Checks[0].Acknowledged.Reason != "Agreed with Ben." || got.Checks[0].Acknowledged.Author.Email != adaP.Email {
		t.Errorf("checks = %+v", got.Checks)
	}
	if len(got.Findings) != 2 || !got.Findings[0].Acknowledged || !got.Findings[1].Acknowledged {
		t.Errorf("findings = %+v", got.Findings)
	}

	recordResult(t, dir, short, "7", sampleResult)
	js := mustBfc(t, dir, "show", short, "--json")
	if !strings.Contains(js, `"acknowledged": null`) || strings.Contains(js, `"acknowledged": true`) {
		t.Errorf("a newer check is acknowledged by the old Acknowledgement:\n%s", js)
	}
}

// Plan bfc-1jnh AC-2, AC-9: the TUI's Acknowledge writes the Message bfc
// acknowledge writes, committed as bfc acknowledge <id>; it refuses inside
// an agent, for a person who is not the plan author and for a check that
// is already acknowledged, and then writes nothing.
func TestTUIAcknowledgeWritesWhatBfcAcknowledgeWrites(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)
	check := strings.TrimSpace(recordResult(t, dir, short, "7", sampleResult))
	ctx := context.Background()
	before := planCommits(t, dir)

	setEnv(t, agentEnv, "1")
	if err := reviewAdapter(t, dir).Acknowledge(ctx, check, "x"); !errors.Is(err, core.ErrGateForPeople) {
		t.Errorf("inside an agent: %v", err)
	}
	setEnv(t, agentEnv, "")
	as(t, dir, benP)
	if err := reviewAdapter(t, dir).Acknowledge(ctx, check, "x"); err == nil || !strings.Contains(err.Error(), "plan author") {
		t.Errorf("not the plan author: %v", err)
	}
	as(t, dir, adaP)
	if planCommits(t, dir) != before {
		t.Fatal("a refused Acknowledge wrote")
	}

	p := reviewAdapter(t, dir)
	if err := p.Acknowledge(ctx, check, "The email worker change is agreed."); err != nil {
		t.Fatal(err)
	}
	if subject := strings.TrimSpace(gitIn(t, dir, "log", "-1", "--format=%s", plansRef)); subject != "bfc acknowledge "+short {
		t.Errorf("commit message %q", subject)
	}
	files := strings.Fields(gitIn(t, dir, "ls-tree", "--name-only", plansRef, core.PlanDir(id)+"/messages/"))
	if len(files) != 1 {
		t.Fatalf("messages = %q", files)
	}
	m := message(t, dir, id, strings.TrimSuffix(filepath.Base(files[0]), ".md"))
	if m.Ref != "checks/"+check || m.Body != "The email worker change is agreed." || m.Agent != "" || len(m.To) != 0 || m.Author.Email != adaP.Email {
		t.Errorf("message = %+v", m)
	}

	after := planCommits(t, dir)
	if err := p.Acknowledge(ctx, check, "Again."); err == nil || !strings.Contains(err.Error(), "already acknowledged") {
		t.Errorf("acknowledged twice: %v", err)
	}
	if planCommits(t, dir) != after {
		t.Error("a second Acknowledge wrote")
	}
}

// Plan bfc-1jnh AC-4: after an Acknowledgement from the TUI, bfc push here
// and bfc pull in another clone of the plan author, bfc inbox there no
// longer lists the Findings of the check.
func TestTUIAcknowledgementLeavesTheInboxOfAnotherClone(t *testing.T) {
	t.Parallel()
	ana, other, _ := twoClones(t)
	short, id := newPlan(t, ana, "Payments")
	writeRef(t, ana, "plan", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(validPlan)})
	check := strings.TrimSpace(recordResult(t, ana, short, "7", sampleResult))
	mustBfc(t, ana, "push")
	as(t, other, adaP) // Ada's second clone
	mustBfc(t, other, "pull")
	if out := mustBfc(t, other, "inbox"); !strings.Contains(out, "Findings (2)") {
		t.Fatalf("the Findings are not in the other clone:\n%s", out)
	}

	if err := reviewAdapter(t, ana).Acknowledge(context.Background(), check, "Agreed."); err != nil {
		t.Fatal(err)
	}
	mustBfc(t, ana, "push")
	mustBfc(t, other, "pull")
	if out := mustBfc(t, other, "inbox"); strings.Contains(out, "Findings") || strings.Contains(out, "PR #7") {
		t.Errorf("bfc inbox in the other clone still lists the Findings:\n%s", out)
	}
}

// Plan bfc-1jnh AC-7, AC-8: the detail lists the newest check of each pull
// request with its Findings, unverified criteria and Acknowledgement, and
// CanAcknowledge only for the plan author, outside an agent, on a check
// with something unacknowledged of a plan that is not closed.
func TestTheDetailCarriesThePlanChecks(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	ctx := context.Background()
	if d, err := reviewAdapter(t, dir).Detail(ctx, short); err != nil || d.Checks != nil {
		t.Fatalf("without a check: %+v, %v", d.Checks, err)
	}
	check := strings.TrimSpace(recordResult(t, dir, short, "7", `{"criteria": {"AC-1": "cannot-verify"}, "out_of_scope": ["Touches the email worker."], "summary": "x"}`))

	canAck := func(who string) bool {
		t.Helper()
		d, err := reviewAdapter(t, dir).Detail(ctx, short)
		if err != nil {
			t.Fatal(err)
		}
		if len(d.Checks) != 1 {
			t.Fatalf("%s: checks = %+v", who, d.Checks)
		}
		return d.Checks[0].CanAcknowledge
	}
	d, err := reviewAdapter(t, dir).Detail(ctx, short)
	if err != nil || len(d.Checks) != 1 {
		t.Fatalf("checks = %+v, %v", d.Checks, err)
	}
	if c := d.Checks[0]; c.ID != check || c.PR != 7 || c.Stale || c.At.IsZero() || !c.CanAcknowledge ||
		strings.Join(c.Findings, "|") != "out of scope: Touches the email worker." || strings.Join(c.Unverified, "|") != "AC-1" || c.AcknowledgedBy != "" {
		t.Errorf("check = %+v", c)
	}
	setEnv(t, agentEnv, "1")
	if canAck("inside an agent") {
		t.Error("CanAcknowledge inside an agent")
	}
	setEnv(t, agentEnv, "")
	as(t, dir, benP)
	if canAck("ben") {
		t.Error("CanAcknowledge for a person who is not the plan author")
	}
	as(t, dir, adaP)

	mustBfc(t, dir, "acknowledge", check, "-m", "Agreed.\nSee the standup notes.")
	d, err = reviewAdapter(t, dir).Detail(ctx, short)
	if err != nil || len(d.Checks) != 1 {
		t.Fatalf("checks = %+v, %v", d.Checks, err)
	}
	if c := d.Checks[0]; c.CanAcknowledge || c.AcknowledgedBy != adaP.Name || c.Acknowledgement != "Agreed." {
		t.Errorf("acknowledged check = %+v", c)
	}
}
