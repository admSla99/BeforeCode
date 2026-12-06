---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T14:30:50Z
agent: claude-code
task: T-5
done: true
---

checkTurn and the check offer of bfc done (run: auto)

## Changed
cmd/bfc/checkturn.go: checkTools (gh pr view, git fetch/diff/log/show/cat-file, bfc prime/pull/bootstrap/check/push, Read, Grep, Glob; no edits), checkPrompt, newCheckTurn (new session, default permission mode, log .git/beforecode/check/<plan ULID>-<ULID>.log), run. cmd/bfc/done.go: offerChecks asks per pull request that needs a check, runs it, then the rule runs again; confirm reads byte-wise (readLine) so several questions share stdin. place.terminal lets tests answer on a "terminal". Commit 1f317b4.

## Acceptance criteria
AC-10 (CLI part), AC-14: TestACheckTurnOnlyReadsAndRecords. AC-11: TestDoneOffersTheMissingCheckOnATerminal, TestDoneStartsNoCheckWithoutAYes (no, --yes, manual).

## Tests
targeted go test ./cmd/bfc ok; golangci-lint 0 issues.

## Left
none

## Questions
none
