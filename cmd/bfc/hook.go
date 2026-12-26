package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

func newHookCmd() *cobra.Command {
	hook := &cobra.Command{
		Use:   "hook",
		Short: "Hooks that a harness runs (bfc setup claude installs them)",
		Args:  cobra.NoArgs,
	}
	hook.AddCommand(&cobra.Command{
		Use:   "pre-tool-use",
		Short: "Claude Code PreToolUse hook: no edits unless the Current plan is approved or in-progress",
		Long: `Claude Code PreToolUse hook: blocks Edit, Write, MultiEdit and NotebookEdit
of a file in the repository unless the Current plan is approved or
in-progress. Files under .beforecode/ and .claude/, files outside the
repository, and files that match claude.exempt in .beforecode/config.yaml
(globs from the repository root such as docs/ or **/*.md) are allowed in
every plan state. claude.enforce: false turns the hook off.

In a worktree that bfc made for a Task or a review (ADR 0036), the hook also
blocks an edit whose path, links followed, leads outside the worktree or into
its .git, whatever the plan state and claude.exempt say. In one that it made
for a question (ADR 0060) every other edit is allowed without a plan, because
nothing leaves it.`,
		Args: cobra.NoArgs,
		RunE: runPreToolUse,
	})
	hook.AddCommand(newHookShellCmd(), newHookPromptCmd())
	return hook
}

// editTools are the Claude Code tools that change files, each with the
// field of its input that names the file. Every other tool, Bash included,
// is allowed (ADR 0011).
var editTools = map[string]string{
	"Edit":         "file_path",
	"Write":        "file_path",
	"MultiEdit":    "file_path",
	"NotebookEdit": "notebook_path",
}

// preToolUse is the part of the Claude Code PreToolUse input the hook reads.
type preToolUse struct {
	Cwd       string         `json:"cwd"`
	ToolName  string         `json:"tool_name"`
	ToolInput map[string]any `json:"tool_input"`
}

// exemptDirs are the directories of the repository root whose files are
// edited without an approved plan: bfc's and the harness's own setup.
var exemptDirs = []string{".beforecode", ".claude"}

func runPreToolUse(cmd *cobra.Command, _ []string) error {
	var in preToolUse
	if err := json.NewDecoder(cmd.InOrStdin()).Decode(&in); err != nil {
		return deny(cmd, fmt.Sprintf("bfc hook pre-tool-use cannot read the PreToolUse input: %v", err))
	}
	field, ok := editTools[in.ToolName]
	if !ok {
		return nil
	}
	wd, err := workDir(cmd)
	if err != nil {
		return denyBroken(cmd, err)
	}
	cwd := in.Cwd
	if cwd == "" {
		cwd = wd
	}
	path, _ := in.ToolInput[field].(string)

	// The fast path: one git start (two on a branch without commits) tells
	// whether the hook already found the Current plan approved with this
	// plans ref, branch and bfc use. Any failure leaves the decision to the
	// full check. The key is read before the full check, so that a change
	// during it makes the next edit check again.
	loc, err := store.Locate(cmd.Context(), wd, extraEnv(cmd)...)
	key := ""
	if err == nil {
		// Before claude.enforce and claude.exempt: the blast radius of a
		// session in a worktree of bfc holds whatever the plan state is.
		if reason := leavesWorktree(loc, extraEnv(cmd), cwd, path); reason != "" {
			return deny(cmd, reason)
		}
		if path != "" && isCrewWorktree(realPath(loc.Root), loc.GitDir, extraEnv(cmd)) {
			return nil // a laboratory: nothing leaves it (ADR 0060)
		}
		// The config is a file read, no git start, so an exempt path
		// (claude.exempt, plan bfc-94vc) is allowed here too. A config that
		// cannot be read exempts only .beforecode/ and .claude/.
		cfg, _, err := readConfigIn(loc.Root)
		if !needsPlan(loc.Root, worktreesOf(loc.GitDir, extraEnv(cmd)), cwd, path, cfg) || err == nil && !cfg.Enforce() {
			return nil
		}
		if key = approvedKey(loc); err == nil && key != "" && remembered(loc, key) {
			return nil
		}
	}
	approved, err := checkEdit(cmd, cwd, path)
	if approved && key != "" {
		// A failure only costs the next edit the full check.
		if os.MkdirAll(filepath.Dir(approvedFile(loc)), 0o755) == nil {
			_ = os.WriteFile(approvedFile(loc), []byte(key), 0o644)
		}
	}
	return err
}

// bfcWorktree matches the end of the root of a worktree that bfc made: a
// Task's or the review's of a plan (ADR 0036, ADR 0040), or that of a question
// (ADR 0060).
var bfcWorktree = regexp.MustCompile(`(?i)/(bfc-[0-9a-z]+/(T-[0-9]+|review)|` + store.CrewWorktreesDir + `/crew-[0-9a-z]{4})$`)

