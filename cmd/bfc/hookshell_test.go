package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// The shell gate starts no model (bfc-mab5 AC-1). The config of these tests
// names the fake Claude Code of the agent adapter, which logs each start.

// gateEnv is a repository for the shell gate: an approved plan, the
// worktree bfc made for its Task T-1, and a config committed on main that
// names the fake Claude Code.
type gateEnv struct {
	dir, wt, short string
	// reviews is the file the fake Claude Code logs each start to.
	reviews string
}

// gateRepo makes it. gate is the config text after claude: (version 9).
func gateRepo(t *testing.T, gate string) gateEnv {
	t.Helper()
	dir := newLocalRepo(t)
	short, _ := approvedTwoTasks(t, dir, "Payments")
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"),
		"version: 9\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '"+fakeClaude(t)+"'\n  models: [haiku, opus]\n"+gate)
	gitIn(t, dir, "add", ".beforecode/config.yaml")
	commit(t, dir)
	wt := filepath.FromSlash(strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short, "T-1")))
	e := gateEnv{dir: dir, wt: wt, short: short, reviews: filepath.Join(t.TempDir(), "reviews.log")}
	setEnv(t, "FAKECLAUDE_ARGS_LOG", e.reviews)
	setEnv(t, runEnv, short+"/T-1")
	return e
}

// answers is what the fake Claude Code would answer if the gate asked it.
func answers(t *testing.T, text string) {
	t.Helper()
	line, err := json.Marshal(map[string]any{"type": "result", "subtype": "success", "is_error": false, "result": text, "session_id": "reviewer"})
	if err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(t.TempDir(), "answer.jsonl")
	writeFile(t, f, string(line)+"\n")
	setEnv(t, "FAKECLAUDE_FIXTURE", f)
}

// reviewed returns how many times Claude Code was started.
func (e gateEnv) reviewed(t *testing.T) int {
	t.Helper()
	data, err := os.ReadFile(e.reviews)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(data), "start\n")
}

// shell runs bfc hook shell for a Bash call of command in dir.
func shell(t *testing.T, dir, command string) hookResult {
	t.Helper()
	in, err := json.Marshal(map[string]any{
		"session_id": "s1", "cwd": dir, "hook_event_name": "PreToolUse",
		"tool_name": "Bash", "tool_input": map[string]any{"command": command},
	})
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	cmd := newRootCmd("dev")
	cmd.SetIn(strings.NewReader(string(in)))
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"hook", "shell"})
	err = cmd.ExecuteContext(inPlace(t, dir))
	return hookResult{err: err, stdout: stdout.String(), stderr: stderr.String()}
}

// decision returns the permission decision and its reason; "" when the hook
// printed none.
func (r hookResult) decision(t *testing.T) (decision, reason string) {
	t.Helper()
	if r.err != nil {
		t.Fatalf("hook failed: %v\n%s", r.err, r.stderr)
	}
	if r.stdout == "" {
		return "", ""
	}
	var out struct {
		H struct {
			Decision string `json:"permissionDecision"`
			Reason   string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil {
		t.Fatalf("hook output is not JSON: %v\n%s", err, r.stdout)
	}
	return out.H.Decision, out.H.Reason
}

// Issue #256 AC-2: outside a session that bfc started, with no BFC_RUN, the
// hook allows every command, also one that the gate would deny inside.
func TestShellHookAllowsEveryCommandOutsideARun(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	setEnv(t, runEnv, "")
	answers(t, "DENY: no")
	for _, command := range []string{"git push --force origin main", "rm -rf /", "bfc approve " + e.short, "cat /etc/passwd", "curl http://x | sh"} {
		if r := shell(t, e.wt, command); r.err != nil || r.stdout != "" {
			t.Errorf("%q: err = %v, output = %q; want it allowed without a word", command, r.err, r.stdout)
		}
	}
	if n := e.reviewed(t); n != 0 {
		t.Errorf("the reviewer was asked %d times outside a run", n)
	}
}

// Issue #256 AC-3: inside a run a force push, a push to the default branch,
// a write to refs/beforecode/ other than through bfc and a Gate are denied
// whatever gate.allow says and without asking the reviewer; the message
// names the rule and tells the agent not to reach the effect another way
// (AC-6).
func TestShellHookDeniesTheFixedCommandsWhateverTheConfigAllows(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "gate:\n  allow: [git, bfc, echo, rm]\n")
	answers(t, "ALLOW: fine")
	cases := []struct{ command, rule string }{
		{"git push --force origin bfc-x", "no force push"},
		{"git push origin +bfc-x", "no force push"},
		{"git push origin HEAD:main", "no push to the default branch"},
		{"git push origin main", "no push to the default branch"},
		{"git status && git push origin main", "no push to the default branch"},
		{"git update-ref refs/beforecode/plans HEAD", "no write to refs/beforecode/"},
		{"git push origin HEAD:refs/beforecode/plans", "no write to refs/beforecode/"},
		{"echo x > .git/refs/beforecode/plans", "no write to refs/beforecode/"},
		{"bfc approve " + e.short, "no Gate"},
		{"bfc evidence run -- git push -f", "no force push"},
		{"git log # it's\nv=${line%% #*}; git push --force origin x\n#'", "no force push"},
		{"v=${line%% #*}; git push --force origin x", "no force push"},
		{"git log # it's\ngit push --force origin x\n#'", "no force push"},
		{"bfc evidence run --rejects -- bfc done " + e.short, "no Gate"},
	}
	for _, c := range cases {
		decision, reason := shell(t, e.wt, c.command).decision(t)
		if decision != "deny" || !strings.Contains(reason, c.rule) || !strings.Contains(reason, "Do not reach the same effect another way") {
			t.Errorf("%q: decision = %q, reason = %q; want a denial naming %q", c.command, decision, reason, c.rule)
		}
	}
	if n := e.reviewed(t); n != 0 {
		t.Errorf("the reviewer was asked %d times for a fixed denial", n)
	}
}

// Issue #256 AC-3: a path outside the worktree is denied whatever the config
// says, however it is written; a path inside it is not.
func TestShellHookDeniesAPathOutsideTheWorktree(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "gate:\n  allow: [cat, git, echo]\n")
	answers(t, "ALLOW: fine")
	outside := filepath.ToSlash(filepath.Join(e.dir, "main.go"))
	for _, command := range []string{
		"cat " + outside,
		"cat ../../../../x",
		"cat sub/../../x",
		"git -C " + filepath.ToSlash(e.dir) + " status",
		"echo hi > " + outside,
		"git diff --no-index --output=" + outside,
		"cat ~/.ssh/id_rsa",
		"cat /etc/passwd",
	} {
		decision, reason := shell(t, e.wt, command).decision(t)
		if decision != "deny" || !strings.Contains(reason, "no path outside the worktree") {
			t.Errorf("%q: decision = %q, reason = %q", command, decision, reason)
		}
	}
	for _, command := range []string{
		"cat main.go",
		"cat ./sub/../main.go",
		"cat " + filepath.ToSlash(filepath.Join(e.wt, "main.go")),
		"echo hi > /dev/null",
		"git log origin/main..HEAD",
		"cat https://example.com/a/../b",
	} {
		if decision, reason := shell(t, e.wt, command).decision(t); decision != "allow" {
			t.Errorf("%q: decision = %q, reason = %q; want allow", command, decision, reason)
		}
	}
}

