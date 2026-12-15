---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T11:14:22Z
agent: claude-code
task: T-4
done: false
---

Measured PR #197's CI run against the baseline in the PR description; AC-3 misses 15 min by 14 s through macOS runner queueing; the post-merge part waits for the merge

## Changed
- PR #197 opened (Plan: bfc-0wnw); its description has a Measurements table for run 49524113352. No code change in this Task.

## Acceptance criteria
- AC-3: partly: Windows jobs 2:50–5:34 (limit 12), no test dropped (each shard logged `runs 106 of 424 tests`), -race on Linux and macOS. The whole run took 15:14 (limit 15) because Test (macos-latest) waited 5:04 for a runner; question 01M9WPHZVBADFQ24F7AGFVDAB8.
- AC-4: covered: Test (ubuntu-latest), Test (macos-latest), Lint reported on PR #197.
- AC-5, AC-6: not measurable before the merge. The PR run uploaded tested-tree-ce86554767e8b9b2e68cbcb9ffa67abb93864f4d (head_repository_id = this repository).

## Tests
- CI of PR #197: all 12 checks passed; Already tested skipped on the PR as designed; Tested uploaded the artifact.

## Left
- Answer to 01M9WPHZVBADFQ24F7AGFVDAB8: accept this run, or re-run CI (`gh run rerun 49524113352`) and record the new times.
- After a person merges PR #197: find the CI run of the push to main (`gh run list --branch main --workflow CI --limit 1`), check that Already tested printed skip=true and named run 49524113352 (if main did not move before the merge), that test and Desktop jobs were skipped and Lint ran, note its duration (limit 3 min) under "After the merge" in the PR description, then hand off T-4 --done. If main moved, every job runs (AC-6) and the note says so.

## Questions
- 01M9WPHZVBADFQ24F7AGFVDAB8 (AC-3: does runner queue time count?)
