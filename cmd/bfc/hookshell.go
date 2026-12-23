package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/shellgate"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is the shell gate of the sessions that bfc starts (ADR 0042):
// bfc hook shell, the PreToolUse hook on Bash. It refuses the fixed denials
// and the commands of a short table that gate.allow does not permit; every
// other command runs. The First mate has a list of commands instead, and the
// fixed denials hold for it too (ADR 0051). Outside a session that bfc started, which bfc marks
// with BFC_RUN, the hook allows every command.

func newHookShellCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "shell",
		Short: "Claude Code PreToolUse hook on Bash: the gate on the commands of the sessions bfc starts",
		Long: `Claude Code PreToolUse hook on Bash (ADR 0042). It judges the commands of
the sessions that bfc starts, which have BFC_RUN=<Short ID>/<what> in their
environment, and allows every command of any other session.

A command runs unless one of these refuses it:

  1. Always refused: a force push, a push to the default branch, a write to
     refs/beforecode/ other than through bfc, a Gate, and a path outside the
     session's worktree.
  2. Refused unless gate.allow of .beforecode/config.yaml lists it: what sends
     or loads over the network (curl, ssh, git push, gh except to read),
     changes the machine (sudo, powershell, git config --global), changes what
     the clone shares with the developer (git stash, git clean, git branch
     except to list) or publishes (npm publish). The session that opens the
     pull request may run gh pr create.

Each command of a line is judged, also in bash -c and behind bfc evidence run
[--rejects] --. gate.allow is read from the default branch's copy of the
config, which the session cannot change. Each verdict is appended to
.git/beforecode/run/<Short ID>/gate.log.`,
		Args: cobra.NoArgs,
		RunE: runShellHook,
	}
}

// denialAdvice ends every denial: an agent that is refused must not look
// for another way to the same effect (ADR 0042).
const denialAdvice = " Do not reach the same effect another way, with another command, option or path. " +
	"If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason."

func runShellHook(cmd *cobra.Command, _ []string) error {
	mark, _ := lookupEnv(cmd, runEnv)
	if mark == "" {
		return nil
	}
	var in preToolUse
	if err := json.NewDecoder(cmd.InOrStdin()).Decode(&in); err != nil {
		return deny(cmd, "bfc hook shell cannot read the PreToolUse input, so it cannot judge the command: "+err.Error())
	}
	command, _ := in.ToolInput["command"].(string)
	if in.ToolName != "Bash" || strings.TrimSpace(command) == "" {
		return nil
	}
	g := &shellGate{cmd: cmd, mark: mark, command: command, cwd: in.Cwd}
	if mark == firstmateMark {
		if refusal := g.judgeFirstmate(); refusal != "" {
			return deny(cmd, refusal)
		}
		// A Grill that the First mate starts inherits its mark, and an allow
		// would override the shorter list of its session.
		if kind, _ := lookupEnv(cmd, claude.StartedEnv); kind != firstmateMark {
			return nil
		}
		// The list of its session is the same, but a hook of the developer may
		// rewrite the command, as one that shortens outputs does, and in
		// dontAsk mode Claude Code then refuses what bfc let pass.
		return allow(cmd, "bfc hook shell: a command of the First mate")
	}
	verdict := g.judge()
	g.log(verdict)
	if verdict.allow {
		// An allow decision overrides the --allowedTools of the session, so
		// only a session that works on a Task gets one. The thread, check and
		// pull-request sessions keep their own tool list, which is what ADR
		// 0022 and ADR 0035 promise of them: a command that passes is neither
		// allowed nor denied here.
		if taskMark.MatchString(mark) {
			return allow(cmd, "bfc hook shell: "+verdict.reason)
		}
		return nil
	}
	return deny(cmd, "bfc hook shell denied this command ("+verdict.step+"): "+verdict.reason+"."+denialAdvice)
}

// taskMark matches the BFC_RUN of a session that works on a Task.
var taskMark = regexp.MustCompile(`^[^/]+/T-[0-9]+$`)

// verdict is the decision on one command and what decided it.
type verdict struct {
	allow  bool
	step   string // "fixed", "table", "allow" or "error"
	reason string
}

type shellGate struct {
	cmd     *cobra.Command
	mark    string // BFC_RUN
	command string
	cwd     string

	// root is the root of the session's worktree and common the git
	// directory that its worktrees share, both set by judge.
	root, common string
}

// shortID is the Short ID of the plan the session works on.
func (g *shellGate) shortID() string {
	id, _, _ := strings.Cut(g.mark, "/")
	return id
}

