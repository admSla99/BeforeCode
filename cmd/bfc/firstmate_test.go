package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/spf13/cobra"
)

// #262 AC-1, AC-2 and AC-5: the command owns the kept session and local conversation.
func TestFirstmateKeptTurn(t *testing.T) {
	t.Parallel()
	dir, _, _, args := grillRepo(t)
	writeFile(t, filepath.Join(dir, ".beforecode/config.yaml"), "version: 8\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '"+fakeClaude(t)+"'\n  models: [sonnet, opus]\n")
	tip := gitIn(t, dir, "rev-parse", plansRef)
	out := mustBfc(t, dir, "firstmate", "-m", "Explain Payments", "--json")
	var events []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var e map[string]any
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatal(err, out)
		}
		events = append(events, e)
	}
	if len(events) < 2 || events[0]["kind"] != "text" || events[len(events)-1]["kind"] != "reply" || events[len(events)-1]["text"] != "hi" {
		t.Fatalf("events: %s", out)
	}
	a := readFile(t, args)
	cwd, _, found := strings.Cut(a, "\n")
	if !found || !strings.HasPrefix(cwd, "dir=") || !sameDir(t, strings.TrimPrefix(cwd, "dir="), dir) {
		t.Fatalf("subprocess directory: %q, want %q", cwd, dir)
	}
	for _, want := range []string{"--model\nsonnet\n", "--tools\nBash\nRead\nGrep\nGlob\n", "--permission-mode\ndontAsk\n", "Bash(bfc run:*)", "## Your developer", "Explain Payments"} {
		if !strings.Contains(a, want) {
			t.Fatalf("missing %q in %s", want, a)
		}
	}
	for _, deny := range []string{"Bash(bfc:*)", "Bash(bfc reply:*)", "Bash(bfc start:*)", "Bash(bfc claim:*)", "Bash(bfc handoff:*)"} {
		if strings.Contains(a, deny) {
			t.Fatal(a)
		}
	}
	path := filepath.Join(dir, ".git/beforecode/firstmate/session")
	if got := strings.TrimSpace(readFile(t, path)); got != helloSession {
		t.Fatalf("session %q", got)
	}
	mustBfc(t, dir, "firstmate", "-m", "Continue")
	if a = readFile(t, args); !strings.Contains(a, "--resume\n"+helloSession+"\n") || !strings.Contains(a, "Changes in the Plans ref") {
		t.Fatal(a)
	}
	log := mustBfc(t, dir, "firstmate", "log", "--json")
	var turns []struct{ Message, Reply string }
	if err := json.Unmarshal([]byte(log), &turns); err != nil {
		t.Fatal(err, log)
	}
	if len(turns) != 2 || turns[0].Message != "Explain Payments" || turns[1].Message != "Continue" || turns[0].Reply != "hi" {
		t.Fatal(log)
	}
	if got := gitIn(t, dir, "rev-parse", plansRef); got != tip {
		t.Fatal("conversation changed Plans ref")
	}
}

// #262 AC-1: stdin is an alternative to -m, including without a Plans ref.
func TestFirstmateStdin(t *testing.T) {
	t.Parallel()
	dir, _, _, _ := grillRepo(t)
	gitIn(t, dir, "update-ref", "-d", plansRef)
	var out bytes.Buffer
	cmd := newRootCmd("dev")
	cmd.SetArgs([]string{"firstmate", "--json"})
	cmd.SetIn(strings.NewReader("Explain this clone"))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	if err := cmd.ExecuteContext(inPlace(t, dir)); err != nil {
		t.Fatal(err, out.String())
	}
	if !strings.Contains(out.String(), `"kind":"reply"`) {
		t.Fatal(out.String())
	}
	if got := mustBfc(t, dir, "firstmate", "log", "--json"); !strings.Contains(got, "Explain this clone") {
		t.Fatal(got)
	}
}

