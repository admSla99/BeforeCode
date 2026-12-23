package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/admSla99/BeforeCode/internal/config"
)

// repoGit reads a repository with git from the directory dir, with env added
// to the environment.
type repoGit struct {
	ctx context.Context
	dir string
	env []string
}

// git runs git and returns its output.
func (g repoGit) git(args ...string) (string, error) {
	c := exec.CommandContext(g.ctx, "git", args...)
	c.Dir = g.dir
	c.Env = append(os.Environ(), g.env...)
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
// local branch. The ref is "" when there is neither.
func (g repoGit) defaultBranch() (name, ref string) {
	remotes, _ := g.git("remote")
	for _, r := range strings.Fields(remotes) {
		if head, err := g.git("symbolic-ref", "-q", "refs/remotes/"+r+"/HEAD"); err == nil {
			if b, ok := strings.CutPrefix(head, "refs/remotes/"+r+"/"); ok {
				return b, "refs/remotes/" + r + "/" + b
			}
		}
	}
	for _, b := range []string{"main", "master"} {
		for _, r := range strings.Fields(remotes) {
			if _, err := g.git("rev-parse", "--verify", "-q", "refs/remotes/"+r+"/"+b); err == nil {
				return b, "refs/remotes/" + r + "/" + b
			}
		}
		if _, err := g.git("rev-parse", "--verify", "-q", "refs/heads/"+b); err == nil {
			return b, "refs/heads/" + b
		}
	}
	return "main", ""
}

// onDefaultBranch returns the default branch's committed copy of the file at
// path, "" when it has none.
func (g repoGit) onDefaultBranch(path string) string {
	_, ref := g.defaultBranch()
	if ref == "" {
		return ""
	}
	data, err := g.git("show", ref+":"+path)
	if err != nil {
		return ""
	}
	return data
}

// config reads the default branch's committed copy of the config, never the
// one of the worktree, which a session or a branch can change (ADR 0042, ADR
// 0051). A repository whose default branch has no config gets the defaults.
func (g repoGit) config() (config.Config, error) {
	data := g.onDefaultBranch(config.Path)
	if data == "" {
		return config.Config{}, nil
	}
	cfg, err := config.Parse([]byte(data))
	if err != nil {
		return config.Config{}, fmt.Errorf("the default branch's %v", err)
	}
	return cfg, nil
}
