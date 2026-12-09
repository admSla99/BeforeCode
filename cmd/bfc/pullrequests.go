package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// bfc reads a plan's pull requests through the GitHub CLI, started like git
// as a subprocess, and never writes to GitHub (ADR 0023). These are the
// only gh commands bfc runs: gh auth status, gh pr list and gh pr view. It
// also reads them to show merged pull requests (plan bfc-1qqj).

// ghEnv names the gh binary bfc runs instead of the gh on PATH. Tests set it
// to a fake, so that no test goes to the network or changes PATH.
const ghEnv = "BFC_GH"

// ghListLimit bounds each gh pr list.
const ghListLimit = "100"

// ghFields are the fields bfc reads of a pull request.
const ghFields = "number,state,headRefName,headRefOid,body"

// gh runs the GitHub CLI in a repository.
type gh struct {
	path string
	dir  string
	env  []string
}

// errGhMissing is the error when gh cannot be found.
var errGhMissing = errors.New("gh, the GitHub CLI, is not installed: bfc reads the plan's pull requests with it (https://cli.github.com)")

// findGh finds the gh binary name for the repository of s.
func findGh(name string, s *store.Store) (gh, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return gh{}, errGhMissing
	}
	return gh{path: path, dir: s.Root(), env: s.Environ()}, nil
}

// run runs gh with args and returns its standard output.
func (g gh) run(ctx context.Context, args ...string) ([]byte, error) {
	c := exec.CommandContext(ctx, g.path, args...)
	c.Dir, c.Env = g.dir, g.env
	var stdout, stderr bytes.Buffer
	c.Stdout, c.Stderr = &stdout, &stderr
	if err := c.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("gh %s: %s", strings.Join(args[:min(2, len(args))], " "), firstLine(msg))
	}
	return stdout.Bytes(), nil
}

// loggedIn says whether gh is logged in to GitHub.
func (g gh) loggedIn(ctx context.Context) error {
	if _, err := g.run(ctx, "auth", "status"); err != nil {
		return errors.New("gh is not logged in to GitHub: run gh auth login")
	}
	return nil
}

// ghPullRequest is a pull request as gh pr list prints it.
type ghPullRequest struct {
	Number      int    `json:"number"`
	State       string `json:"state"`
	HeadRefName string `json:"headRefName"`
	HeadRefOid  string `json:"headRefOid"`
	Body        string `json:"body"`
}

// list runs gh pr list over every state with the extra arguments.
func (g gh) list(ctx context.Context, args ...string) ([]ghPullRequest, error) {
	out, err := g.run(ctx, append([]string{"pr", "list", "--state", "all", "--limit", ghListLimit, "--json", ghFields}, args...)...)
	if err != nil {
		return nil, err
	}
	var prs []ghPullRequest
	if err := json.Unmarshal(out, &prs); err != nil {
		return nil, fmt.Errorf("gh pr list printed no list of pull requests: %w", err)
	}
	return prs, nil
}

// planPullRequests returns the pull requests of plan v, by number: those
// that gh finds by the plan's Short ID, and those of each local or remote
// branch whose name holds it, kept only when they belong to v by the rule
// of bfc check find (the Short ID in the branch name, else a Plan: line in
// the description). plans are all plans, to resolve Short IDs.
func planPullRequests(ctx context.Context, g gh, s *store.Store, v index.Plan, plans []core.PlanHandle) ([]core.PullRequest, error) {
	if err := g.loggedIn(ctx); err != nil {
		return nil, err
	}
	found, err := g.list(ctx, "--search", v.ShortID)
	if err != nil {
		return nil, err
	}
	branches, err := planBranches(ctx, s, v.ShortID)
	if err != nil {
		return nil, err
	}
	for _, b := range branches {
		prs, err := g.list(ctx, "--head", b)
		if err != nil {
			return nil, err
		}
		found = append(found, prs...)
	}
	seen := map[int]bool{}
	var out []core.PullRequest
	for _, pr := range found {
		if seen[pr.Number] {
			continue
		}
		seen[pr.Number] = true
		id, ok, err := core.PullRequestPlan(pr.HeadRefName, pr.Body, plans)
		if err != nil || !ok || id != v.ID {
			continue
		}
		out = append(out, core.PullRequest{Number: pr.Number, Head: pr.HeadRefOid, State: pullRequestState(pr.State)})
	}
	slices.SortFunc(out, func(a, b core.PullRequest) int { return a.Number - b.Number })
	return out, nil
}

// repoPullRequests returns the pull requests of every plan, by plan ULID,
// from one gh pr list of the repository's newest pull requests (plan
// bfc-1qqj), matched to plans by the rule of bfc check find. Older pull
// requests are missing; planPullRequests finds those of one plan.
func repoPullRequests(ctx context.Context, g gh, plans []core.PlanHandle) (map[ulid.ULID][]core.PullRequest, error) {
	if err := g.loggedIn(ctx); err != nil {
		return nil, err
	}
	found, err := g.list(ctx)
	if err != nil {
		return nil, err
	}
	out := map[ulid.ULID][]core.PullRequest{}
	for _, pr := range found {
		id, ok, err := core.PullRequestPlan(pr.HeadRefName, pr.Body, plans)
		if err != nil || !ok {
			continue
		}
		out[id] = append(out[id], core.PullRequest{Number: pr.Number, Head: pr.HeadRefOid, State: pullRequestState(pr.State)})
	}
	return out, nil
}

// planBranches are the names of the local branches and of the branches of
// the sync remote that hold the Short ID, without the remote's name.
func planBranches(ctx context.Context, s *store.Store, shortID string) ([]string, error) {
	names, err := s.LocalBranches(ctx)
	if err != nil {
		return nil, err
	}
	if remote, err := syncRemote(s, "", false); err == nil && remote != "" {
		theirs, err := s.RemoteBranches(ctx, remote)
		if err != nil {
			return nil, err
		}
		names = append(names, theirs...)
	}
	var out []string
	for _, n := range names {
		if short, ok := core.ShortIDInBranch(n); ok && strings.EqualFold(short, shortID) && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out, nil
}

// pullRequestState maps the state gh prints.
func pullRequestState(s string) core.PullRequestState {
	switch strings.ToUpper(s) {
	case "MERGED":
		return core.PullRequestMerged
	case "CLOSED":
		return core.PullRequestClosed
	}
	return core.PullRequestOpen
}

// ghFromEnv finds gh for the repository of s: BFC_GH from env (the
// variables of a command's place, the last one wins) or from the process,
// else gh on PATH.
func ghFromEnv(env []string, s *store.Store) (gh, error) {
	name := "gh"
	for i := len(env) - 1; i >= 0; i-- {
		if v, ok := strings.CutPrefix(env[i], ghEnv+"="); ok {
			name = v
			break
		}
	}
	if name == "gh" {
		if v := os.Getenv(ghEnv); v != "" {
			name = v
		}
	}
	return findGh(name, s)
}
