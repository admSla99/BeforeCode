package shellgate

import (
	"strings"
	"testing"
)

// Plan bfc-1716 AC-3: what would leave the worktree of a question.
func TestShips(t *testing.T) {
	t.Parallel()
	reads := []string{"show", "crew report"}
	for _, command := range []string{
		"git commit -m x", "git -C . commit -m x", "git add -A && git commit -qm x", "bash -c 'git commit -m x'", "rtk git commit -m x", "GIT_DIR=x git commit",
		"git push", "git push origin HEAD:refs/heads/x", "rtk proxy git push", "git commit-tree HEAD^{tree}",
		"git branch copy", "git branch -D copy", "git checkout -b copy", "git checkout main", "git checkout -b copy --", "git checkout -bcopy -- x", "git checkout -B copy main -- x", "git checkout --orphan copy --", "git checkout --orphan=copy -- x", "git checkout main --", "git switch -c copy", "git switch main", "git tag v1", "git stash", "git rebase main",
		"git update-ref refs/heads/copy HEAD", "git worktree add ../x", "git remote add x y", "git config user.name x", "git fetch origin main:copy", "git pull origin main:copy",
		"gh pr create", "gh pr merge 3", "gh issue comment 3 -b x", "gh api -X POST /x", "gh workflow run x", "rtk gh pr create",
		"npm publish", "npm --prefix desktop publish", "pnpm -r publish", "cargo publish", "docker push x", "twine upload dist/x",
		"bfc new x", "bfc edit bfc-1 --stdin", "bfc comment bfc-1 -m x", "bfc comment -m -h", "bfc ask bfc-1 -m x", "bfc claim bfc-1", "bfc push", "bfc sync", "bfc crew", "bfc crew steer x", "bfc crew spawn --goal x",
		"rtk bfc new x", "bfc evidence run -- git commit -m x",
	} {
		if d := Ships(Parse(command), reads); d == nil || d.Rule != RuleNothingShips || d.Reason == "" {
			t.Errorf("%q: %+v, want it refused", command, d)
		}
	}
	for _, command := range []string{
		"git status", "git add -A", "git diff main", "git log --oneline -5", "git branch -a", "git tag", "git tag --list 'v*'", "git stash list", "git remote -v", "git worktree list",
		"git config --get user.name", "git config user.name", "git config -l", "git checkout --detach origin/main", "git checkout HEAD~1 -- go.mod", "git checkout -- go.mod", "git switch --detach v1", "git merge origin/x", "git reset --hard HEAD~1", "git bisect start",
		"git fetch origin", "git fetch origin pull/3/head", "git fetch https://example.com/x.git main",
		"gh pr view 3", "gh run view 5 --log-failed", "gh pr checks", "npm test", "npm run publish-docs", "go test ./...", "docker build .", "grep -r push .", "echo git push",
		"bfc", "bfc --help", "bfc new --help", "bfc show bfc-1 --json", "bfc crew report answer --sure high -m 'git push'", "rtk bfc show bfc-1",
	} {
		if d := Ships(Parse(command), reads); d != nil {
			t.Errorf("%q is refused: %s", command, d.Reason)
		}
	}
	if d := Ships(Parse("bfc new x"), reads); !strings.Contains(d.Reason, "show, crew report") {
		t.Errorf("the refusal does not name what runs: %s", d.Reason)
	}
}
