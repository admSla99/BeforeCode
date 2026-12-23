package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/shellgate"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is the shell gate of the sessions that bfc starts (ADR 0042):
// bfc hook shell, the PreToolUse hook on Bash. It refuses the fixed denials
// and the commands of a short table that gate.allow does not permit; every
// other command runs. Outside a session that bfc started, which bfc marks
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
	if mark == firstmateMark {
		if refusal := firstmateRefusal(shellgate.Parse(command)); refusal != "" {
			return deny(cmd, refusal)
		}
		return nil
	}
	g := &shellGate{cmd: cmd, mark: mark, command: command, cwd: in.Cwd}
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

func (g *shellGate) judge() verdict {
	ctx := g.cmd.Context()
	wd, err := workDir(g.cmd)
	if err != nil {
		return verdict{false, "error", err.Error()}
	}
	if g.cwd == "" {
		g.cwd = wd
	}
	s, err := openStoreAt(g.cmd, g.cwd)
	if err != nil {
		return verdict{false, "error", "cannot read the repository of " + g.cwd + ": " + err.Error()}
	}
	g.root = s.Root()
	if g.common, err = s.CommonDir(ctx); err != nil {
		return verdict{false, "error", "cannot find the git directory: " + err.Error()}
	}
	line := shellgate.Parse(g.command)

	// Step 1: fixed denials.
	if d, err := g.fixed(line); err != nil {
		return verdict{false, "error", err.Error()}
	} else if d != nil {
		return verdict{false, "fixed", d.Rule + ": " + d.Reason}
	}

	// Step 2: the table. The config is read only for a command that is in it.
	refusal := shellgate.Refused(line, g.permitted())
	if refusal == nil {
		return verdict{true, "allow", "no rule refuses it"}
	}
	cfg, err := g.config()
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
	if line.MentionsPush() {
		def, _, err := g.defaultBranch()
		if err != nil {
			return nil, err
		}
		facts.Default = def
		facts.Current, _ = g.git("symbolic-ref", "--short", "-q", "HEAD")
	}
	if d := shellgate.Fixed(line, facts); d != nil {
		return d, nil
	}
	root := realPath(g.root)
	commands := line.Commands()
	for i, words := range commands {
		for j, w := range words {
			if j == 0 && opensComment(w, commands[i:]) {
				continue
			}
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

// opensComment reports whether w, the first word of the first of the
// commands, is the /* or /** of a comment in the text of a heredoc: a later
// word closes it with */. As the argument of a command, as in rm -rf /*, it
// is a pattern of the shell for all of the root.
func opensComment(w string, commands [][]string) bool {
	if !strings.HasPrefix(w, "/*") || strings.Trim(w[1:], "*") != "" {
		return false
	}
	for i, words := range commands {
		if i == 0 {
			words = words[1:]
		}
		if slices.ContainsFunc(words, func(later string) bool { return strings.HasSuffix(later, "*/") }) {
			return true
		}
	}
	return false
}

// ignorablePaths are the names of the devices a command may always use.
var ignorablePaths = []string{"/dev/null", "/dev/stdin", "/dev/stdout", "/dev/stderr", "/dev/tty", "NUL"}

// systemDirs are the directories at the root of a system that always name a
// path: of Linux, of macOS and of the shell of Git for Windows, which has an
// /etc and a /tmp that Go does not see on the disk.
var systemDirs = []string{
	"bin", "boot", "dev", "etc", "home", "lib", "lib64", "media", "mnt", "opt", "private", "proc", "root", "run", "sbin", "srv", "sys", "tmp", "usr", "var",
	"Applications", "Library", "System", "Users", "Volumes",
	"cmd", "cygdrive", "mingw32", "mingw64", "clang64", "clangarm64", "ucrt64",
}

// winDrive matches a path with a Windows drive, msysDrive the form /c/dir of
// it that the shell of Git for Windows uses. networkPath matches a path on a
// server or a device, as //server/share and //?/C:/dir, and homePath one in a
// home directory, ~ or ~name. expansion matches a variable or a command that
// the shell puts the value of in its place.
var (
	winDrive    = regexp.MustCompile(`^[A-Za-z]:[\\/]`)
	msysDrive   = regexp.MustCompile(`^/([A-Za-z])(/|$)`)
	networkPath = regexp.MustCompile(`^//([.?]|[A-Za-z0-9][A-Za-z0-9$._-]*)/[^/ ]`)
	homePath    = regexp.MustCompile(`^~([A-Za-z_][A-Za-z0-9._-]*)?(/|$)`)
	expansion   = regexp.MustCompile("[$][A-Za-z0-9_{(@*]|`")
)

// outsideRoot reports whether the word names a path that, links followed,
// is outside root, and where it leads. A word is a path when it has a drive
// or a .. segment, is ~ or ~name or in one of them, or starts with / or \ and
// leads somewhere; so is the value of a --flag=value. Every other word is
// text or a path inside. A relative path is relative to cwd.
func outsideRoot(root, cwd, word string) (string, bool) {
	for _, c := range []string{word, afterEquals(word)} {
		if c == "" || strings.Contains(c, "://") || slices.Contains(ignorablePaths, c) {
			continue
		}
		slash := strings.ReplaceAll(c, `\`, "/")
		dotdot := slices.Contains(strings.Split(slash, "/"), "..")
		var abs string
		switch {
		case homePath.MatchString(slash):
			return c, true // the home directory is never the worktree
		case winDrive.MatchString(c):
			abs = c
		case strings.HasPrefix(slash, "/"):
			if !dotdot && !leadsSomewhere(c, slash) {
				continue
			}
			switch {
			case runtime.GOOS != "windows", filepath.VolumeName(c) != "" && strings.EqualFold(filepath.VolumeName(c), filepath.VolumeName(root)):
				abs = c
			case c[0] == '/' && msysDrive.MatchString(slash):
				abs = filepath.FromSlash(strings.ToUpper(slash[1:2]) + ":" + slash[2:])
			default:
				return c, true // rooted, but not at the drive or the share of root
			}
		case dotdot:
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

// leadsSomewhere reports whether the word c, with its backslashes turned in
// slash, can be a path from the root of a machine: / alone, also as /. or as
// the /: of a mount, or one whose first part names a known system directory, a
// drive or a server on Windows, or on another system what exists there. The
// first part may be a pattern of the shell for such a name, or hold a variable
// or a command, which may be empty: rm -rf "/$DIR". //, /api and /func main/
// are text.
func leadsSomewhere(c, slash string) bool {
	if slash == "/" {
		return true
	}
	first, _, _ := strings.Cut(strings.TrimLeft(slash, "/"), "/")
	if first == "" {
		return false
	}
	if first == "." || first == ":" {
		return c[0] == '/' // \. is a pattern
	}
	name, _, _ := strings.Cut(first, ":")                // as in -v /etc:/mnt
	if slices.Contains(systemDirs, name) || c == "/$" || // the lexer cuts /$(ls) at the (
		!strings.Contains(c, `\`) && (expansion.MatchString(first) || matchesRoot(first)) {
		return true
	}
	if runtime.GOOS != "windows" {
		_, err := os.Lstat("/" + name)
		return name != "" && err == nil
	}
	if networkPath.MatchString(slash) {
		return true
	}
	return c[0] == '/' && driveExists(name) // \d and \b are patterns, not drives
}

// driveExists reports whether name is the letter of a drive of this system.
func driveExists(name string) bool {
	if runtime.GOOS != "windows" || len(name) != 1 {
		return false
	}
	_, err := os.Stat(name + `:\`)
	return err == nil
}

// matchesRoot reports whether first, the first part of a rooted word, is a
// pattern of the shell (*, ?, [a-z] or {a,b}) for a name in the root.
func matchesRoot(first string) bool {
	if !strings.ContainsAny(first, "*?[{") {
		return false
	}
	names := systemDirs
	if entries, err := os.ReadDir("/"); err == nil && runtime.GOOS != "windows" {
		names = slices.Clone(names)
		for _, e := range entries {
			names = append(names, e.Name())
		}
	}
	for _, alt := range strings.FieldsFunc(first, func(r rune) bool { return strings.ContainsRune("{},", r) }) {
		pattern := strings.ReplaceAll(alt, "[!", "[^")
		if ok, _ := path.Match(pattern, ".."); ok && alt[0] == '.' {
			return true // /.* is also /.., the root itself
		}
		if driveExists(alt) || slices.ContainsFunc(names, func(name string) bool { ok, _ := path.Match(pattern, name); return ok }) {
			return true
		}
	}
	return false
}

// afterEquals is the value of a --flag=value word, "" for any other word.
func afterEquals(w string) string {
	if !strings.HasPrefix(w, "-") {
		return ""
	}
	_, v, _ := strings.Cut(w, "=")
	return v
}

// git runs git in the session's directory and returns its output.
func (g *shellGate) git(args ...string) (string, error) {
	c := exec.CommandContext(g.cmd.Context(), "git", args...)
	c.Dir = g.cwd
	c.Env = append(os.Environ(), extraEnv(g.cmd)...)
	var stderr bytes.Buffer
	c.Stderr = &stderr
	out, err := c.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

// defaultBranch returns the name of the default branch and the ref of its
// committed copy: the remote's branch where this clone has one, else the
// local branch.
func (g *shellGate) defaultBranch() (name, ref string, err error) {
	remotes, _ := g.git("remote")
	for _, r := range strings.Fields(remotes) {
		if head, err := g.git("symbolic-ref", "-q", "refs/remotes/"+r+"/HEAD"); err == nil {
			if b, ok := strings.CutPrefix(head, "refs/remotes/"+r+"/"); ok {
				return b, "refs/remotes/" + r + "/" + b, nil
			}
		}
	}
	for _, b := range []string{"main", "master"} {
		for _, r := range strings.Fields(remotes) {
			if _, err := g.git("rev-parse", "--verify", "-q", "refs/remotes/"+r+"/"+b); err == nil {
				return b, "refs/remotes/" + r + "/" + b, nil
			}
		}
		if _, err := g.git("rev-parse", "--verify", "-q", "refs/heads/"+b); err == nil {
			return b, "refs/heads/" + b, nil
		}
	}
	return "main", "", nil
}

// config reads gate.allow from the default
// branch's committed copy of the config, never from the worktree, which the
// session can change (ADR 0042). A repository whose default branch has no
// config gets the defaults.
func (g *shellGate) config() (config.Config, error) {
	_, ref, err := g.defaultBranch()
	if err != nil || ref == "" {
		return config.Config{}, err
	}
	data, err := g.git("show", ref+":"+config.Path)
	if err != nil {
		return config.Config{}, nil
	}
	cfg, err := config.Parse([]byte(data))
	if err != nil {
		return config.Config{}, fmt.Errorf("the default branch's %v", err)
	}
	return cfg, nil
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