// repo reads the repository from the session's directory.
func (g *shellGate) repo() repoGit { return repoGit{g.cmd.Context(), g.cwd, extraEnv(g.cmd)} }

// open finds the repository that the command runs in.
func (g *shellGate) open() (*store.Store, error) {
	wd, err := workDir(g.cmd)
	if err != nil {
		return nil, err
	}
	if g.cwd == "" {
		g.cwd = wd
	}
	s, err := openStoreAt(g.cmd, g.cwd)
	if err != nil {
		return nil, fmt.Errorf("cannot read the repository of %s: %w", g.cwd, err)
	}
	g.root = s.Root()
	if g.common, err = s.CommonDir(g.cmd.Context()); err != nil {
		return nil, fmt.Errorf("cannot find the git directory: %w", err)
	}
	return s, nil
}

// judgeFirstmate says why the First mate may not run the command, "" when it
// may: it has its own commands and those of the config, or with commands: all
// what a Task may run, and the fixed denials hold for all of them (ADR 0051).
func (g *shellGate) judgeFirstmate() string {
	s, err := g.open()
	if err != nil {
		return firstmateCannot + err.Error()
	}
	line := shellgate.Parse(g.command)
	refusal := firstmateRefusal(line, nil)
	// A Gate stands only in a line of its own commands: another one could hide
	// from bfc that an agent takes it (env -u CLAUDECODE bfc approve), and then
	// nobody checks the developer's words (ADR 0049).
	gate := shellgate.Fixed(line, shellgate.Facts{Gates: core.Gates})
	hasGate := gate != nil && gate.Rule == shellgate.RuleGate
	if refusal != "" && !hasGate { // the config is read only for a line that needs it
		role, err := loadRole(g.cmd.Context(), s, roleFirstmate)
		switch {
		case err != nil:
			return firstmateCannot + err.Error()
		case !role.AllCommands:
			refusal = firstmateRefusal(line, role.Commands)
		default:
			refusal = ""
			if v := g.table(line); !v.allow {
				refusal = firstmateCannot + v.reason + "."
			}
		}
	}
	if refusal != "" {
		return refusal
	}
	d, err := g.fixed(line)
	switch {
	case err != nil:
		return firstmateCannot + err.Error()
	case d != nil:
		return firstmateCannot + d.Rule + ": " + d.Reason + "."
	}
	return ""
}

func (g *shellGate) judge() verdict {
	if _, err := g.open(); err != nil {
		return verdict{false, "error", err.Error()}
	}
	line := shellgate.Parse(g.command)

	// Step 1: fixed denials.
	if d, err := g.fixed(line); err != nil {
		return verdict{false, "error", err.Error()}
	} else if d != nil {
		return verdict{false, "fixed", d.Rule + ": " + d.Reason}
	}

	return g.table(line)
}

// table is step 2. The config is read only for a command that is in the table.
func (g *shellGate) table(line shellgate.Line) verdict {
	refusal := shellgate.Refused(line, g.permitted())
	if refusal == nil {
		return verdict{true, "allow", "no rule refuses it"}
	}
	cfg, err := g.repo().config()
	if err != nil {
		return verdict{false, "error", err.Error()}
	}
	if refusal = shellgate.Refused(line, append(g.permitted(), cfg.Allow...)); refusal == nil {
		return verdict{true, "allow", "gate.allow permits it"}
	}
	return verdict{false, "table", fmt.Sprintf("`%s` %s; only a person can permit it, with the entry %q in gate.allow of the default branch's %s",
		clip(refusal.Command, 120), refusal.Group, refusal.Entry, config.Path)}
}

// permitted are the commands of the table that the session needs for its
// own work: the one that opens the pull request opens it.
func (g *shellGate) permitted() []string {
	if _, what, _ := strings.Cut(g.mark, "/"); what == pullRequestWork {
		return []string{"gh pr create"}
	}
	return nil
}

// openStoreAt is openStore for the directory dir.
func openStoreAt(cmd *cobra.Command, dir string) (*store.Store, error) {
	return store.Open(dir, extraEnv(cmd)...)
}

