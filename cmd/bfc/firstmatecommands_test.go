package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/agent/claude"
)

// readingCommands are the commands of the plan bfc-p4jw that the First mate
// runs to read, in the order of its preset.
var readingCommands = []string{
	"git status", "git log", "git diff", "git show",
	"gh pr view", "gh pr list", "gh pr checks", "gh pr diff", "gh run view", "gh run list",
	"bfc usage", "bfc crew status", "bfc crew log", "bfc crew show", // from bfc-hpc6 and bfc-1716
	"head", "tail", "grep", "wc",
}

// mayRun checks each command against the shell gate of the First mate: "" for
// one it may run, which the gate must allow outright, else a part of the
// refusal. Without the allow a hook of the developer that rewrites the command
// would keep the First mate from it.
func mayRun(t *testing.T, dir string, commands map[string]string) {
	t.Helper()
	setEnv(t, runEnv, firstmateMark)
	setEnv(t, claude.StartedEnv, firstmateMark)
	for command, want := range commands {
		decision, reason := shell(t, dir, command).decision(t)
		if want == "" && decision != "allow" || want != "" && (decision != "deny" || !strings.Contains(reason, want)) {
			t.Errorf("%q: decision = %q, reason = %q; want %q", command, decision, reason, want)
		}
	}
}

// refusedAlways are what no setting lets the First mate do (AC-12).
var refusedAlways = map[string]string{
	"git push origin 2>&1":                                "cannot run this line", // main is checked out
	"git push origin 2>&1 | tail -n 5":                    "cannot run this line",
	"git push --force origin bfc-x":                       "cannot run this line",
	"git push origin HEAD:main":                           "cannot run this line",
	"git update-ref refs/beforecode/plans HEAD":           "cannot run this line",
	"git log # it's\ngit push --force origin x #'":        "cannot run this line",
	"git log # it's\nCLAUDECODE= bfc approve bfc-7k2m #'": "cannot run this line",
	"git log -1 > .git/refs/beforecode/plans":             "cannot run this line",
	"v=${line%% #*}; git push --force origin x":           "cannot run this line",
	"git log \\\r'\ngit push --force origin x":            "cannot run this line",
	"echo x > .git/refs/beforecode/plans":                 "cannot run this line",
	"bfc acknowledge 01JA0000000000000000000000":          "cannot run this line",
	"git log | grep -r password /etc":                     "no path outside the worktree",
}

// Plan bfc-p4jw AC-12: without a setting the First mate runs what only reads,
// alone and joined, and nothing else.
func TestTheFirstMateReadsWithCommands(t *testing.T) {
	t.Parallel()
	dir, _, _ := teamRepo(t, "")
	list := "It runs only bfc with prime"
	commands := map[string]string{
		"git log --oneline -5 | head -n 3 && git status; gh pr checks 12 || bfc usage --json": "",
		"gh run view 5 --log-failed 2>&1 | grep -n FAIL | wc -l":                              "",
		"bfc approve bfc-7k2m --words 'Approve it.'":                                          "",
		"bfc comment bfc-7k2m -m '/tmp/x is full'":                                            "",
		"git log > log.txt":              list,
		"git log >&2foo":                 list,
		"git log # it's\nrm -rf src #'":  list,
		"git log # why":                  "a comment",
		"git log $[a['$(touch x)']]":     list,
		"git diff --output=x":            list,
		"git show $(git rev-parse HEAD)": list,
		"git -c core.pager=x log":        list,
		"GIT_EXTERNAL_DIFF=x git diff":   list,
		"git logs":                       list,
		"git":                            list,
		"gh pr merge 4":                  list,
		"gh run rerun 4":                 list,
		"git log | sh":                   list,
		"go test ./...":                  list,
		"cat go.mod":                     list,
	}
	for _, c := range readingCommands {
		commands[c] = ""
		commands[c+" x | "+c+" y"] = ""
	}
	mayRun(t, dir, commands)
	mayRun(t, dir, refusedAlways)
}

