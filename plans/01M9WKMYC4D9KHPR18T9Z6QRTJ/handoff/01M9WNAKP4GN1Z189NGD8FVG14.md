---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T10:52:43Z
agent: claude-code
task: T-1
done: false
---

Not started: this worktree is in use by the bfc-0wnw session, so T-1 needs its own worktree

## Changed
none. The branch bfc-d9kh-steadier-and-faster-tests-fix-the-timing-flakes exists and is pushed. By mistake origin also holds commit 9465f1d of plan bfc-0wnw (another session committed it while the shared worktree was on this branch); reset the branch to c0b9597 before working on it.

## Acceptance criteria
AC-1, AC-2: not started.

## Tests
none

## Left
All of T-1: waitSync helper in internal/tui, its use at app_test.go:350, at discussion_write_test.go:273 and in the hand-written sync loops; every fixed 3 or 5 s deadline becomes waitLimit. Work in a worktree of its own, not faster-ci.

## Questions
none