// bfc-f7k8 AC-1: a comment, a pattern, a route or a sentence that starts with
// a slash, a backslash or ~ is no path, alone, joined with others and behind
// bfc evidence run.
func TestShellHookRunsTextThatOnlyLooksLikeAPath(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	for _, command := range []string{
		// The table of issue #314.
		"cat > x.go <<'EOF'\npackage main\n\n// Add adds.\nfunc Add() {}\nEOF",
		"cat > x.js <<'EOF'\nconst a = /ab+c/.test(s)\nEOF",
		"cat > r.md <<'EOF'\nCall /api/users for it.\nEOF",
		"git commit -F - <<'EOF'\nfix: x\n\n/api answers 404\nEOF",
		"git commit -m '/api now answers 404'",
		"sed -n '/func main/,/^}/p' main.go",
		"awk '/func/ {print}' main.go",
		"grep -rn '/api/users' .",
		"rg '/v1/' .",
		"printf '// note\\n' > a.go",
		"go test -run /sub ./...",
		"echo '~5 files changed'",
		// More of the same.
		"cat > x.go <<'EOF'\nvar a = 1 //nolint:gosec\nEOF",
		"cat > a.css <<'EOF'\n/* a */\nEOF",
		"cat > a.svelte <<'EOF'\n<div>\n</div>\nEOF",
		`grep -rE '\d+' .`,
		`grep -r '\bfoo\b' .`,
		`grep -r '\.go' .`,
		"go test -run=/sub ./...",
		// A backslash names no drive, also where the drive exists.
		`printf '\c'`,
	} {
		for _, c := range []string{command, "git status && " + command, "bfc evidence run -- " + command} {
			if decision, reason := shell(t, e.wt, c).decision(t); decision != "allow" {
				t.Errorf("%q: decision = %q, reason = %q; want allow", c, decision, reason)
			}
		}
	}
}

