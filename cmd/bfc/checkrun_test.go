package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// toolResult is the last line of the answer of tool.jsonl, the turn the
// fake Claude Code replays in the tests of bfc check run.
const toolResult = "The first word of `notes.txt` is **hello**."

// checkRunRepo is an in-progress plan with no check, in a repository whose
// config has the check section check ("" for none) and runs the fake
// Claude Code, which replays tool.jsonl. Each turn appends the value of
// CLAUDECODE it sees, or "unset", to the file turns. The test sets the
// fake gh.
func checkRunRepo(t *testing.T, check string) (dir, short, argsFile, turns string) {
	t.Helper()
	dir, short, _ = claimedPlan(t)
	cfg := "version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '" + fakeClaude(t) + "'\n"
	if check != "" {
		cfg += "check:\n" + check
	}
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"), cfg)
	tmp := t.TempDir()
	argsFile = filepath.Join(tmp, "args")
	turns = filepath.Join(tmp, "turns")
	setEnv(t, "FAKECLAUDE_ARGS", argsFile)
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("tool.jsonl"))
	setEnv(t, "FAKECLAUDE_EXEC", `echo "${CLAUDECODE-unset}" >> '`+filepath.ToSlash(turns)+`'`)
	return dir, short, argsFile, turns
}

// turnsOf is what each check turn saw of CLAUDECODE, one entry per turn.
func turnsOf(t *testing.T, turns string) []string {
	t.Helper()
	data, err := os.ReadFile(turns)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(data))
}

// checkLogs are the file names of the logs of the check turns run in dir.
// Only the names are compared: on Windows the test's temporary directory
// may be a short 8.3 path (RUNNER~1) while bfc prints git's long one.
func checkLogs(t *testing.T, dir string) []string {
	t.Helper()
	logs, err := filepath.Glob(filepath.Join(dir, ".git", "beforecode", "check", "*.log"))
	if err != nil {
		t.Fatal(err)
	}
	for i, l := range logs {
		logs[i] = filepath.Base(l)
	}
	return logs
}

// Plan bfc-0q9e AC-1, AC-3: bfc check run starts one check turn for the
// open pull request without a check, with checkPrompt and checkTools,
// whatever the config says of check.run, waits for it, and prints the pull
// request, the log and the last line of the turn's answer.
func TestCheckRunChecksThePullRequestThatHasNoCheck(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, check string }{
		{"auto", "  run: auto\n"},
		{"manual", "  run: manual\n"},
		{"no check section", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir, short, argsFile, turns := checkRunRepo(t, c.check)
			useFakeGh(t, openPR(short))

			stdout, stderr, err := bfcSplit(t, dir, "check", "run", short)
			if err != nil {
				t.Fatalf("check run: %v\n%s%s", err, stdout, stderr)
			}
			if got := turnsOf(t, turns); len(got) != 1 {
				t.Fatalf("turns = %q, want one", got)
			}
			opts, prompt := claudeArgs(t, argsFile)
			if prompt != checkPrompt(short, 7) {
				t.Errorf("prompt = %q", prompt)
			}
			for _, tool := range checkTools {
				if !slices.Contains(opts, tool) {
					t.Errorf("Claude Code started without %s: %q", tool, opts)
				}
			}
			logs := checkLogs(t, dir)
			if len(logs) != 1 {
				t.Fatalf("logs = %q", logs)
			}
			for _, want := range []string{"pull request #7", logs[0], toolResult} {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout lacks %q:\n%s", want, stdout)
				}
			}
			if !strings.Contains(stderr, "Checking pull request #7") || !strings.Contains(stderr, "  Read") {
				t.Errorf("stderr shows no progress:\n%s", stderr)
			}
		})
	}
}

// Plan bfc-0q9e AC-2: with a check of the current plan.md and head, with
// no open or merged pull request, or with only a closed one, bfc check run
// starts no turn and says there is nothing to check.
func TestCheckRunWithNothingToCheck(t *testing.T) {
	t.Parallel()
	closed := func(short string) []fakePR {
		pr := openPR(short)
		pr.State = "CLOSED"
		return []fakePR{pr}
	}
	for _, c := range []struct {
		name    string
		prs     func(short string) []fakePR
		checked bool
	}{
		{"checked", func(short string) []fakePR { return []fakePR{openPR(short)} }, true},
		{"no pull request", func(string) []fakePR { return nil }, false},
		{"closed", closed, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir, short, _, turns := checkRunRepo(t, "  run: auto\n")
			useFakeGh(t, c.prs(short)...)
			if c.checked {
				checkAtHead(t, dir, short, "7", prHead, metResult)
			}

			out, err := bfcIn(t, dir, "check", "run", short)
			if err != nil {
				t.Fatalf("check run: %v\n%s", err, out)
			}
			if !strings.Contains(out, "no pull request of "+short+" needs a plan check") {
				t.Errorf("output:\n%s", out)
			}
			if got := turnsOf(t, turns); got != nil {
				t.Errorf("turns = %q, want none", got)
			}
		})
	}
}

// Plan bfc-0q9e AC-4: bfc check run is not a Gate, and the check turn's
// Claude Code does not get CLAUDECODE, so that it is not refused as a
// session inside a session.
func TestCheckRunInsideClaudeCode(t *testing.T) {
	t.Parallel()
	dir, short, _, turns := checkRunRepo(t, "")
	useFakeGh(t, openPR(short))
	setEnv(t, agentEnv, "1")

	if out, err := bfcIn(t, dir, "check", "run", short); err != nil {
		t.Fatalf("check run inside Claude Code: %v\n%s", err, out)
	}
	if got := turnsOf(t, turns); !slices.Equal(got, []string{"unset"}) {
		t.Errorf("the check turn saw CLAUDECODE as %q, want it unset", got)
	}
}