// fixed is step 1. It returns the first fixed denial the command reaches.
func (g *shellGate) fixed(line shellgate.Line) (*shellgate.Denial, error) {
	facts := shellgate.Facts{Gates: gateCommands}
	if g.mark == firstmateMark { // bfc checks its Gates against the developer's words (ADR 0049)
		facts.Gates = slices.DeleteFunc(slices.Clone(gateCommands), func(c string) bool { return slices.Contains(core.Gates, c) })
	}
	if line.MentionsPush() {
		facts.Default, _ = g.repo().defaultBranch()
		facts.Current, _ = g.repo().git("symbolic-ref", "--short", "-q", "HEAD")
	}
	if d := shellgate.Fixed(line, facts); d != nil {
		return d, nil
	}
	root := realPath(g.root)
	// The First mate's own bfc commands take IDs and texts, such as a message
	// that starts with /login, and no path. A line that only the config lets
	// through may name one anywhere, as in bfc export -o or after a >, so
	// there every word is judged, as for a Task.
	own := g.mark == firstmateMark && firstmateRefusal(line, nil) == ""
	for _, words := range line.Commands() {
		if own && words[0] == "bfc" {
			continue
		}
		for _, w := range words {
			if where, outside := outsideRoot(root, g.cwd, w); outside {
				return &shellgate.Denial{
					Rule:   shellgate.RuleOutside,
					Reason: fmt.Sprintf("%s resolves to %s, outside the worktree %s that this session works in; name only paths inside it", w, filepath.ToSlash(where), filepath.ToSlash(root)),
				}, nil
			}
		}
	}
	return nil, nil
}

// ignorablePaths are the names of the devices a command may always use.
var ignorablePaths = []string{"/dev/null", "/dev/stdin", "/dev/stdout", "/dev/stderr", "/dev/tty", "NUL"}

// drivePath matches a path with a Windows drive, also in the form /c/dir
// that the shell of Git for Windows uses.
var (
	winDrive  = regexp.MustCompile(`^[A-Za-z]:[\\/]`)
	msysDrive = regexp.MustCompile(`^/([A-Za-z])(/|$)`)
)

// outsideRoot reports whether the word names a path that, links followed,
// is outside root, and where it leads. A word is a path when it starts with
// /, \, ~ or a drive, or has a .. segment; so is the value of a --flag=value.
// A relative path is relative to cwd.
func outsideRoot(root, cwd, word string) (string, bool) {
	for _, c := range []string{word, afterEquals(word)} {
		if c == "" || strings.Contains(c, "://") || slices.Contains(ignorablePaths, c) {
			continue
		}
		slash := strings.ReplaceAll(c, `\`, "/")
		var abs string
		switch {
		case strings.HasPrefix(c, "~"):
			return c, true // the home directory is never the worktree
		case runtime.GOOS == "windows" && msysDrive.MatchString(slash):
			abs = filepath.FromSlash(strings.ToUpper(slash[1:2]) + ":" + slash[2:])
		case winDrive.MatchString(c), filepath.IsAbs(c):
			abs = c
		case strings.HasPrefix(slash, "/"):
			return c, true // rooted, but not at a drive of this system
		case slices.Contains(strings.Split(slash, "/"), ".."):
			abs = filepath.Join(cwd, c)
		default:
			continue
		}
		real := followLinks(abs)
		rel, err := filepath.Rel(root, real)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return real, true
		}
	}
	return "", false
}

// afterEquals is the value of a --flag=value word, "" for any other word.
func afterEquals(w string) string {
	if !strings.HasPrefix(w, "-") {
		return ""
	}
	_, v, _ := strings.Cut(w, "=")
	return v
}

func clip(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// log appends the verdict to .git/beforecode/run/<Short ID>/gate.log, one
// JSON line each: the command, the step that decided, the verdict and its
// reason. A log that cannot be written does not change the verdict.
func (g *shellGate) log(v verdict) {
	if g.common == "" {
		return
	}
	short := g.shortID()
	if !shortIDName.MatchString(short) {
		short = "unknown"
	}
	line, err := json.Marshal(map[string]any{
		"time": time.Now().UTC().Format(time.RFC3339), "session": g.mark, "command": g.command,
		"step": v.step, "verdict": map[bool]string{true: "allow", false: "deny"}[v.allow], "reason": v.reason,
	})
	if err != nil {
		return
	}
	dir := filepath.Join(g.common, filepath.FromSlash(runDirName), short)
	if os.MkdirAll(dir, 0o755) != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, "gate.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	// One write, so that two sessions never interleave a line.
	_, _ = f.Write(append(line, '\n'))
	_ = f.Close()
}

// allow writes the Claude Code decision that lets the tool call run without
// asking: a headless session cannot be asked.
func allow(cmd *cobra.Command, reason string) error {
	return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName":            "PreToolUse",
		"permissionDecision":       "allow",
		"permissionDecisionReason": reason,
	}})
}