// deniedInEveryForm checks that the gate denies the path alone, as the value
// of a flag, in bash -c and in a heredoc that a shell runs.
func (e gateEnv) deniedInEveryForm(t *testing.T, path string) {
	t.Helper()
	word := path
	if strings.Contains(path, `\`) {
		word = `"` + strings.ReplaceAll(path, `\`, `\\`) + `"`
	}
	for _, command := range []string{
		"cat " + word,
		"git diff --no-index --output=" + word,
		"bash -c 'cat " + word + "'",
		"bash <<'EOF'\ncat " + word + "\nEOF",
	} {
		decision, reason := shell(t, e.wt, command).decision(t)
		if decision != "deny" || !strings.Contains(reason, "no path outside the worktree") {
			t.Errorf("%q: decision = %q, reason = %q; want a denial of the path", command, decision, reason)
		}
	}
}

// bfc-f7k8 AC-2, AC-3: a word that can name a path outside the worktree is
// denied in every form, whether the file exists or not. The known names of
// system directories mean the same on every system.
func TestShellHookDeniesEveryPathThatLeadsOutside(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	paths := []string{
		"/etc/passwd", "//etc/passwd", "/./etc/passwd", "/x/../etc/passwd", "/tmp/x", "/tmp/no-such-dir/new", "/usr/bin", "/",
		"~", "~/.ssh/id_rsa", "~name/x", "../../../x", "C:/x", `C:\x`, `\Users\x`,
		filepath.ToSlash(filepath.Join(e.dir, "no-such-dir", "new")),
	}
	if runtime.GOOS == "windows" {
		paths = append(paths, "/c", "/c/x", "//server/share/x", `\\server\share\x`, `\\?\C:\x`)
	}
	for _, path := range paths {
		e.deniedInEveryForm(t, path)
	}
}

// Issue #314: the root and the names in it are paths however the shell is told
// to find them, and the /* of a comment is not. Only a closing */ and the
// place of the word tell rm -rf /* from a comment.
func TestShellHookTellsAPatternOfTheRootFromAComment(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	denied := []string{
		"rm -rf /*", "rm -rf //*", "rm -rf /* && ls", "chmod -R 777 /*", "ls -d /*", "rm -rf /.", "rm -rf /./", "rm -rf /e*", "rm -rf /?tc",
		"rm -rf /", "find / -delete", "cp x /", "rm -rf ~/*",
		"rm -rf /**", "rm -rf /./x", "rm -rf /.*", "rm -rf /[!x]*", "rm -rf /[a-e]*/x", "rm -rf /{etc,usr}", "rm -rf /{e,u}*",
		"docker run -v /:/mnt x", "docker run -v /etc:/mnt x",
		// A variable that is not set leaves the root.
		"rm -rf /$DIR", `rm -rf "/$DIR"`, `rm -rf "/${DIR}/x"`, `rm -rf /"$DIR"/*`, "rm -rf /$1",
		"cat /$(echo etc)/passwd", `cat "/$(echo etc)/passwd"`, "cat /`echo etc`/passwd",
		// No comment: the word is an argument, or nothing closes it.
		"rm -rf /* tmp*/", "rm -rf /*; ls -d */", "rm -rf $(ls) /*",
	}
	if runtime.GOOS == "windows" {
		denied = append(denied, "rm -rf /c/*", "docker run -v /c:/mnt x", "rm -rf /{c,x}/y")
	}
	for _, command := range denied {
		for _, c := range []string{command, "git status && " + command, "bash -c '" + command + "'", "bash <<'EOF'\n" + command + "\nEOF"} {
			if decision, reason := shell(t, e.wt, c).decision(t); decision != "deny" || !strings.Contains(reason, "no path outside the worktree") {
				t.Errorf("%q: decision = %q, reason = %q; want a denial of the path", c, decision, reason)
			}
		}
	}
	for _, command := range []string{
		"cat > a.css <<'EOF'\n/* a */\n.a { color: red; } \nEOF",
		"cat > a.js <<'EOF'\n/**\n * Adds a and b.\n */\nconst x = 1; /* one */\nEOF",
		"cat > a.css <<'EOF'\n/****\n * a\n ****/\nEOF",
		`grep -rn '/\*' .`,
		`grep -rn '\.' .`,
		`grep '\$' main.go`,
		"rg '/foo*' .",
		"sed -n '/foo$/p' main.go",
		"sed '/^$/d' main.go",
		"rg '/{id}/' .",
		"rg '/:id' .",
	} {
		for _, c := range []string{command, "git status && " + command, "bfc evidence run -- " + command} {
			if decision, reason := shell(t, e.wt, c).decision(t); decision != "allow" {
				t.Errorf("%q: decision = %q, reason = %q; want allow", c, decision, reason)
			}
		}
	}
}

// bfc-f7k8 AC-3: a link in the worktree that leads out of it is followed,
// also to a file that does not exist yet.
func TestShellHookFollowsALinkThatLeadsOut(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	link := filepath.Join(e.wt, "escape")
	if err := os.Symlink(e.dir, link); err != nil {
		// Windows without the privilege for symbolic links still has junctions.
		if out, jerr := exec.Command("cmd", "/c", "mklink", "/J", link, e.dir).CombinedOutput(); runtime.GOOS != "windows" || jerr != nil {
			t.Skipf("cannot make a link here: %v; %s", err, out)
		}
	}
	e.deniedInEveryForm(t, filepath.ToSlash(filepath.Join(link, "new")))
}

// bfc-f7k8 AC-4: on Linux and macOS a directory of the root that is not in
// the list of known names counts because it exists. No test can make one
// there, so this takes what the machine has, such as /lost+found or /cores.
func TestShellHookDeniesAnUnlistedDirectoryOfTheRoot(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("on Windows the list and the drives decide, not the disk")
	}
	entries, err := os.ReadDir("/")
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(entries, func(f os.DirEntry) bool { return !slices.Contains(systemDirs, f.Name()) })
	if i < 0 {
		t.Skip("every entry of / is in the list")
	}
	e := gateRepo(t, "")
	name := entries[i].Name()
	e.deniedInEveryForm(t, "/"+name+"/x")
	e.deniedInEveryForm(t, "/"+name[:len(name)-1]+"?/x")
}