// Plan bfc-0q9e AC-5: when the turn of the first pull request fails, bfc
// check run still checks the second, then fails naming the first and its
// log.
func TestCheckRunGoesOnAfterAFailedTurn(t *testing.T) {
	t.Parallel()
	dir, short, _, turns := checkRunRepo(t, "")
	second := fakePR{Number: 8, State: "OPEN", HeadRefName: "follow-up", HeadRefOid: prHead, Body: "Plan: " + short}
	useFakeGh(t, openPR(short), second)
	// The first turn fails before it answers; the second succeeds.
	marker := filepath.ToSlash(filepath.Join(t.TempDir(), "failed-once"))
	setEnv(t, "FAKECLAUDE_EXEC", `echo turn >> '`+filepath.ToSlash(turns)+`'; [ -e '`+marker+`' ] || { touch '`+marker+`'; exit 1; }`)

	stdout, stderr, err := bfcSplit(t, dir, "check", "run", short)
	if err == nil {
		t.Fatalf("check run succeeded:\n%s%s", stdout, stderr)
	}
	if got := turnsOf(t, turns); len(got) != 2 {
		t.Fatalf("turns = %q, want two", got)
	}
	logs := checkLogs(t, dir)
	if len(logs) != 2 {
		t.Fatalf("logs = %q", logs)
	}
	named := 0
	for _, l := range logs {
		if strings.Contains(err.Error(), l) {
			named++
		}
	}
	if !strings.Contains(err.Error(), "#7") || named != 1 || strings.Contains(err.Error(), "#8") {
		t.Errorf("error = %v; want it to name pull request #7 and its log only (logs %q)", err, logs)
	}
	if !strings.Contains(stdout, "pull request #8") || !strings.Contains(stdout, toolResult) {
		t.Errorf("stdout lacks the check of #8:\n%s", stdout)
	}
}

// Plan bfc-0q9e AC-6: --json prints one object per checked pull request
// with pr, log, result and error.
func TestCheckRunJSON(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := checkRunRepo(t, "")
	useFakeGh(t, openPR(short))

	stdout, stderr, err := bfcSplit(t, dir, "check", "run", short, "--json")
	if err != nil {
		t.Fatalf("check run --json: %v\n%s%s", err, stdout, stderr)
	}
	var raw []map[string]any
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		t.Fatalf("stdout is no JSON list: %v\n%s", err, stdout)
	}
	if len(raw) != 1 {
		t.Fatalf("checks = %v", raw)
	}
	for _, key := range []string{"pr", "log", "result", "error"} {
		if _, ok := raw[0][key]; !ok {
			t.Errorf("the check lacks %q: %v", key, raw[0])
		}
	}
	var got []checkRunJSON
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatal(err)
	}
	logs := checkLogs(t, dir)
	if got[0].PR != 7 || len(logs) != 1 || filepath.Base(got[0].Log) != logs[0] || !strings.Contains(got[0].Result, toolResult) || got[0].Error != "" {
		t.Errorf("check = %+v, logs %q", got[0], logs)
	}

	// With nothing to check, the list is empty. (The fake Claude Code
	// stores no check, so the test does.)
	checkAtHead(t, dir, short, "7", prHead, metResult)
	stdout, _, err = bfcSplit(t, dir, "check", "run", short, "--json")
	if err != nil {
		t.Fatal(err)
	}
	var none []checkRunJSON
	if err := json.Unmarshal([]byte(stdout), &none); err != nil || none == nil || len(none) != 0 {
		t.Errorf("without a pull request to check: %v %+v\n%s", err, none, stdout)
	}
}

// Plan bfc-0q9e AC-7: without gh, or with gh logged out, bfc check run
// fails as bfc done does and starts no turn.
func TestCheckRunWithoutGh(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"missing", "logged out"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, short, _, turns := checkRunRepo(t, "")
			want := errGhMissing.Error()
			if name == "missing" {
				setEnv(t, ghEnv, filepath.Join(t.TempDir(), "no-gh-here"))
			} else {
				useFakeGh(t, openPR(short))
				setEnv(t, "FAKEGH_AUTH", "fail")
				want = "gh is not logged in to GitHub: run gh auth login"
			}
			out, err := bfcIn(t, dir, "check", "run", short)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("check run: %v, want %q\n%s", err, want, out)
			}
			if got := turnsOf(t, turns); got != nil {
				t.Errorf("turns = %q, want none", got)
			}
		})
	}
}

// Plan bfc-0q9e AC-8: a check turn may record and find checks, but not
// start bfc check run.
func TestCheckToolsCannotStartACheckRun(t *testing.T) {
	t.Parallel()
	for _, want := range []string{"Bash(bfc check record:*)", "Bash(bfc check find:*)"} {
		if !slices.Contains(checkTools, want) {
			t.Errorf("checkTools lack %s: %q", want, checkTools)
		}
	}
	for _, tool := range checkTools {
		if tool == "Bash(bfc check:*)" || strings.HasPrefix(tool, "Bash(bfc check run") || tool == "Bash(bfc:*)" {
			t.Errorf("checkTools allow %s", tool)
		}
	}
}
