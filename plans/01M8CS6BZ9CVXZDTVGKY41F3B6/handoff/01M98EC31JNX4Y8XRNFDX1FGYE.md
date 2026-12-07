---
author:
  name: sla2mlv
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T14:26:23Z
agent: claude-code
task: T-1
done: true
---

bfc start refuses uncommitted changes inside an agent before it switches the branch

## Changed
- internal/store/worktree.go: Store.HasUncommittedChanges (git status --porcelain --untracked-files=normal; ignored files excluded).
- cmd/bfc/current.go: runStart calls refuseUncommitted when insideAgent is set and the plan's branch is not the current branch, after the fetch and planBranch, before any switch. The error names the plan and says to commit or stash the changes, or ask the person. The Long help of bfc start mentions it.
- Commit 030cac9.

## Acceptance criteria
- AC-7: covered by TestStartInsideAnAgentRefusesUncommittedChanges (modified, staged, untracked; branch and status unchanged, no branch created) and TestStartInsideAnAgentSwitchesWithOnlyIgnoredFiles (cmd/bfc/current_test.go); store side by TestHasUncommittedChangesSeesStagedModifiedAndUntrackedFilesButNotIgnoredOnes (internal/store/tree_test.go, also with status.showUntrackedFiles=no).
- AC-8: covered by TestStartInsideAnAgentOnThePlansBranchSucceedsWithChanges, plus the existing TestStartCarriesUncommittedChanges and TestStartShowsGitsRefusalAndChangesNothing for a person.

## Tests
go build ./..., CGO_ENABLED=0 go build ./..., go test ./... (970 passed, 14 packages), golangci-lint run (no issues).

## Left
none. Note for T-2: the cmd/bfc fixture newLocalRepo leaves .beforecode/ untracked, so tests that need a clean tree inside an agent commit it first (git add --all).

## Questions
none