// #262 AC-2: replay only a resume that failed before text or a tool call.
func TestFirstmateResumeFailure(t *testing.T) {
	t.Parallel()
	for _, fixtureName := range []string{"", "hello.jsonl", "tool.jsonl"} {
		name := fixtureName
		if name == "" {
			name = "before-output"
		}
		acted := fixtureName != ""
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, _, _, _ := grillRepo(t)
			mustBfc(t, dir, "firstmate", "-m", "First")
			empty := filepath.Join(t.TempDir(), "empty.jsonl")
			writeFile(t, empty, "")
			fixture := empty
			if acted {
				fixture = claudeFixture(fixtureName)
			}
			setEnv(t, "FAKECLAUDE_RESUME_FIXTURE", fixture)
			setEnv(t, "FAKECLAUDE_RESUME_EXIT", "1")
			record := filepath.Join(t.TempDir(), "starts")
			setEnv(t, "FAKECLAUDE_ARGS_LOG", record)
			out, err := bfcIn(t, dir, "firstmate", "-m", "Second", "--json")
			starts := readFile(t, record)
			want := 2
			if acted {
				want = 1
				if err == nil {
					t.Fatal("failure hidden", out)
				}
			} else if err != nil {
				t.Fatal(err, out)
			}
			if strings.Count(starts, "start\n") != want {
				t.Fatal(starts)
			}
			if !acted && !strings.Contains(starts[strings.LastIndex(starts, "start\n"):], "## Your developer") {
				t.Fatal(starts)
			}
		})
	}
}

// #262 AC-3 and AC-4: only authored-plan answers, finished rounds and Approvals wake a turn.
func TestFirstmateWakeAndDelta(t *testing.T) {
	t.Parallel()
	dir, short, _, args := grillRepo(t)
	if out := mustBfc(t, dir, "firstmate", "wake", "--json"); strings.TrimSpace(out) != `{"woke":false}` {
		t.Fatal(out)
	}
	if _, err := os.Stat(args); !os.IsNotExist(err) {
		t.Fatal("idle wake started Claude")
	}
	mustBfc(t, dir, "firstmate", "-m", "Watch Payments")
	q := askID(t, dir, short, "ada@example.com")
	mustBfc(t, dir, "firstmate", "-m", "Wait for answer")
	mustBfc(t, dir, "reply", q, "-m", "Use EUR")
	mustBfc(t, dir, "firstmate", "wake", "--json")
	a := readFile(t, args)
	if !strings.Contains(a, "Question "+q+" answered") || !strings.HasPrefix(a[strings.LastIndex(a, "\n--\n")+4:], "Changes in the Plans ref") {
		t.Fatal(a)
	}
	// Plan bfc-p4jw AC-14: only a message of the developer is worth more.
	if !strings.Contains(a, "\n--effort\nlow\n") {
		t.Fatal("a wake does not run at low effort: ", a)
	}
	mustBfc(t, dir, "firstmate", "-m", "Anything else?")
	if a := readFile(t, args); !strings.Contains(a, "\n--effort\nmedium\n") {
		t.Fatal("a message does not run at the effort of the role: ", a)
	}
	if out := mustBfc(t, dir, "firstmate", "wake", "--json"); strings.TrimSpace(out) != `{"woke":false}` {
		t.Fatal(out)
	}
	editFirstmatePlan(t, dir, short)
	mustBfc(t, dir, "submit", short)
	as(t, dir, janaP)
	mustBfc(t, dir, "approve", short)
	as(t, dir, adaP)
	mustBfc(t, dir, "firstmate", "wake", "--json")
	if a = readFile(t, args); !strings.Contains(a, short+" state: draft -> approved") {
		t.Fatal(a)
	}
}

func askID(t *testing.T, dir, short, to string) string {
	t.Helper()
	out := mustBfc(t, dir, "ask", short, "--to", to, "-m", "Which currency?", "--json")
	var q struct{ ID string }
	if err := json.Unmarshal([]byte(out), &q); err != nil {
		t.Fatal(err, out)
	}
	return q.ID
}

func writePlanFile(t *testing.T) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "plan.md")
	writeFile(t, f, twoTasksPlan)
	return f
}

// #262 AC-6: a live common-directory lock excludes another turn.
func TestFirstmateRefusesConcurrentTurn(t *testing.T) {
	t.Parallel()
	dir, _, _, args := grillRepo(t)
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, dir))
	s, err := openStore(cmd)
	if err != nil {
		t.Fatal(err)
	}
	common, err := s.CommonDir(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	d := runDir(filepath.Join(common, "beforecode/firstmate"))
	lock, _, err := d.acquire(os.Getpid(), staleAfter)
	if err != nil || lock == nil {
		t.Fatal(err)
	}
	defer lock.release()
	out, err := bfcIn(t, dir, "firstmate", "-m", "Second")
	if err == nil || !strings.Contains(out, "a First mate turn is running") {
		t.Fatal(err, out)
	}
	if _, err := os.Stat(args); !os.IsNotExist(err) {
		t.Fatal("second turn started")
	}
}