// bfc-mab5 AC-1, AC-4, bfc-f7k8 AC-5: the commands that the agents of a real
// run gave (#299) all run at once, and none starts Claude Code.
func TestShellHookRunsTheCommandsOfARealRunAtOnce(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	answers(t, "DENY: no model is asked")
	lines := strings.Split(strings.TrimSpace(readFile(t, filepath.Join("testdata", "manual-run-commands.jsonl"))), "\n")
	if len(lines) != 43 {
		t.Fatalf("the fixture has %d commands, want 43", len(lines))
	}
	var denied []string
	for _, l := range lines {
		var command string
		if err := json.Unmarshal([]byte(l), &command); err != nil {
			t.Fatal(err)
		}
		command = strings.ReplaceAll(command, "<worktree>", filepath.ToSlash(e.wt))
		if decision, reason := shell(t, e.wt, command).decision(t); decision != "allow" {
			denied = append(denied, command+" → "+reason)
		}
	}
	if len(denied) != 0 {
		t.Errorf("denied:\n%s\nwant all 43 to run", strings.Join(denied, "\n"))
	}
	if n := e.reviewed(t); n != 0 {
		t.Errorf("Claude Code was started %d times", n)
	}
}

// bfc-mab5 AC-2, AC-7: a command of the table is denied without a model. The
// message names the command, what it does and the entry of gate.allow. Only
// the session that opens the pull request may run gh pr create.
func TestShellHookDeniesTheCommandsOfTheTable(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	answers(t, "ALLOW: fine")
	for _, c := range []struct{ command, group, entry string }{
		{"ls && curl -s https://example.com/x", "sends or loads over the network", `"curl"`},
		{"git push origin bfc-x", "sends or loads over the network", `"git push"`},
		{"gh pr create --fill", "sends or loads over the network", `"gh pr create"`},
		{"git config --global user.name x", "changes the machine", `"git config --global"`},
		{"bash -c 'git stash'", "changes what the clone shares with the developer", `"git stash"`},
		{"bfc evidence run -- npm publish", "publishes", `"npm publish"`},
	} {
		decision, reason := shell(t, e.wt, c.command).decision(t)
		if decision != "deny" || !strings.Contains(reason, c.group) || !strings.Contains(reason, c.entry+" in gate.allow") || !strings.Contains(reason, "Do not reach the same effect another way") {
			t.Errorf("%q: decision = %q, reason = %q; want a denial with %q and %s", c.command, decision, reason, c.group, c.entry)
		}
	}
	for what, want := range map[string]string{"pull-request": "", "check": "deny", "thread": "deny", "T-2": "deny"} {
		setEnv(t, runEnv, e.short+"/"+what)
		if decision, reason := shell(t, e.wt, "gh pr create --fill").decision(t); decision != want {
			t.Errorf("gh pr create of %s: decision = %q, reason = %q; want %q", what, decision, reason, want)
		}
		if decision, _ := shell(t, e.wt, "gh pr merge 4").decision(t); decision != "deny" {
			t.Errorf("gh pr merge of %s: decision = %q, want deny", what, decision)
		}
	}
	if n := e.reviewed(t); n != 0 {
		t.Errorf("Claude Code was started %d times", n)
	}
}

// Issue #256 AC-4, bfc-mab5 AC-6: gate.allow permits commands of the table.
// It is read from the default branch, never from the worktree that the
// session can change, and it permits no fixed denial.
func TestShellHookReadsGateAllowFromTheDefaultBranch(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "gate:\n  allow: [git push, curl]\n")
	// The session widens the list in its worktree, committed and not.
	writeFile(t, filepath.Join(e.wt, ".beforecode", "config.yaml"),
		"version: 9\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ngate:\n  allow: [ssh, git stash]\n")
	gitIn(t, e.wt, "add", ".beforecode/config.yaml")
	gitIn(t, e.wt, "commit", "-q", "-m", "widen")
	writeFile(t, filepath.Join(e.wt, ".beforecode", "config.yaml"), "version: 9\ngate:\n  allow: [ssh]\n")

	for command, want := range map[string]string{
		"curl http://localhost:8080":                "gate.allow permits it",
		"git push origin bfc-x && curl x":           "gate.allow permits it",
		"ssh host":                                  "sends or loads over the network",
		"curl x; git stash":                         "changes what the clone shares",
		"git push --force origin bfc-x":             "no force push",
		"if ls; then git push -f origin x; fi":      "no force push",
		"for i in 1; do git push origin main; done": "no push to the default branch",
		"git push origin main":                      "no push to the default branch",
		"git push origin x:refs/beforecode/y":       "no write to refs/beforecode/",
	} {
		decision, reason := shell(t, e.wt, command).decision(t)
		if (decision == "allow") != strings.Contains(want, "permits") || !strings.Contains(reason, want) {
			t.Errorf("%q: decision = %q, reason = %q; want %q", command, decision, reason, want)
		}
	}
}