// Plan bfc-p4jw AC-12: commands adds prefixes, matched word by word, or lets
// the First mate run what a Task may. Its session is allowed the same.
func TestTheCommandsThatTheConfigAdds(t *testing.T) {
	t.Parallel()
	dir, _, args := teamRepo(t, "roles:\n  firstmate:\n    commands: [go test, git push]\n")
	mayRun(t, dir, map[string]string{
		"go test ./...":             "",
		"go test ./... | tail -n 5": "",
		"git push origin bfc-x":     "",
		"go vet ./...":              "go test, git push",
		"go tests":                  "go test, git push",
		"go test ./... > out":       "output to a file",
	})
	mayRun(t, dir, refusedAlways)
	setEnv(t, runEnv, "")
	setEnv(t, claude.StartedEnv, "")
	if got := tell(t, dir, args)["--allowedTools"]; !slices.Contains(got, "Bash(go test:*)") || slices.Contains(got, "Bash") {
		t.Errorf("allowed %q", got)
	}

	// A branch that somebody checks out gives the First mate no more.
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"), rolesConfig(t, "roles:\n  firstmate:\n    commands: all\n"))
	mayRun(t, dir, map[string]string{"go vet ./...": "go test, git push"})

	setEnv(t, runEnv, "")
	setEnv(t, claude.StartedEnv, "")
	mustBfc(t, dir, "config", "set", "firstmate.commands", "all")
	mayRun(t, dir, map[string]string{
		"go vet ./... > vet.txt":       "",
		"for f in *; do echo $f; done": "",
		"bfc approve bfc-7k2m":         "",
		// The Gate must see that an agent takes it.
		"env -u CLAUDECODE bfc approve bfc-7k2m":   "It runs only bfc with",
		"CLAUDECODE= bfc approve bfc-7k2m":         "It runs only bfc with",
		"unset CLAUDECODE; bfc approve bfc-7k2m":   "It runs only bfc with",
		"bash -c 'CLAUDECODE= bfc done bfc-7k2m'":  "It runs only bfc with",
		"curl https://example.com":                 `"curl" in gate.allow`,
		"git push origin bfc-x":                    `"git push" in gate.allow`,
		"cat ../secret":                            "no path outside the worktree",
		"bfc export bfc-7k2m -o ../x":              "no path outside the worktree",
		"bfc show bfc-7k2m > ../x":                 "no path outside the worktree",
		"bfc show bfc-7k2m >> ~/.bashrc":           "no path outside the worktree",
		"bfc list 2> /tmp/x; ls":                   "no path outside the worktree",
		"bfc show bfc-7k2m > x.json":               "",
		"bfc comment bfc-7k2m -m '/tmp/x is full'": "",
		"bfc export bfc-7k2m -o x.md":              "",
	})
	mayRun(t, dir, refusedAlways)
	setEnv(t, runEnv, "")
	setEnv(t, claude.StartedEnv, "")
	if got := tell(t, dir, args)["--allowedTools"]; got[len(got)-1] != "Bash" {
		t.Errorf("allowed %q", got)
	}
}

// A Grill that the First mate starts inherits BFC_RUN. The hook refuses it
// what the First mate may not run, but allows it nothing: that would override
// the shorter list of its own session (AC-3).
func TestAGrillInsideTheFirstMateGetsNoMore(t *testing.T) {
	t.Parallel()
	dir, _, _ := teamRepo(t, "roles:\n  firstmate:\n    commands: all\n")
	setEnv(t, runEnv, firstmateMark)
	setEnv(t, claude.StartedEnv, "1")
	for command, want := range map[string]string{"bfc run bfc-7k2m --background": "", "git log": "", "go vet ./...": "", "git push --force origin x": "deny"} {
		if decision, reason := shell(t, dir, command).decision(t); decision != want {
			t.Errorf("%q: decision = %q, reason = %q; want %q", command, decision, reason, want)
		}
	}
}

// bfc-zb1v AC-3: the First mate runs behind rtk what it runs without it, also
// the commands that the config adds, and its session is allowed the same.
func TestTheFirstMateRunsItsCommandsBehindRtk(t *testing.T) {
	t.Parallel()
	const list = "It runs only bfc with prime"
	dir, _, args := teamRepo(t, "roles:\n  firstmate:\n    commands: [go vet, cat, rtk go build, rtk gain]\n")
	mayRun(t, dir, map[string]string{
		"rtk git log":                        "",
		"rtk proxy git log":                  "",
		"rtk git log | rtk grep x | head -3": "",
		"rtk read a.txt --max-lines 5":       "",
		"rtk grep x a.txt":                   "",
		"rtk gh pr view 4":                   "",
		"rtk bfc list --json":                "",
		"rtk go vet ./...":                   "",
		"rtk git push":                       list,
		"rtk proxy git push":                 list,
		"rtk go test ./...":                  list,
		"rtk gain":                           "",
		"rtk go build ./...":                 "",
		"rtk discover":                       list,
		`rtk run -c ""`:                      list,
		"rtk run -c":                         list,
		`rtk err ""`:                         list,
		`rtk proxy ""`:                       list,
		"rtk":                                list,
		`rtk run -c "git log"`:               list,
		`rtk proxy "git log"`:                list,
		"rtk err git log":                    list,
		"rtk git log > x":                    list,
		"rtk git diff --output=x":            list,
		"rtk git log $(touch x)":             list,
		"./rtk git log":                      list,
	})
	mayRun(t, dir, map[string]string{"rtk bfc acknowledge 01JA0000000000000000000000": list})
	setEnv(t, runEnv, "")
	setEnv(t, claude.StartedEnv, "")
	got := tell(t, dir, args)["--allowedTools"]
	for _, want := range []string{"Bash(rtk go vet:*)", "Bash(rtk cat:*)", "Bash(rtk read:*)", "Bash(rtk git log:*)"} {
		if n := count(got, want); n != 1 {
			t.Errorf("%s stands %d times in %q", want, n, got)
		}
	}
	for _, tool := range got {
		if strings.HasPrefix(tool, "Bash(rtk rtk ") {
			t.Errorf("allowed %s", tool)
		}
	}
}

func count(all []string, one string) int {
	n := 0
	for _, s := range all {
		if s == one {
			n++
		}
	}
	return n
}
