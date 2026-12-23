package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
)

const wordsSession = "5b1e0000-0000-4000-8000-000000000001"

// prompt runs bfc hook prompt as Claude Code does when the developer sends
// text to session.
func prompt(t *testing.T, dir, session, text string) {
	t.Helper()
	in, err := json.Marshal(map[string]any{"session_id": session, "cwd": dir, "hook_event_name": "UserPromptSubmit", "prompt": text})
	if err != nil {
		t.Fatal(err)
	}
	if out := promptRaw(t, dir, string(in)); out != "" {
		t.Fatalf("bfc hook prompt printed %q", out)
	}
}

func promptRaw(t *testing.T, dir, in string) string {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd("dev")
	cmd.SetIn(strings.NewReader(in))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"hook", "prompt"})
	if err := cmd.ExecuteContext(inPlace(t, dir)); err != nil {
		t.Fatalf("bfc hook prompt: %v", err)
	}
	return out.String()
}

// inSession makes the next commands those of an agent in session.
func inSession(t *testing.T, session string) {
	t.Helper()
	setEnv(t, agentEnv, "1")
	setEnv(t, sessionEnv, session)
}

// refused runs a Gate that must fail with every one of want in its message
// and write nothing to the Plans ref.
func refused(t *testing.T, dir string, args []string, want ...string) string {
	t.Helper()
	before := gitIn(t, dir, "rev-parse", plansRef)
	out, err := bfcIn(t, dir, args...)
	if err == nil {
		t.Errorf("bfc %q was not refused:\n%s", args, out)
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("bfc %q: the refusal lacks %q:\n%s", args, w, out)
		}
	}
	if gitIn(t, dir, "rev-parse", plansRef) != before {
		t.Errorf("bfc %q wrote to the Plans ref", args)
	}
	return out
}

func stateOf(t *testing.T, dir, short string) string {
	t.Helper()
	var v struct{ State string }
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &v); err != nil {
		t.Fatal(err)
	}
	return v.State
}

// inReview is Jana's clone with Ada's plan "Payments" in review.
func inReview(t *testing.T) (dir, short string, id ulid.ULID) {
	t.Helper()
	dir, short, id = draftWithPlan(t)
	mustBfc(t, dir, "submit", short)
	as(t, dir, janaP)
	return dir, short, id
}