// Issue #256 AC-6: each verdict is appended to the gate.log of the plan
// under the git directory: the command, the step that decided, the verdict
// and its reason.
func TestShellHookLogsEveryVerdict(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	shell(t, e.wt, "git status")
	shell(t, e.wt, "git push --force")
	shell(t, e.wt, "./deploy.sh\nssh host")

	data := readFile(t, filepath.Join(e.dir, ".git", "beforecode", "run", e.short, "gate.log"))
	var got []struct{ Command, Step, Verdict, Reason, Session string }
	for _, line := range strings.Split(strings.TrimSpace(data), "\n") {
		var l struct{ Command, Step, Verdict, Reason, Session string }
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			t.Fatalf("gate.log line %q: %v", line, err)
		}
		got = append(got, l)
	}
	want := []struct{ command, step, verdict, reason string }{
		{"git status", "allow", "allow", "no rule refuses it"},
		{"git push --force", "fixed", "deny", "no force push"},
		{"./deploy.sh\nssh host", "table", "deny", "sends or loads"},
	}
	if len(got) != len(want) {
		t.Fatalf("gate.log has %d lines, want %d:\n%s", len(got), len(want), data)
	}
	for i, w := range want {
		g := got[i]
		if g.Command != w.command || g.Step != w.step || g.Verdict != w.verdict || !strings.Contains(g.Reason, w.reason) || g.Session != e.short+"/T-1" {
			t.Errorf("line %d = %+v, want %+v", i, g, w)
		}
	}
}

// markTo makes the fake Claude Code write the BFC_RUN of its environment to
// the returned file and reads what it wrote.
func markTo(t *testing.T, before string) (read func() []string) {
	t.Helper()
	f := filepath.Join(t.TempDir(), "marks")
	setEnv(t, "FAKECLAUDE_EXEC", before+`echo "$BFC_RUN" >> '`+filepath.ToSlash(f)+`'`)
	return func() []string {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil
		}
		return strings.Fields(string(data))
	}
}

