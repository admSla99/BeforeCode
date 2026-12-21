package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #263 owns these tests: bfc grill runs the Grill's turns outside the
// TUI. They run the fake Claude Code of grillRepo, whose FAKECLAUDE_EXEC
// script plays the agent's part with real bfc commands.

// bfcGrill runs bfc grill with the standard output apart from the progress.
func bfcGrill(t *testing.T, dir string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := newRootCmd("dev")
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(append([]string{"grill"}, args...))
	err = cmd.ExecuteContext(inPlace(t, dir))
	return out.String(), errOut.String(), err
}

// agentScript is what the fake agent runs: for a prompt that asks a round
// it records the given Questions with bfc ask, for the write-plan prompt it
// stores plan.md.
func agentScript(t *testing.T, short string, asks []string, planFile string) string {
	t.Helper()
	bfc := "'" + bfcBinary(t) + "'"
	// Claude Code sets CLAUDECODE for the commands it runs, which marks a
	// Message as the agent's.
	script := "export CLAUDECODE=1\ncase \"$FAKECLAUDE_PROMPT\" in\n*'Write its plan.md now'*)\n  " + bfc + " edit " + short + " --stdin < '" + planFile + "' ;;\n*)\n"
	for _, a := range asks {
		script += "  " + bfc + " ask " + short + " --to ada@example.com --ref intent.md " + a + "\n"
	}
	return script + ";;\nesac\n"
}

type grillJSON struct {
	Plan      string `json:"plan"`
	Action    string `json:"action"`
	Round     int    `json:"round"`
	PlanSaved bool   `json:"plan_saved"`
	Questions []struct {
		ID          string   `json:"id"`
		Round       int      `json:"round"`
		Text        string   `json:"text"`
		Options     []string `json:"options"`
		Recommended string   `json:"recommended"`
	} `json:"questions"`
}

func decodeGrill(t *testing.T, out string) grillJSON {
	t.Helper()
	var res grillJSON
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	return res
}