// bfc-vxzt AC-1 and AC-8: an agent approves on a sentence of the developer
// that names the plan freely. The Event has the person, the harness and the
// words, and nothing else of the message is in the Plans ref.
func TestApproveInTheDevelopersWords(t *testing.T) {
	t.Parallel()
	dir, short, id := inReview(t)
	prompt(t, dir, wordsSession, "My password is hunter2. Schváľ plán,\tktorý rieši platby!\nThen tell me.")
	inSession(t, wordsSession)
	out := mustBfc(t, dir, "approve", short, "--words", "Schváľ plán, ktorý rieši platby")
	if !strings.Contains(out, short) || !strings.Contains(out, "approved") {
		t.Errorf("output: %s", out)
	}
	if got := stateOf(t, dir, short); got != "approved" {
		t.Fatalf("state = %s", got)
	}
	// AC-13: bfc show says how the Approval came about.
	if out := mustBfc(t, dir, "show", short); !strings.Contains(out, "Approvals:  1/1 (jana@example.com)\nIn words:   jana@example.com through claude-code: \"Schváľ plán, ktorý rieši platby\"\n") {
		t.Errorf("bfc show:\n%s", out)
	}
	var shown struct {
		InWords []approvalInWordsJSON `json:"approvals_in_words"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &shown); err != nil || len(shown.InWords) != 1 || shown.InWords[0] != (approvalInWordsJSON{janaP.Email, claudeCode, "Schváľ plán, ktorý rieši platby"}) {
		t.Errorf("bfc show --json: %+v, %v", shown, err)
	}
	e := lastEvent(t, dir, id)
	if e.Type != core.Approved || e.Author.Email != janaP.Email || e.Agent != claudeCode || e.Words != "Schváľ plán, ktorý rieši platby" {
		t.Errorf("event = %+v", e)
	}
	if all := gitIn(t, dir, "grep", "-h", "", plansRef); strings.Contains(all, "hunter2") || strings.Contains(all, "tell me") {
		t.Error("the Plans ref has more of the message than the words")
	}
}

// lastEvent is the newest Event of the plan with the ULID id.
func lastEvent(t *testing.T, dir string, id ulid.ULID) core.Event {
	t.Helper()
	es := events(t, dir, id)
	return es[len(es)-1]
}

// bfc-vxzt AC-2: without words, with words the developer did not write in
// this session, or with a part of a sentence, the Gate is refused.
func TestWordsMustBeWholeSentencesOfThisSession(t *testing.T) {
	t.Parallel()
	dir, short, _ := inReview(t)
	inSession(t, wordsSession)
	refused(t, dir, []string{"approve", short, "--words", "Approve it."}, "bfc setup claude", "bfc hook prompt")
	prompt(t, dir, "another-session", "Approve the payments plan.")
	prompt(t, dir, wordsSession, "Do not approve the payments plan. Approve v0.9 of it later? See the docs.")
	refused(t, dir, []string{"approve", short}, "for a person", "--words \"<the developer's sentence, word for word>\"")
	refused(t, dir, []string{"approve", short, "--words", "  "}, "for a person", "--words")
	for _, words := range []string{"Approve the payments plan.", "approve the payments plan", "9 of it later", "Approve it.", "See the docs. Approve v0.9 of it later?", "...", "do not approve the payments plan"} {
		refused(t, dir, []string{"approve", short, "--words", words}, "whole sentences", "ask them")
	}
	refused(t, dir, []string{"approve", short, "-m", "Fine.", "--words", "See the docs."}, "--message is for a person")
	setEnv(t, sessionEnv, "")
	refused(t, dir, []string{"approve", short, "--words", "See the docs."}, "which session")
	setEnv(t, sessionEnv, wordsSession)
	// Two sentences together are fine, whatever they mean: that is the
	// agent's to judge.
	mustBfc(t, dir, "approve", short, "--words", "Approve v0.9 of it later? See the docs.")
	setEnv(t, agentEnv, "")
	refused(t, dir, []string{"close", short, "--words", "See the docs."}, "for an agent")
}

// bfc-vxzt AC-3: the words count for the plan the developer could see.
func TestWordsCountOnlyForThePlanTheDeveloperSaw(t *testing.T) {
	t.Parallel()
	dir, short, id := inReview(t)
	prompt(t, dir, wordsSession, "Approve the plan.")
	other, _ := newPlan(t, dir, "New")
	inSession(t, wordsSession)
	refused(t, dir, []string{"approve", other, "--words", "Approve the plan."}, other+" did not exist")

	// A Gate taken since: the plan was approved and withdrawn.
	mustBfc(t, dir, "approve", short, "--words", "Approve the plan.")
	as(t, dir, adaP)
	setEnv(t, agentEnv, "")
	mustBfc(t, dir, "withdraw", short)
	mustBfc(t, dir, "submit", short)
	as(t, dir, janaP)
	setEnv(t, agentEnv, "1")
	refused(t, dir, []string{"approve", short, "--words", "Approve the plan."}, "after the developer wrote that", "ask again")

	// Another plan.md.
	prompt(t, dir, wordsSession, "Approve the plan.")
	writeRef(t, dir, "plan", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(validPlan + "\nMore.\n")})
	refused(t, dir, []string{"approve", short, "--words", "Approve the plan."}, "plan.md of "+short+" changed")
}

// bfc-vxzt AC-4: a session that works unattended takes no Gate, and neither
// does a wake of the First mate.
func TestUnattendedSessionsTakeNoGateInWords(t *testing.T) {
	t.Parallel()
	dir, short, _ := inReview(t)
	prompt(t, dir, wordsSession, "Approve the plan.")
	inSession(t, wordsSession)
	for _, what := range []string{"T-1", "review-fix", "check", "thread", "pull-request"} {
		setEnv(t, runEnv, short+"/"+what)
		for _, name := range gateCommands {
			args := []string{name, short, "--words", "Approve the plan."}
			if name == "acknowledge" {
				args = args[:2]
			}
			refused(t, dir, args, "for a person")
		}
	}
	// The hook records nothing there either, nor in a session without a plan
	// of its own, such as a Grill.
	prompt(t, dir, "unattended", "Approve the plan.")
	setEnv(t, runEnv, "")
	setEnv(t, claude.StartedEnv, "1")
	refused(t, dir, []string{"approve", short, "--words", "Approve the plan."}, "works unattended")
	prompt(t, dir, "unattended", "Approve the plan.")
	if files, _ := os.ReadDir(filepath.Join(dir, ".git", "beforecode", "words")); len(files) != 1 {
		t.Errorf("%d sessions recorded, want 1", len(files))
	}
}

// bfc-vxzt AC-1 and AC-4: in a turn of the First mate the message of that
// turn counts, and in a wake none does.
func TestTheFirstMateTakesAGateOnTheMessageOfItsTurn(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := grillRepo(t)
	mustBfc(t, dir, "firstmate", "-m", "Close the plan on payments. Not needed.")
	inSession(t, "whatever")
	asFirstmate(t, true)
	refused(t, dir, []string{"close", short, "--words", "Close the plan on payments."}, "Close "+short, "--confirm")
	mustAdd(t, dir, wordsEntry{Wake: true})
	refused(t, dir, []string{"close", short, "--words", "Close the plan on payments."}, "no message of the developer started this turn")
	asFirstmate(t, false)
	mustBfc(t, dir, "firstmate", "-m", "Yes, close it.")
	asFirstmate(t, true)
	// A session started inside the First mate's, such as a Grill, inherits
	// BFC_RUN but not the developer's words.
	setEnv(t, claude.StartedEnv, "1")
	refused(t, dir, []string{"close", short, "--words", "Close the plan on payments.", "--confirm", "Yes, close it."}, "works unattended")
	setEnv(t, claude.StartedEnv, firstmateMark)
	mustBfc(t, dir, "close", short, "--words", "Close the plan on payments.", "--confirm", "Yes, close it.")
}

// asFirstmate makes the next commands those of a turn of the First mate, or
// of a person again.
func asFirstmate(t *testing.T, on bool) {
	t.Helper()
	agent, mark := "", ""
	if on {
		agent, mark = "1", firstmateMark
	}
	setEnv(t, agentEnv, agent)
	setEnv(t, runEnv, mark)
	setEnv(t, claude.StartedEnv, mark)
}

// mustAdd adds an entry to the First mate's record.
func mustAdd(t *testing.T, dir string, e wordsEntry) {
	t.Helper()
	e.At = time.Now()
	r := wordsRecord{filepath.Join(dir, ".git", "beforecode", "words", firstmateMark+".jsonl")}
	if err := r.add(e); err != nil {
		t.Fatal(err)
	}
}

// bfc-vxzt AC-4: bfc firstmate wake marks the record.
func TestAWakeOfTheFirstMateIsNoMessage(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := grillRepo(t)
	mustBfc(t, dir, "firstmate", "-m", "Watch")
	q := askID(t, dir, short, "ada@example.com")
	mustBfc(t, dir, "firstmate", "-m", "Wait")
	mustBfc(t, dir, "reply", q, "-m", "EUR")
	if out := mustBfc(t, dir, "firstmate", "wake", "--json"); !strings.Contains(out, "reply") {
		t.Fatalf("no wake: %s", out)
	}
	entries, err := wordsRecord{filepath.Join(dir, ".git", "beforecode", "words", firstmateMark+".jsonl")}.read()
	if err != nil || len(entries) != 3 || entries[0].Text != "Watch" || entries[1].Text != "Wait" || !entries[2].Wake {
		t.Errorf("record = %+v, %v", entries, err)
	}
}

// bfc-vxzt AC-5: words lift no rule on who may take a Gate and when.
func TestWordsLiftNoRuleOfAGate(t *testing.T) {
	t.Parallel()
	dir, short, _ := inReview(t)
	as(t, dir, adaP)
	prompt(t, dir, wordsSession, "Do it.")
	inSession(t, wordsSession)
	refused(t, dir, []string{"approve", short, "--words", "Do it."}, "your own plan")
	refused(t, dir, []string{"submit", short, "--words", "Do it."}, "only a draft")
	refused(t, dir, []string{"request-changes", short, "--words", "Do it."}, "your own plan")
	refused(t, dir, []string{"done", short, "--words", "Do it."}, "only an in-progress plan")
	as(t, dir, janaP)
	refused(t, dir, []string{"withdraw", short, "--words", "Do it."}, "only the plan author")
	askID(t, dir, short, "ada@example.com")
	refused(t, dir, []string{"approve", short, "--words", "Do it."}, "Question")
}

// bfc-vxzt AC-6: submit, withdraw and request-changes follow the same
// rules, and the reason of request-changes is the developer's own.
func TestTheOtherGatesInWords(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)
	prompt(t, dir, wordsSession, "Submit the payments plan.")
	inSession(t, wordsSession)
	mustBfc(t, dir, "submit", short, "--words", "Submit the payments plan.")
	prompt(t, dir, wordsSession, "Take it back.")
	mustBfc(t, dir, "withdraw", short, "--words", "Take it back.")
	if got := stateOf(t, dir, short); got != "draft" {
		t.Fatalf("state = %s", got)
	}
	prompt(t, dir, wordsSession, "Submit it again.")
	mustBfc(t, dir, "submit", short, "--words", "Submit it again.")
	as(t, dir, janaP)
	prompt(t, dir, wordsSession, "Send it back. Split AC-1 in two.")
	mustBfc(t, dir, "request-changes", short, "--words", "Send it back. Split AC-1 in two.")
	e := lastEvent(t, dir, id)
	if e.Type != core.ChangesRequested || e.Words == "" || e.Agent != claudeCode {
		t.Errorf("event = %+v", e)
	}
	msg := gitIn(t, dir, "show", fmt.Sprintf("%s:plans/%s/messages/%s.md", plansRef, id, e.Message))
	if !strings.Contains(msg, "Send it back. Split AC-1 in two.") || strings.Contains(msg, "agent:") || !strings.Contains(msg, janaP.Email) {
		t.Errorf("message:\n%s", msg)
	}
}

// bfc-vxzt AC-7: close and done ask once more, and the answer must come
// after the question.
func TestAFinalGateIsConfirmed(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	prompt(t, dir, wordsSession, "Yes. Mark the payments plan done.")
	inSession(t, wordsSession)
	first := []string{"done", short, "--words", "Mark the payments plan done."}
	refused(t, dir, append(slices.Clone(first), "--confirm", "Yes."), "nothing is written yet")
	refused(t, dir, first, "nothing is written yet", short, "Payments", "T-1 is", "--confirm")
	refused(t, dir, append(slices.Clone(first), "--confirm", "Yes."), "after you were told to ask")
	// The answer to another question does not count.
	refused(t, dir, []string{"close", short, "--words", "Mark the payments plan done.", "--confirm", "Yes."}, "Close "+short)
	prompt(t, dir, wordsSession, "Yes, do it.")
	mustBfc(t, dir, append(slices.Clone(first), "--confirm", "Yes, do it.")...)
	if e := lastEvent(t, dir, id); e.Type != core.Done || e.Words != "Mark the payments plan done." || stateOf(t, dir, short) != "done" {
		t.Errorf("event = %+v", e)
	}
	refused(t, dir, []string{"acknowledge", "01JA0000000000000000000000", "-m", "x"}, "for a person")
}

// bfc-vxzt AC-10: the hook never fails and never prints, keeps 20 messages
// of a session and forgets sessions after 7 days.
func TestTheRecordOfMessagesIsSmallAndQuiet(t *testing.T) {
	t.Parallel()
	dir, _, _ := draftWithPlan(t)
	for _, in := range []string{"", "not JSON", "[]", `{"session_id":"../../x","prompt":"hi"}`, `{"session_id":"s","prompt":" "}`, `{"prompt":"hi"}`} {
		if out := promptRaw(t, dir, in); out != "" {
			t.Errorf("%q printed %q", in, out)
		}
	}
	prompt(t, t.TempDir(), wordsSession, "outside a repository")
	words := filepath.Join(dir, ".git", "beforecode", "words")
	if _, err := os.Stat(words); !os.IsNotExist(err) {
		t.Errorf("something was recorded: %v", err)
	}
	prompt(t, dir, "old", "Old.")
	old := filepath.Join(words, "old.jsonl")
	if err := os.Chtimes(old, time.Now(), time.Now().Add(-8*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	for i := range 22 {
		prompt(t, dir, wordsSession, fmt.Sprintf("Message %d", i))
	}
	entries, err := wordsRecord{filepath.Join(words, wordsSession+".jsonl")}.read()
	if err != nil || len(entries) != 20 || entries[0].Text != "Message 2" || entries[19].Text != "Message 21" {
		t.Errorf("%d entries, %v", len(entries), err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Errorf("the old session is still there: %v", err)
	}
	plain := t.TempDir()
	gitIn(t, plain, "init", "-q")
	prompt(t, plain, wordsSession, "no Plans ref")
}

func TestQuotesTakesWholeSentences(t *testing.T) {
	t.Parallel()
	const message = "Ahoj! Neschvaľuj ho.\n- schváľ plán „platby“\nPozri v0.9 a potom?  \"Hotovo.\" 承認して。次"
	for words, want := range map[string]bool{
		"Ahoj": true, "Neschvaľuj ho": true, "neschvaľuj ho": false, "schvaľuj ho": false, "ho": false,
		"- schváľ plán „platby“": true, "Neschvaľuj ho. - schváľ plán „platby“": true, "Ahoj - schváľ plán „platby“": false,
		"Pozri v0": false, "Pozri v0.9 a  potom?": true, "Hotovo": true, "承認して": true, "": false, "?": false,
	} {
		if got := quotes(message, words); got != want {
			t.Errorf("quotes(%q) = %t, want %t", words, got, want)
		}
	}
}

// bfc-vxzt AC-4: the adapter marks every session, and only the First mate's
// as its own.
func TestEverySessionBfcStartsIsMarked(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := grillRepo(t)
	f := filepath.Join(t.TempDir(), "marks")
	setEnv(t, "FAKECLAUDE_EXEC", `echo "$BFC_SESSION" >> '`+filepath.ToSlash(f)+`'`)
	mustBfc(t, dir, "firstmate", "-m", "Hi")
	setEnv(t, runEnv, firstmateMark)
	setEnv(t, claude.StartedEnv, firstmateMark)
	_, _ = bfcIn(t, dir, "grill", short)
	if got := strings.Fields(readFile(t, f)); len(got) < 2 || got[0] != firstmateMark || slices.ContainsFunc(got[1:], func(m string) bool { return m != "1" }) {
		t.Errorf("BFC_SESSION of the First mate and of the Grill it starts = %q", got)
	}
}

// bfc-vxzt, ADR 0049: an Approval the First mate carried out in its turn does
// not wake it; one the developer gave elsewhere does.
func TestTheFirstMatesOwnApprovalDoesNotWakeIt(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		words string
		wakes bool
	}{"its own": {"Approve the payments plan.", false}, "one of another session": {"Approve it there.", true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, short, id, _ := grillRepo(t)
			writeRef(t, dir, "plan", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(validPlan)})
			cfg := filepath.Join(dir, ".beforecode", "config.yaml")
			writeFile(t, cfg, "version: 8\napproval:\n  required_approvals: 0\nsync:\n  enabled: false\nclaude:\n  command: '"+fakeClaude(t)+"'\n")
			mustBfc(t, dir, "firstmate", "-m", "Watch")
			// The Approval arrives while the turn runs: the ref moves to it.
			before := gitIn(t, dir, "rev-parse", plansRef)
			prompt(t, dir, wordsSession, c.words)
			inSession(t, wordsSession)
			mustBfc(t, dir, "approve", short, "--words", c.words)
			setEnv(t, agentEnv, "")
			after := gitIn(t, dir, "rev-parse", plansRef)
			gitIn(t, dir, "update-ref", plansRef, before)
			setEnv(t, "FAKECLAUDE_EXEC", "git update-ref "+plansRef+" "+after)
			mustBfc(t, dir, "firstmate", "-m", "Approve the payments plan.")
			setEnv(t, "FAKECLAUDE_EXEC", "true")
			if got := stateOf(t, dir, short); got != "approved" {
				t.Fatalf("state = %s", got)
			}
			out := mustBfc(t, dir, "firstmate", "wake", "--json")
			if woke := !strings.Contains(out, `"woke":false`); woke != c.wakes {
				t.Errorf("woke = %t: %s", woke, out)
			}
		})
	}
}

// bfc-vxzt AC-13: an Approval a person pressed shows as before.
func TestShowSaysNothingOfWordsForAPressedApproval(t *testing.T) {
	t.Parallel()
	dir, short, _ := inReview(t)
	mustBfc(t, dir, "approve", short)
	if out := mustBfc(t, dir, "show", short); strings.Contains(out, "In words") || !strings.Contains(out, "Approvals:  1/1 (jana@example.com)") {
		t.Errorf("bfc show:\n%s", out)
	}
	if js := mustBfc(t, dir, "show", short, "--json"); !strings.Contains(js, `"approvals_in_words": []`) {
		t.Errorf("bfc show --json:\n%s", js)
	}
}