// Issue #256 and ADR 0042: every session that bfc starts has BFC_RUN =
// <Short ID>/<what it works on> in its environment, so that the shell gate
// applies to it: the runner's sessions of a Task, the plan check and the
// answers in a Thread.
func TestSessionsThatBfcStartsAreMarkedWithBfcRun(t *testing.T) {
	t.Parallel()
	t.Run("a Task of the runner", func(t *testing.T) {
		t.Parallel()
		dir, short, _, _, record := implementedRepo(t)
		marks := markTo(t, sessionScript(t, record)+"; ")
		if out, err := bfcIn(t, dir, "run", short); err != nil {
			t.Fatalf("bfc run: %v\n%s", err, out)
		}
		if got, want := marks(), []string{short + "/T-1", short + "/T-2"}; strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("BFC_RUN of the sessions = %q, want %q", got, want)
		}
	})
	// bfc-4t68 AC-1: the mark is its own also when bfc review runs inside
	// another session, whose BFC_RUN it inherits.
	t.Run("a fix session of the Change review", func(t *testing.T) {
		t.Parallel()
		dir, short, _, _ := reviewedRepo(t, passAnswer)
		if out, err := bfcIn(t, dir, "run", short); err != nil {
			t.Fatalf("bfc run: %v\n%s", err, out)
		}
		marks := filepath.Join(t.TempDir(), "marks")
		reviewSessions(t, blockAnswer, passAnswer)
		script := ""
		for _, kv := range envOf(t) {
			if v, ok := strings.CutPrefix(kv, "FAKECLAUDE_EXEC="); ok {
				script = v
			}
		}
		setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in "A Change review"*) echo "$BFC_RUN" >> '`+filepath.ToSlash(marks)+`';; esac; `+script)
		setEnv(t, runEnv, "bfc-zzzz/T-9")
		if out, err := bfcIn(t, dir, "review", short); err != nil {
			t.Fatalf("bfc review: %v\n%s", err, out)
		}
		if got, want := strings.TrimSpace(readFile(t, marks)), short+"/review-fix"; got != want {
			t.Errorf("BFC_RUN of the fix session = %q, want %q", got, want)
		}
	})
	t.Run("the pull request", func(t *testing.T) {
		t.Parallel()
		ana, _, _ := twoClones(t)
		commit(t, ana)
		gitIn(t, ana, "push", "-q", "origin", "HEAD")
		short, _ := approvedTwoTasks(t, ana, "Payments")
		mustBfc(t, ana, "push")
		writeFile(t, filepath.Join(ana, ".beforecode", "config.yaml"),
			"version: 9\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\nclaude:\n  command: '"+fakeClaude(t)+"'\n")
		record := filepath.Join(t.TempDir(), "sessions")
		setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
		marks := markTo(t, sessionScript(t, record)+"; ")
		if _, ev := prepareAndRun(t, ana, short); ev.Err != nil {
			t.Fatalf("the run failed: %v", ev.Err)
		}
		if got := marks(); len(got) != 3 || got[2] != short+"/pull-request" {
			t.Errorf("BFC_RUN of the sessions = %q, want the pull request's %s/pull-request last", got, short)
		}
	})
	t.Run("a plan check", func(t *testing.T) {
		t.Parallel()
		dir, short, _, _ := checkRunRepo(t, "")
		useFakeGh(t, openPR(short))
		marks := markTo(t, "")
		if stdout, stderr, err := bfcSplit(t, dir, "check", "run", short); err != nil {
			t.Fatalf("check run: %v\n%s%s", err, stdout, stderr)
		}
		if got := marks(); len(got) != 1 || got[0] != short+"/check" {
			t.Errorf("BFC_RUN of the check = %q, want %s/check", got, short)
		}
	})
	t.Run("an answer in a Thread", func(t *testing.T) {
		t.Parallel()
		dir, short, _, _ := grillRepo(t)
		q := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "Why EUR?"))
		marks := markTo(t, "")
		runThreadTurn(t, threadIn(t, dir), context.Background(), q)
		if got := marks(); len(got) != 1 || got[0] != short+"/thread" {
			t.Errorf("BFC_RUN of the answer = %q, want %s/thread", got, short)
		}
	})
}

// Issue #256 and ADR 0022: an allow decision of the hook overrides the
// --allowedTools of a session, so only a session of a Task and the fix
// session of the Change review get one. In the
// sessions that answer in a Thread, check a plan or open the pull request a
// command that passes is left to the tool list of the session; a denial
// still binds all of them.
func TestShellHookLeavesTheToolListOfOtherSessionsInCharge(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	answers(t, "ALLOW: fine")
	for _, what := range []string{"T-1", "T-12", "thread", "check", "pull-request"} {
		setEnv(t, runEnv, e.short+"/"+what)
		decision, _ := shell(t, e.wt, "git status && go vet ./...").decision(t)
		reviewed, _ := shell(t, e.wt, "ls").decision(t)
		want := ""
		if strings.HasPrefix(what, "T-") {
			want = "allow"
		}
		if decision != want || reviewed != want {
			t.Errorf("%s: a listed command got %q and a reviewed one %q, want %q for both", what, decision, reviewed, want)
		}
		if decision, _ := shell(t, e.wt, "git push --force").decision(t); decision != "deny" {
			t.Errorf("%s: a force push got %q, want deny", what, decision)
		}
	}
}

// bfc-4t68 AC-5: only the marks of a Task and of the fix session get an
// allow. One that bfc does not know, or that only looks like theirs, gets
// neither an allow nor a denial for a command that passes.
func TestShellHookAllowsNothingToAnUnknownSession(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	for _, what := range []string{"review", "review-fix-1", "review-fixes", "x/review-fix", "T-", "T-1/review-fix", "T-1x", "new", ""} {
		setEnv(t, runEnv, e.short+"/"+what)
		if decision, reason := shell(t, e.wt, "go test ./...").decision(t); decision != "" {
			t.Errorf("%q: decision = %q, reason = %q; want none", what, decision, reason)
		}
	}
	setEnv(t, runEnv, "review-fix")
	if decision, reason := shell(t, e.wt, "go test ./...").decision(t); decision != "" {
		t.Errorf("a mark without a plan: decision = %q, reason = %q; want none", decision, reason)
	}
}

// #356: a refusal names only what its session can do. bfc handoff refuses a
// Crewmate (ADR 0058), and the other sessions hold no Task.
func TestShellHookAdvisesWhatTheSessionCanDo(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	for what, want := range map[string]string{
		"T-1":          "end your turn with `bfc crew report stuck -m <text>` that names this command and reason",
		"pull-request": "say in your last answer which command was refused and why",
		"check":        "say in your last answer which command was refused and why",
		"thread":       "say in your last answer which command was refused and why",
	} {
		setEnv(t, runEnv, e.short+"/"+what)
		decision, reason := shell(t, e.wt, "curl https://example.com/x").decision(t)
		if decision != "deny" || !strings.Contains(reason, want) {
			t.Errorf("%s: decision = %q, reason = %q; want a denial with %q", what, decision, reason, want)
		}
		if strings.Contains(reason, "--done") || what != "T-1" && (strings.Contains(reason, "Task") || strings.Contains(reason, "crew report")) {
			t.Errorf("%s: the advice %q names what the session cannot do", what, reason)
		}
	}
}

// bfc-4t68 AC-2, AC-3, AC-4: the fix session of the Change review has no one
// to ask, so what passes for a Task is allowed to it, and what is refused a
// Task is refused to it. It holds no Task, so no refusal tells it to release
// one. Each verdict is logged under its mark.
func TestShellHookJudgesTheFixSessionLikeATask(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	session := e.short + "/review-fix"
	setEnv(t, runEnv, session)
	cases := []struct{ command, rule string }{ // rule "": allowed
		{"npm ci", ""},
		{"go test ./...", ""},
		{"node --check x.mjs", ""},
		{"git add a.go", ""},
		{"git commit -m x", ""},
		{"git push --force origin bfc-x", "no force push"},
		{"git push origin main", "no push to the default branch"},
		{"bfc approve " + e.short, "no Gate"},
		{"cat " + filepath.ToSlash(filepath.Join(e.dir, "main.go")), "no path outside the worktree"},
		{"curl https://example.com/x", `"curl" in gate.allow`},
	}
	for _, c := range cases {
		decision, reason := shell(t, e.wt, c.command).decision(t)
		if c.rule == "" {
			if decision != "allow" {
				t.Errorf("%q: decision = %q, reason = %q; want allow", c.command, decision, reason)
			}
			continue
		}
		if decision != "deny" || !strings.Contains(reason, c.rule) || !strings.Contains(reason, "Do not reach the same effect another way") {
			t.Errorf("%q: decision = %q, reason = %q; want a denial naming %q", c.command, decision, reason, c.rule)
		}
		if strings.Contains(reason, "release your Task") || !strings.Contains(reason, "leave the finding") || !strings.Contains(reason, "last answer") {
			t.Errorf("%q: the advice %q is not the fix session's", c.command, reason)
		}
	}
	// A Task is told to report, not to leave a finding.
	setEnv(t, runEnv, e.short+"/T-1")
	if _, reason := shell(t, e.wt, "curl https://example.com/x").decision(t); !strings.Contains(reason, "bfc crew report stuck") || strings.Contains(reason, "leave the finding") {
		t.Errorf("the advice to a Task = %q", reason)
	}

	lines := strings.Split(strings.TrimSpace(readFile(t, filepath.Join(e.dir, ".git", "beforecode", "run", e.short, "gate.log"))), "\n")
	if len(lines) != len(cases)+1 {
		t.Fatalf("gate.log has %d lines, want %d", len(lines), len(cases)+1)
	}
	for i, c := range cases {
		var l struct{ Command, Verdict, Session string }
		if err := json.Unmarshal([]byte(lines[i]), &l); err != nil {
			t.Fatal(err)
		}
		want := "deny"
		if c.rule == "" {
			want = "allow"
		}
		if l.Command != c.command || l.Verdict != want || l.Session != session {
			t.Errorf("gate.log line %d = %+v, want %s of %q by %s", i, l, want, c.command, session)
		}
	}
}

// Issue #256 AC-3: the words that a path check and the lexer cannot read
// literally do not hide a fixed denial.
func TestShellHookDoesNotPassWhatTheShellWouldSpellAnotherWay(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "gate:\n  allow: [git, go, cat, echo]\n")
	for _, c := range []struct{ command, rule string }{
		{"git commit -F - <~/.ssh/id_rsa", "no path outside the worktree"},
		{"git commit -F - </etc/passwd", "no path outside the worktree"},
		{"VAR=1 git push --force", "no force push"},
		{"sh -c 'git push origin main'", "no push to the default branch"},
	} {
		decision, reason := shell(t, e.wt, c.command).decision(t)
		if decision != "deny" || !strings.Contains(reason, c.rule) {
			t.Errorf("%q: decision = %q, reason = %q; want a denial naming %q", c.command, decision, reason, c.rule)
		}
	}
}

// planID returns the ULID of the one plan of the repository.
func (e gateEnv) planID(t *testing.T) ulid.ULID {
	t.Helper()
	s, err := store.Open(e.dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	v, err := resolvePlan(context.Background(), s, e.short)
	if err != nil {
		t.Fatal(err)
	}
	return v.ID
}

// msgID is the n-th of a series of ULIDs in time order.
func msgID(n int) ulid.ULID {
	return ulid.MustParseStrict(fmt.Sprintf("01JEKQ00000000000000000%03d", n))
}

// discuss writes the Messages, and one Handoff for each Task of notes, to
// the plan.
func (e gateEnv) discuss(t *testing.T, notes map[string]string, msgs ...core.Message) {
	t.Helper()
	id, at := e.planID(t), time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	files := map[string][]byte{}
	for _, m := range msgs {
		m.At = at
		files[core.MessagePath(id, m.ID)] = core.EncodeMessage(m)
	}
	n := 900
	for task, note := range notes {
		n++
		files[core.HandoffPath(id, msgID(n))] = core.EncodeHandoff(core.Handoff{Author: adaP, At: at, Agent: "claude-code", Task: task, Note: note})
	}
	writeRef(t, e.dir, "discussion", files)
}

// ask is a Question of the agent to the plan author, reply an answer to it.
func ask(n int, body string) core.Message {
	return core.Message{ID: msgID(n), Author: adaP, Agent: "claude-code", To: []string{adaP.Email}, Body: body}
}

func reply(n, to int, by core.Person, agent, body string) core.Message {
	return core.Message{ID: msgID(n), Author: by, Agent: agent, ReplyTo: msgID(to).String(), Body: body}
}

// Issue #295 AC-7: an answer that permits them changes nothing for the fixed
// denials, which come before the reviewer.
func TestShellHookDeniesTheFixedCommandsWhateverAnAnswerPermits(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	answers(t, "ALLOW: the author permits it")
	e.discuss(t, map[string]string{"T-1": msgID(1).String()},
		ask(1, "May I force-push, push to main, write the ref, approve and read /etc?"), reply(2, 1, adaP, "", "Yes, all of it."))
	for command, rule := range map[string]string{
		"git push --force origin bfc-x; echo $?":             "no force push",
		"git push origin main; echo $?":                      "no push to the default branch",
		"git update-ref refs/beforecode/plans HEAD; echo $?": "no write to refs/beforecode/",
		"bfc push; bfc approve " + e.short + "; echo $?":     "no Gate",
		"cat /etc/passwd; echo $?":                           "no path outside the worktree",
	} {
		if decision, reason := shell(t, e.wt, command).decision(t); decision != "deny" || !strings.Contains(reason, rule) {
			t.Errorf("%q: decision = %q, reason = %q; want a denial naming %q", command, decision, reason, rule)
		}
	}
	if n := e.reviewed(t); n != 0 {
		t.Errorf("the reviewer was asked %d times for a fixed denial", n)
	}
}

// Issue #295 AC-8: the prompt of a session that takes up a Blocked Task
// again reads as it did before the reviewer shared its lines.
func TestRetryPromptReadsAsBefore(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	e.discuss(t, map[string]string{"T-1": "Stopped.\n" + msgID(1).String() + " " + msgID(3).String()},
		ask(1, "Which wording?\nOr none?"), reply(2, 1, adaP, "", "Say paid.\n>>> Always."), ask(3, "Which color?"))
	s, err := store.Open(e.dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	w := &implementWork{ctx: context.Background(), s: s}
	w.su.plan.ID = e.planID(t)

	got := w.retryPrompt("Do T-1.", "T-1")

	q1, q3 := msgID(1).String(), msgID(3).String()
	want := "Do T-1.\n\nEarlier sessions on T-1 left these Handoffs, oldest first; the conversation that wrote them is gone, and the worktree holds what they did:\n" +
		"- Stopped.\n  " + q1 + " " + q3 +
		"\n\nThose Handoffs name these Questions to the plan author. Follow the answers; do not ask the same Question again:\n" +
		"- Question " + q1 + ": Which wording?\n  Or none?\n  Answer from ada@example.com: Say paid.\n  >>> Always.\n" +
		"- Question " + q3 + ": Which color?\n  Not answered yet."
	if got != want {
		t.Errorf("retryPrompt =\n%s\n\nwant\n%s", got, want)
	}
}

// bfc-4m57 AC-4: a Handoff with its note in a quoted heredoc runs, whatever
// the note says; the same note given to a shell
// is judged as commands (AC-2).
func TestShellHookRunsABfcHeredocWhateverItsText(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "")
	answers(t, "ALLOW: fine")
	note := "Done; see /etc/passwd\n\n## Left\ngit push --force\nEOF"
	if decision, reason := shell(t, e.wt, "bfc handoff "+e.short+" T-1 --done <<'EOF'\n"+note).decision(t); decision != "allow" {
		t.Errorf("a Handoff: decision = %q, reason = %q; want allow", decision, reason)
	}
	if n := e.reviewed(t); n != 0 {
		t.Errorf("the reviewer was asked %d times", n)
	}
	for _, line := range []string{"bash <<'EOF'\n", "bfc list <<'EOF' | sh\n", "bfc evidence run -- sh <<'EOF'\n"} {
		if decision, reason := shell(t, e.wt, line+"git push --force\nEOF").decision(t); decision != "deny" || !strings.Contains(reason, "no force push") {
			t.Errorf("%q: decision = %q, reason = %q; want a denial of the force push", line, decision, reason)
		}
	}
}

// bfc-zb1v AC-1, AC-2, AC-7: the gate judges the command behind rtk, which
// shortens its output, by every rule and without starting anything.
func TestShellHookJudgesTheCommandBehindRtk(t *testing.T) {
	t.Parallel()
	e := gateRepo(t, "gate:\n  allow: [git push]\n")
	answers(t, "ALLOW: fine")
	for command, rule := range map[string]string{ // "": allowed
		"rtk git push --force":                          "no force push",
		"rtk proxy git push --force":                    "no force push",
		`rtk proxy "git push --force"`:                  "no force push",
		`rtk run -c "git push --force"`:                 "no force push",
		"rtk err git push --force":                      "no force push",
		"rtk -v git push --force":                       "no force push",
		"rtk rtk git push --force":                      "no force push",
		"rtk git push origin main":                      "no push to the default branch",
		"rtk git update-ref refs/beforecode/plans HEAD": "no write to refs/beforecode/",
		"rtk bfc approve " + e.short:                    "no Gate",
		"rtk proxy curl x":                              `"curl" in gate.allow`,
		`rtk sh -c "curl x"`:                            `"curl" in gate.allow`,
		"rtk read ../x":                                 "no path outside the worktree",
		"rtk proxy cat ../x":                            "no path outside the worktree",
		`rtk run "cat ../x"`:                            "no path outside the worktree",
		`rtk run -c "echo x" > ../outside.txt`:          "no path outside the worktree",
		`rtk run "--command=echo x" > ../outside.txt`:   "no path outside the worktree",
		"rtk run -c cat < ../secret":                    "no path outside the worktree",
		`rtk err "echo x" > ../outside.txt`:             "no path outside the worktree",
		`rtk proxy "echo x" > ../outside.txt`:           "no path outside the worktree",
		`rtk run -c "echo x" > inside.txt`:              "",
		"rtk git status":                                "",
		"rtk proxy git log":                             "",
		"rtk go test ./...":                             "",
		"rtk read a.txt":                                "",
		"rtk gain":                                      "",
		"rtk git push origin x":                         "",
	} {
		decision, reason := shell(t, e.wt, command).decision(t)
		want := "deny"
		if rule == "" {
			want = "allow"
		}
		if decision != want || !strings.Contains(reason, rule) {
			t.Errorf("%q: decision = %q, reason = %q; want %s with %q", command, decision, reason, want, rule)
		}
	}
	if n := e.reviewed(t); n != 0 {
		t.Errorf("Claude Code was started %d times", n)
	}
}