// isCrewWorktree reports whether root, a worktree with the git directory
// gitDir, is one that bfc made for a question.
func isCrewWorktree(root, gitDir string, env []string) bool {
	return store.IsCrewID(strings.ToLower(filepath.Base(root))) && isBfcWorktree(root, gitDir, env)
}

// commonOf returns the git common directory of a working tree whose git
// directory is gitDir, without starting git: a linked worktree's names it in
// its commondir file. linked is false for the main working tree.
func commonOf(gitDir string) (common string, linked bool) {
	data, err := os.ReadFile(filepath.Join(gitDir, "commondir"))
	if err != nil {
		return gitDir, false
	}
	common = strings.TrimSpace(string(data))
	if !filepath.IsAbs(common) {
		common = filepath.Join(gitDir, common)
	}
	return filepath.Clean(common), true
}

// worktreesOf is the worktrees root of the clone of the working tree whose
// git directory is gitDir, "" when it cannot be known.
func worktreesOf(gitDir string, env []string) string {
	common, _ := commonOf(gitDir)
	root, err := store.WorktreesRoot(common, env)
	if err != nil {
		return ""
	}
	return root
}

// isBfcWorktree reports whether root, a worktree with the git directory
// gitDir, is one bfc made: beneath the worktrees root of its clone (ADR
// 0048), or beneath its git common directory, where an older bfc made them.
// It starts no git.
func isBfcWorktree(root, gitDir string, env []string) bool {
	slash := filepath.ToSlash(root)
	if !bfcWorktree.MatchString(slash) {
		return false
	}
	common, linked := commonOf(gitDir)
	if !linked {
		return false
	}
	parent := path.Dir(path.Dir(slash))
	same := func(dir string) bool {
		dir = filepath.ToSlash(realPath(dir))
		return parent == dir || caseInsensitiveFS && strings.EqualFold(parent, dir)
	}
	if same(filepath.Join(common, filepath.FromSlash(store.LegacyTaskWorktreesDir))) {
		return true
	}
	want, err := store.WorktreesRoot(common, env)
	return err == nil && same(filepath.FromSlash(want))
}

// leavesWorktree returns the reason to refuse an edit of path when loc is a
// worktree of bfc and the path, links followed, is outside it or inside its
// .git. It returns "" for any other repository and for an edit that stays
// inside. A relative path is relative to cwd.
func leavesWorktree(loc store.Location, env []string, cwd, path string) string {
	wt := realPath(loc.Root)
	if path == "" || !isBfcWorktree(wt, loc.GitDir, env) {
		return ""
	}
	abs := path
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(cwd, abs)
	}
	real := followLinks(abs)
	rel, err := filepath.Rel(wt, real)
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		first, _, _ := strings.Cut(rel, string(filepath.Separator))
		if first != ".git" && (!caseInsensitiveFS || !strings.EqualFold(first, ".git")) {
			return ""
		}
		return fmt.Sprintf("bfc hook pre-tool-use blocks the edit of %s: it resolves to %s, inside the .git of the worktree %s that bfc made for this session; edit files of the worktree outside .git", path, filepath.ToSlash(real), filepath.ToSlash(wt))
	}
	return fmt.Sprintf("bfc hook pre-tool-use blocks the edit of %s: it resolves to %s, outside the worktree %s that bfc made for this session; only files inside the worktree (not its .git) can be edited", path, filepath.ToSlash(real), filepath.ToSlash(wt))
}

// checkEdit is the full check of an edit of path. It writes the decision
// that blocks the edit, if any, and reports whether it allowed it because
// the Current plan is approved or in-progress (ADR 0011, ADR 0013).
func checkEdit(cmd *cobra.Command, cwd, path string) (approved bool, err error) {
	s, err := openStore(cmd)
	if err != nil {
		return false, denyBroken(cmd, err)
	}
	worktrees, _ := s.TaskWorktreesRoot(cmd.Context())
	if !needsPlan(s.Root(), worktrees, cwd, path, config.Config{}) {
		return false, nil
	}
	switch cfg, _, err := readConfig(s); {
	case err != nil:
		return false, denyBroken(cmd, fmt.Errorf("%s: %w", config.Path, err))
	case !cfg.Enforce(), !needsPlan(s.Root(), worktrees, cwd, path, cfg):
		return false, nil
	}
	// Not openPlans: it asks the remote about a missing plans ref, and the
	// hook reads only this clone.
	switch err := checkPlansRef(cmd, s, forReading); {
	case errors.Is(err, store.ErrNotInitialised):
		return false, denyBroken(cmd, errNotInitialised)
	case err != nil:
		return false, denyBroken(cmd, err)
	}
	p, err := currentPlan(cmd.Context(), s)
	var planErr currentPlanError
	switch {
	case errors.As(err, &planErr):
		return false, deny(cmd, planErr.Error()+"; bfc prime says more")
	case err != nil:
		return false, denyBroken(cmd, err)
	case !core.EditsAllowed(p.Status.State):
		return false, deny(cmd, fmt.Sprintf("the Current plan %s  %s is %s, and code is edited only for an approved or in-progress plan: get it approved (run bfc pull if it was approved elsewhere), then take a Task with bfc claim, or bfc start <id> to work on another plan; bfc prime says more", p.ShortID, p.Title, p.Status.State))
	}
	return true, nil
}

