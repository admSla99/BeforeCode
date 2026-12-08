---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:38:36Z
agent: claude-code
task: T-5
done: true
---

Automatic done after a successful sync in bfc sync and the TUI under done.on_merge: auto, keeping check.required, never for an agent, silent without gh.

## Changed
- cmd/bfc/autodone.go: autoDone(ctx, cmd, s, cache): config AutoDone and checkPerson, in-progress candidates from the repo-wide gh pr list (mergeCache), each confirmed with planGhState; under check.required with problems a line "<id>: pull requests merged, not done: <problems>", else writeDone with merged_prs and "<id> done: pull requests #12 merged". Returns lines and the number done.
- cmd/bfc/sync.go: bfc sync runs autoDone after a successful sync, prints the lines, pushes again when a plan was done; Long help describes it.
- cmd/bfc/tui.go: tuiSyncer keeps a mergeCache; after SyncOK runs autoDone, pushes when done > 0, sets Changed and SyncResult.Notice (lines joined by "; ").
- internal/tui/sync.go: SyncResult.Notice; syncState keeps it from the last good sync; hint() shows it in green when not offline or in conflict.

## Acceptance criteria
- AC-4: TestSyncMarksAMergedPlanDone (author is the clone's git author, merged_prs, pushed, printed), TestTheTUISyncMarksAMergedPlanDone, TestTheAppShowsTheAutomaticDone.
- AC-6: TestSyncTakesNoDoneWithoutAutoOrAMerge (no section, offer, open, only closed, none).
- AC-7: TestSyncKeepsTheRequiredCheck.
- AC-8, AC-9: TestSyncTakesNoDoneForAnAgentOrWithoutGh.

## Tests
golangci-lint no issues; go test ./... 1007 passed. -race not available locally (no cgo).

## Left
none

## Questions
none