// AC-1, AC-2, AC-3, AC-4: each run asks the next round on the kept
// session, records its Questions and prints them; Questions that are open
// keep the next round from starting, and an answer or a skip lets it start.
func TestGrillCommandAsksOneRoundAtATime(t *testing.T) {
	t.Parallel()
	dir, short, id, argsFile := grillRepo(t)
	argsLog := filepath.Join(t.TempDir(), "argslog")
	envFile := filepath.Join(t.TempDir(), "claudecode")
	setEnv(t, "FAKECLAUDE_ARGS_LOG", argsLog)
	setEnv(t, agentEnv, "1") // bfc grill runs inside the First mate's Claude Code
	planFile := filepath.Join(t.TempDir(), "plan.md")
	setEnv(t, "FAKECLAUDE_EXEC", "printf %s \"${CLAUDECODE-unset}\" > '"+envFile+"'\n"+
		agentScript(t, short, []string{`--option "3-D Secure" --option "All cards" --recommend "3-D Secure" -m "Which cards fail?"`, `-m "Who pays the fee?"`}, planFile))

	out, progress, err := bfcGrill(t, dir, short, "--json")
	if err != nil {
		t.Fatalf("round 1: %v\n%s", err, progress)
	}
	res := decodeGrill(t, out)
	if res.Plan != short || res.Action != "ask" || res.Round != 1 || res.PlanSaved || len(res.Questions) != 2 {
		t.Fatalf("round 1 = %+v", res)
	}
	q1, q2 := res.Questions[0], res.Questions[1]
	if q1.Text != "Which cards fail?" || !slices.Equal(q1.Options, []string{"3-D Secure", "All cards"}) || q1.Recommended != "3-D Secure" || q1.Round != 1 || q2.Text != "Who pays the fee?" || len(q2.Options) != 0 {
		t.Errorf("Questions = %+v", res.Questions)
	}
	if got := readFile(t, envFile); got != "unset" {
		t.Errorf("CLAUDECODE reached the Grill's Claude Code: %q", got)
	}
	_, prompt := claudeArgs(t, argsFile)
	if !strings.Contains(prompt, "bfc prime grill "+short) || !strings.Contains(prompt, "round 1 of 3") {
		t.Errorf("round 1 prompt: %q", prompt)
	}
	if got := strings.TrimSpace(readFile(t, sessionFile(t, dir, id))); got != helloSession {
		t.Errorf("session file = %q", got)
	}

	setEnv(t, agentEnv, "") // the author answers, not an agent

	// Both Questions are open: no new round, and the error names them.
	_, _, err = bfcGrill(t, dir, short)
	if err == nil || !strings.Contains(err.Error(), q1.ID) || !strings.Contains(err.Error(), q2.ID) || !strings.Contains(err.Error(), "Which cards fail?") {
		t.Fatalf("open Questions: err = %v", err)
	}
	if n := strings.Count(readFile(t, argsLog), "start\n"); n != 1 {
		t.Errorf("a refused run started %d sessions, want the 1 of round 1", n)
	}

	// One answer is not enough; once the last is skipped the next round
	// resumes the session with the answers, a skip marked as skipped.
	mustBfc(t, dir, "reply", q1.ID, "--verbatim", "-m", "Only 3-D Secure cards.")
	if _, _, err = bfcGrill(t, dir, short); err == nil || strings.Contains(err.Error(), q1.ID) || !strings.Contains(err.Error(), q2.ID) {
		t.Fatalf("one Question is still open: err = %v", err)
	}
	mustBfc(t, dir, "reply", q2.ID, "--skip")
	out, _, err = bfcGrill(t, dir, short, "--json")
	if err != nil {
		t.Fatal(err)
	}
	res = decodeGrill(t, out)
	if res.Action != "ask" || res.Round != 2 || len(res.Questions) != 2 || res.Questions[0].Round != 2 {
		t.Fatalf("round 2 = %+v", res)
	}
	args, prompt := claudeArgs(t, argsFile)
	if i := slices.Index(args, "--resume"); i < 0 || args[i+1] != helloSession {
		t.Errorf("round 2 does not resume the session: %q", args)
	}
	for _, want := range []string{"round 2 of 3", "Only 3-D Secure cards.", "(skipped by the author; do not ask it again)"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("round 2 prompt lacks %q:\n%s", want, prompt)
		}
	}
}

// AC-1: without --json the Questions are printed for a person, and what the
// agent runs goes to the progress output.
func TestGrillCommandPrintsTheQuestions(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := grillRepo(t)
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("tool.jsonl"))
	setEnv(t, "FAKECLAUDE_EXEC", agentScript(t, short, []string{`--option A --option B --recommend B -m "Which one?"`}, ""))
	out, progress, err := bfcGrill(t, dir, short)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Round 1 of 3: 1 Question recorded for Ada Lovelace.", "Which one?", "- A\n", "- B (recommended)\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if !strings.Contains(progress, "› Read") || strings.Contains(out, "› Read") {
		t.Errorf("progress = %q, out = %q", progress, out)
	}
}

// AC-2: a round that records nothing means nothing is left to ask, so the
// write-plan turn follows in the same run and stores plan.md.
func TestGrillCommandWritesThePlanWhenARoundAsksNothing(t *testing.T) {
	t.Parallel()
	dir, short, id, argsFile := grillRepo(t)
	planFile := filepath.Join(t.TempDir(), "plan.md")
	writeFile(t, planFile, validPlan)
	setEnv(t, "FAKECLAUDE_EXEC", agentScript(t, short, nil, planFile))

	out, progress, err := bfcGrill(t, dir, short)
	if err != nil {
		t.Fatalf("%v\n%s", err, progress)
	}
	if want := "plan.md of " + short + " was saved.\n"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
	_, prompt := claudeArgs(t, argsFile)
	if !strings.Contains(prompt, "Write its plan.md now") {
		t.Errorf("last turn prompt = %q", prompt)
	}
	if !strings.Contains(mustBfc(t, dir, "show", short), "AC-1") {
		t.Error("plan.md was not stored")
	}
	if _, err := os.Stat(sessionFile(t, dir, id)); !os.IsNotExist(err) {
		t.Errorf("the session file stays after plan.md was stored: %v", err)
	}
}