// The hook remembers that it found the Current plan approved or in-progress in
// .git/beforecode/hook-approved, a disposable cache like the index. The file
// holds what the decision depended on: this bfc, the plans ref tip, the
// branch and the plan set with bfc use. Any change of them makes the hook
// check again (ADR 0011).

// approvedKey is the content of the cache file for loc, or "" when it
// cannot be read.
func approvedKey(loc store.Location) string {
	used, err := os.ReadFile(filepath.Join(loc.GitDir, "beforecode", "current"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return ""
	}
	return fmt.Sprintf("bfc %s\ntip %s\nhead %s\nuse %s\n", version, loc.Tip, loc.Head, strings.TrimSpace(string(used)))
}

func approvedFile(loc store.Location) string {
	return filepath.Join(loc.GitDir, "beforecode", "hook-approved")
}

// remembered reports whether the hook found the Current plan approved or in-progress
// under key.
func remembered(loc store.Location, key string) bool {
	data, err := os.ReadFile(approvedFile(loc))
	return err == nil && string(data) == key
}

// denyBroken blocks the tool call because the hook cannot read the setup.
func denyBroken(cmd *cobra.Command, err error) error {
	reason := err.Error()
	if !strings.Contains(reason, "bfc doctor") {
		reason += "; run bfc doctor"
	}
	return deny(cmd, "bfc hook pre-tool-use cannot tell whether the Current plan is approved or in-progress: "+reason)
}

// deny writes the Claude Code decision that blocks the tool call.
func deny(cmd *cobra.Command, reason string) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetEscapeHTML(false) // keep <id> readable
	return enc.Encode(map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName":            "PreToolUse",
		"permissionDecision":       "deny",
		"permissionDecisionReason": reason,
	}})
}

// needsPlan reports whether editing path needs an approved or in-progress
// plan: it is in the repository at root, or in a worktree bfc made for the
// clone beneath worktrees ("" when unknown), not under one of exemptDirs and
// not matched by claude.exempt of cfg. A relative path is relative to cwd,
// the session's directory.
func needsPlan(root, worktrees, cwd, path string, cfg config.Config) bool {
	if path == "" {
		return true
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}
	rel, err := filepath.Rel(realPath(root), realPath(path))
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		// The worktrees of Tasks lie outside the repository since ADR 0048,
		// but an edit there from another checkout needs a plan as it did
		// when they lay beneath .git.
		return worktrees != "" && within(realPath(filepath.FromSlash(worktrees)), realPath(path))
	}
	if rel == "." {
		return true
	}
	if first, rest, nested := strings.Cut(rel, string(filepath.Separator)); nested && rest != "" {
		for _, d := range exemptDirs {
			if first == d || caseInsensitiveFS && strings.EqualFold(first, d) {
				return false
			}
		}
	}
	return !cfg.Exempted(filepath.ToSlash(rel), caseInsensitiveFS)
}

// within reports whether path lies beneath dir.
func within(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// caseInsensitiveFS is true where file names usually ignore case.
const caseInsensitiveFS = runtime.GOOS == "windows" || runtime.GOOS == "darwin"

// realPath returns the clean path with the symbolic links of its longest
// existing part resolved, so that a file that does not exist yet compares
// like the repository root git reports.
func realPath(path string) string {
	path = filepath.Clean(path)
	var rest []string
	for p := path; ; {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			return filepath.Join(append([]string{real}, rest...)...)
		}
		parent := filepath.Dir(p)
		if parent == p {
			return path
		}
		rest = append([]string{filepath.Base(p)}, rest...)
		p = parent
	}
}

// followLinks is realPath that also follows what filepath.EvalSymlinks leaves
// alone: a junction on Windows, which still leads out of a worktree. It
// follows at most 40 links, like the kernel, and then returns the path as it
// stands.
func followLinks(path string) string {
	path = realPath(path)
	for range 40 {
		moved := false
		for i := 0; i < len(path) && !moved; i++ {
			if !os.IsPathSeparator(path[i]) && i != len(path)-1 {
				continue
			}
			prefix := path[:i+1]
			if i != len(path)-1 {
				prefix = path[:i]
			}
			target, err := os.Readlink(prefix)
			if err != nil || prefix == "" {
				continue
			}
			if !filepath.IsAbs(target) {
				target = filepath.Join(filepath.Dir(prefix), target)
			}
			path = realPath(filepath.Join(target, path[len(prefix):]))
			moved = true
		}
		if !moved {
			return path
		}
	}
	return path
}
