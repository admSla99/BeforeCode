---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T10:52:49Z
agent: claude-code
task: T-1
done: true
---

Every go test in CI and release runs with -count=1, every one in ci.yml with -timeout 30m; docs show -count=1

## Changed
- .github/workflows/ci.yml: test job `go test -race -count=1 -timeout 30m ./...`, test-windows `go test -count=1 -timeout 30m ./...`, desktop `go test -count=1 -timeout 30m ./...`, with a comment on why.
- .github/workflows/release.yml: both `go test ./...` get `-count=1`.
- CLAUDE.md: `-count=1` in Workflow step 4, Commands and the Desktop commands, one sentence on why, and the CI paragraph names `-count=1` and `-timeout 30m`.
- CONTRIBUTING.md: `-count=1` in the checks, why, and the CI sentence.
- Commit 9465f1d.

## Acceptance criteria
- AC-1: covered (grep: every `go test` in ci.yml and release.yml has -count=1; every one in ci.yml has -timeout 30m).
- AC-7: partly: the commands show -count=1; the new CI layout (Windows shards, tested-tree skip) and ADR 0030 come with T-2 and T-3.

## Tests
- Read the workflow diff; no actionlint or YAML parser installed locally. The pull request's CI run checks the workflows.

## Left
- none for T-1. Note: 9465f1d was also pushed by mistake to origin/bfc-d9kh-steadier-and-faster-tests-fix-the-timing-flakes (both sessions shared one worktree); that branch's owner removes it.

## Questions
none