func editFirstmatePlan(t *testing.T, dir, short string) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd("dev")
	cmd.SetArgs([]string{"edit", short, "--stdin"})
	cmd.SetIn(strings.NewReader(readFile(t, writePlanFile(t))))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	if err := cmd.ExecuteContext(inPlace(t, dir)); err != nil {
		t.Fatal(err, out.String())
	}
}

// #262's ADR 0044 runner exception never applies to ordinary agents or Gates.
func TestFirstmateRunnerException(t *testing.T) {
	t.Parallel()
	dir, short, _, _, _ := implementedRepo(t)
	d := runDirIn(t, dir)
	lock, _, err := d.acquire(os.Getpid(), staleAfter)
	if err != nil || lock == nil {
		t.Fatal(err)
	}
	defer lock.release()
	setEnv(t, agentEnv, "1")
	for _, mark := range []string{"", short + "/T-1", short + "/thread"} {
		setEnv(t, runEnv, mark)
		if out, err := bfcIn(t, dir, "run", short, "--background"); err == nil || !strings.Contains(out, "not an agent") {
			t.Fatal(err, out)
		}
	}
	setEnv(t, runEnv, firstmateMark)
	if out, err := bfcIn(t, dir, "run", short, "--background"); err != nil || !strings.Contains(out, "handed "+short) {
		t.Fatal(err, out)
	}
	draft, _ := newPlan(t, dir, "Draft")
	if out, err := bfcIn(t, dir, "run", draft, "--background"); err == nil || !strings.Contains(out, "approved or in-progress") {
		t.Fatal(err, out)
	}
	if out, err := bfcIn(t, dir, "approve", short); err == nil || !strings.Contains(out, "not an agent") {
		t.Fatal(err, out)
	}
}

// #262 AC-4: an unrelated answer or normal edit cannot start a wake;
// finishing a Grill round on the developer's plan can.
func TestFirstmateSelectiveWake(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := grillRepo(t)
	mustBfc(t, dir, "firstmate", "-m", "Watch")
	as(t, dir, janaP)
	other, _ := newPlan(t, dir, "Jana's plan")
	q := askID(t, dir, other, "jana@example.com")
	mustBfc(t, dir, "reply", q, "-m", "EUR")
	as(t, dir, adaP)
	editFirstmatePlan(t, dir, short)
	if out := mustBfc(t, dir, "firstmate", "wake", "--json"); strings.TrimSpace(out) != `{"woke":false}` {
		t.Fatal(out)
	}
	mustBfc(t, dir, "firstmate", "-m", "See edit")
	setEnv(t, agentEnv, "1")
	q = askID(t, dir, short, "ada@example.com")
	setEnv(t, agentEnv, "")
	mustBfc(t, dir, "firstmate", "-m", "Wait")
	mustBfc(t, dir, "reply", q, "-m", "EUR", "--verbatim")
	if out := mustBfc(t, dir, "firstmate", "wake", "--json"); !strings.Contains(out, `"kind":"reply"`) {
		t.Fatal(out)
	}
}

// heredocIntent is an Intent with what the shell gate must not read as a
// command, a path or a substitution.
const heredocIntent = "## The ask\n\n> \"Add `--json`; it's $HOME | more > less\"\n\ngit push --force\n/etc/passwd\n"

// bfc-4m57 AC-5: a refusal names what does not pass, the commands that do
// and the form for a text.
func TestFirstmateRefusalSaysWhatPasses(t *testing.T) {
	t.Parallel()
	dir, _, _, _ := grillRepo(t)
	setEnv(t, runEnv, firstmateMark)
	for _, c := range []struct{ command, names string }{
		{"git stash", "`git stash`"},
		{"bfc list && touch changed", "`touch changed`"},
		{"bfc acknowledge x", "`bfc acknowledge`"},
		{"cat <<'EOF' | bfc edit bfc-7k2m --intent --stdin\ntext\nEOF", "`cat"},
		{"bfc list > changed", "output to a file"},
		{"bfc show $ID", "a variable"},
		{"bfc edit bfc-7k2m --intent --stdin <<'EOF'\ntext", "a heredoc"},
	} {
		decision, reason := shell(t, dir, c.command).decision(t)
		if decision != "deny" {
			t.Errorf("%q: decision = %q", c.command, decision)
		}
		for _, want := range []string{c.names, "prime, show, list, inbox, new, edit, ask, comment, grill, run, sync, submit, approve, request-changes, withdraw, close, done", "bfc edit <id> --intent --stdin <<'EOF'\n<text>\nEOF", "git status, git log", "Read, Grep and Glob"} {
			if !strings.Contains(reason, want) {
				t.Errorf("%q: the refusal lacks %q: %s", c.command, want, reason)
			}
		}
	}
}