// AC-2, AC-3: once the third round is answered bfc grill asks no fourth
// round and writes plan.md.
func TestGrillCommandWritesThePlanAfterTheLastRound(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := grillRepo(t)
	argsLog := filepath.Join(t.TempDir(), "argslog")
	setEnv(t, "FAKECLAUDE_ARGS_LOG", argsLog)
	planFile := filepath.Join(t.TempDir(), "plan.md")
	writeFile(t, planFile, validPlan)
	setEnv(t, "FAKECLAUDE_EXEC", agentScript(t, short, []string{`-m "Round question?"`}, planFile))

	for round := 1; round <= core.MaxGrillRounds; round++ {
		out, _, err := bfcGrill(t, dir, short, "--json")
		if err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
		res := decodeGrill(t, out)
		if res.Action != "ask" || res.Round != round || len(res.Questions) != 1 {
			t.Fatalf("round %d = %+v", round, res)
		}
		mustBfc(t, dir, "reply", res.Questions[0].ID, "--verbatim", "-m", "An answer.")
	}
	out, _, err := bfcGrill(t, dir, short, "--json")
	if err != nil {
		t.Fatal(err)
	}
	if res := decodeGrill(t, out); res.Action != "write-plan" || !res.PlanSaved || len(res.Questions) != 0 {
		t.Errorf("after round 3 = %+v", res)
	}
	if n := strings.Count(readFile(t, argsLog), "start\n"); n != core.MaxGrillRounds+1 {
		t.Errorf("%d sessions, want %d: 3 rounds and the write-plan turn", n, core.MaxGrillRounds+1)
	}
}

// AC-3: a plan that is not a draft is refused before any session starts.
func TestGrillCommandRefusesAPlanThatIsNotADraft(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"in-review", "closed"} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			dir, short, id, argsFile := grillRepo(t)
			if state == "in-review" {
				writeRef(t, dir, "plan", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(validPlan)})
				mustBfc(t, dir, "submit", short)
			} else {
				mustBfc(t, dir, "close", short)
			}
			out, _, err := bfcGrill(t, dir, short)
			if err == nil || !strings.Contains(err.Error(), state) || !strings.Contains(err.Error(), "draft") || out != "" {
				t.Errorf("err = %v, out = %q", err, out)
			}
			if _, err := os.Stat(argsFile); !os.IsNotExist(err) {
				t.Errorf("a session started for a plan that is %s: %v", state, err)
			}
		})
	}
}

// A turn that fails is an error; the run stores no plan.md and prints
// nothing as if it had worked.
func TestGrillCommandReportsAFailedTurn(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := grillRepo(t)
	setEnv(t, "FAKECLAUDE_FIXTURE", "")
	setEnv(t, "FAKECLAUDE_STDERR", "rate limited")
	setEnv(t, "FAKECLAUDE_EXIT", "1")
	out, _, err := bfcGrill(t, dir, short, "--json")
	if err == nil || !strings.Contains(err.Error(), "rate limited") || out != "" {
		t.Errorf("err = %v, out = %q", err, out)
	}
}

// AC-2: a write-plan turn that stores nothing is an error, not "saved".
func TestGrillCommandFailsWhenPlanMdIsNotStored(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := grillRepo(t)
	setEnv(t, "FAKECLAUDE_EXEC", "true")
	out, _, err := bfcGrill(t, dir, short)
	if err == nil || !strings.Contains(err.Error(), "without saving plan.md") || out != "" {
		t.Errorf("err = %v, out = %q", err, out)
	}
}