// #262 AC-1: a First mate Bash call cannot extend the preset with another
// command, a wrapper, redirection or substitution, even if gate.allow does.
func TestFirstmateShellPreset(t *testing.T) {
	t.Parallel()
	dir, _, _, _ := grillRepo(t)
	setEnv(t, runEnv, firstmateMark)
	for _, tt := range []struct {
		command string
		allow   bool
	}{
		{"bfc show bfc-7k2m --json", true},
		{"bfc list --json && bfc inbox --json", true},
		{"bfc ask bfc-7k2m --to ai -m 'Should we use EUR?'", true},
		// The Gates pass the hook since ADR 0049; bfc itself refuses one
		// without the developer's words.
		{"bfc approve bfc-7k2m --words 'Approve it.'", true},
		{"bfc acknowledge 01JA0000000000000000000000 -m ok", false},
		{"bfc reply message -m EUR", false},
		{"bfc start bfc-7k2m", false},
		{"git stash", false},
		{"bfc list && touch changed", false},
		{"bfc list > changed", false},
		{"bfc show $(touch changed)", false},
		{"bfc evidence run -- bfc list", false},
		// bfc-4m57 AC-1: a text on stdin, whatever it holds.
		{"bfc edit bfc-7k2m --intent --stdin <<'EOF'\n" + heredocIntent + "EOF", true},
		{"bfc edit bfc-7k2m --intent --stdin <<'EOF'\n" + heredocIntent + "EOF\nbfc grill bfc-7k2m", true},
		{"bfc edit bfc-7k2m --intent --stdin <<'EOF'\n" + heredocIntent + "EOF\nbfc acknowledge x", false},
		{"bfc edit bfc-7k2m --intent --stdin <<'EOF'\n" + heredocIntent + "EOF\ntouch changed", false},
		{"bfc list <<'EOF' | sh\ntouch changed\nEOF", false},
		{"bash <<'EOF'\nbfc list\nEOF", false},
	} {
		var out bytes.Buffer
		cmd := newRootCmd("dev")
		cmd.SetArgs([]string{"hook", "shell"})
		input, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": tt.command}, "cwd": dir})
		cmd.SetIn(bytes.NewReader(input))
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		if err := cmd.ExecuteContext(inPlace(t, dir)); err != nil {
			t.Fatal(err)
		}
		denied := strings.Contains(out.String(), `"permissionDecision":"deny"`)
		if denied == tt.allow {
			t.Fatalf("%q allow %v: %s", tt.command, tt.allow, out.String())
		}
	}
}

// #262 AC-3: a failed turn leaves the delta pending for the next wake.
func TestFirstmateKeepsPendingChanges(t *testing.T) {
	t.Parallel()
	dir, short, _, args := grillRepo(t)
	mustBfc(t, dir, "firstmate", "-m", "Watch")
	q := askID(t, dir, short, "ada@example.com")
	mustBfc(t, dir, "firstmate", "-m", "Wait")
	mustBfc(t, dir, "reply", q, "-m", "EUR")
	setEnv(t, "FAKECLAUDE_EXIT", "1")
	if _, err := bfcIn(t, dir, "firstmate", "wake", "--json"); err == nil {
		t.Fatal("failed wake passed")
	}
	setEnv(t, "FAKECLAUDE_EXIT", "")
	mustBfc(t, dir, "firstmate", "wake", "--json")
	if a := readFile(t, args); !strings.Contains(a, "Question "+q+" answered") {
		t.Fatal(a)
	}
}

// #262 AC-3: resumed messages include new Inbox items and an explicit empty delta.
func TestFirstmateInboxDelta(t *testing.T) {
	t.Parallel()
	dir, short, _, args := grillRepo(t)
	mustBfc(t, dir, "firstmate", "-m", "Watch")
	q := askID(t, dir, short, "ada@example.com")
	mustBfc(t, dir, "firstmate", "-m", "New question")
	if a := readFile(t, args); !strings.Contains(a, "New Inbox item:") || !strings.Contains(a, q) {
		t.Fatal(a)
	}
	mustBfc(t, dir, "firstmate", "-m", "No changes")
	if a := readFile(t, args); !strings.Contains(a, "Changes in the Plans ref since your last turn:\nNone.") {
		t.Fatal(a)
	}
}

// #262 AC-2: losing disposable snapshot state must not leave a resumed
// session with a fabricated delta.
func TestFirstmateLostSnapshotStartsFresh(t *testing.T) {
	t.Parallel()
	dir, _, _, args := grillRepo(t)
	mustBfc(t, dir, "firstmate", "-m", "First")
	writeFile(t, filepath.Join(dir, ".git/beforecode/firstmate/snapshot.json"), "broken")
	mustBfc(t, dir, "firstmate", "-m", "Again")
	a := readFile(t, args)
	if strings.Contains(a, "--resume\n") || !strings.Contains(a, "## Your developer") {
		t.Fatal(a)
	}
}

// #262 and ADR 0044 decision 4: starting the runner leaves the First mate
// turn and its environment behind, so a real Task session can run.
func TestFirstmateStartsDetachedTaskSession(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _ := implementedRepo(t)
	envFile := filepath.Join(t.TempDir(), "session-env")
	setEnv(t, agentEnv, "1")
	setEnv(t, runEnv, firstmateMark)
	setEnv(t, "FAKECLAUDE_EXEC", `printf '%s\n%s\n' "${CLAUDECODE-unset}" "$BFC_RUN" > '`+filepath.ToSlash(envFile)+`'`)
	setEnv(t, "FAKECLAUDE_HANG", "1")
	t.Cleanup(func() { setEnv(t, agentEnv, ""); setEnv(t, runEnv, ""); _, _ = bfcIn(t, dir, "run", "stop", short) })
	cmd := binaryIn(t, dir)
	if _, err := newImplementSetup(cmd.Context(), cmd, short, true); err != nil {
		t.Fatal(err)
	}
	if _, err := startRunner(cmd, runDirIn(t, dir), short); err != nil {
		t.Fatal(err)
	}
	waitSession(t, dir, short, "T-1")
	if got := readFile(t, envFile); got != "unset\n"+short+"/T-1\n" {
		t.Fatalf("Task session inherited First mate environment: %q", got)
	}
	for _, e := range claimEvents(t, dir, id) {
		if e.Type == core.Claimed && e.Agent != "" {
			t.Fatalf("runner Claim authored as agent: %q", e.Agent)
		}
	}
	if out, err := bfcIn(t, dir, "run", short); err == nil || !strings.Contains(out, "--background") {
		t.Fatal(err, out)
	}
	setEnv(t, agentEnv, "")
	setEnv(t, runEnv, "")
	mustBfc(t, dir, "run", "stop", short)
}

// #262 AC-3 and ADR 0044 decision 5: resumed context includes a Task
// that became Paused, just as the fresh First mate Inbox does.
func TestFirstmatePausedWorkDelta(t *testing.T) {
	t.Parallel()
	dir, _, _, args := grillRepo(t)
	workDir, workShort, _ := claimedPlan(t)
	writeFile(t, filepath.Join(workDir, ".beforecode/config.yaml"), readFile(t, filepath.Join(dir, ".beforecode/config.yaml")))
	mustBfc(t, workDir, "firstmate", "-m", "Watch work")
	if a := readFile(t, args); !strings.Contains(a, `"yours"`) || !strings.Contains(a, workShort) {
		t.Fatal(a)
	}
	mustBfc(t, workDir, "handoff", workShort, "T-1", "-m", "Client ready. Next: retries.")
	mustBfc(t, workDir, "firstmate", "-m", "What changed?")
	a := readFile(t, args)
	if !strings.Contains(a, "New Inbox item:") || !strings.Contains(a, `"state":"paused"`) || !strings.Contains(a, "Client ready. Next: retries.") {
		t.Fatal(a)
	}
}
