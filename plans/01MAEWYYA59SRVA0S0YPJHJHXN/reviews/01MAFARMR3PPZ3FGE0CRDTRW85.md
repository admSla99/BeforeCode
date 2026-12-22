---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T16:53:43Z
agent: claude-code
round: 1
verdict: blocking
head_sha: 3971ce22af7d2a7d34e80804f5dc4de741238eb6
base_sha: 6f0dc262a35d27bc2ef9a94c3daf186dcbaef471
plan_blob: 6cd9b8c3bcda02013391a15c88a26f26976f35eb
findings:
  - severity: blocking
    file: cmd/bfc/implementwork.go
    line: 160
    text: 'The recovery loop calls record only when mergeAndHandOff stops or fails, so a successful recovered merge does not clear the Task''s earlier outcome. Example: T-1 is Blocked on a Question while the runner still works T-2. A person claims T-1, commits in its worktree and runs bfc handoff --done. BlockedTasks lists only Paused Tasks, so in the next round T-1 leaves asked and attempted, and this loop merges it and removes its worktree. ended still holds T-1''s `asking` outcome, so once T-2 completes the run ends as asking with "T-1 is Blocked", although every Task is completed and merged, and finish() is never called. This contradicts AC-1 and the plan''s Approach ("a completed Task has none"; recovered merges "go through the same place"). Record an empty outcome for t.ID when the recovered merge succeeds.'
  - severity: blocking
    file: cmd/bfc/blocked_test.go
    line: 275
    text: No test covers a stopped Task whose completed branch is merged by the recovery loop at the start of a round, although the plan's Approach names that path. Both tests that complete a stopped Task do it through a second session of the runner, so they pass with the stale outcome above. Add a test in which T-1 is Blocked, is claimed and handed off with --done outside the runner while T-2 still runs, and the run must then end as finished.
---

The per-Task outcomes fix the case where the runner's own session completes the stopped Task again, and the new tests cover that case and AC-3. A stopped Task whose completed branch is merged by the recovery loop of the same run keeps its old stop, so the run still ends without the Change review and the pull request. That is the symptom of #292 and leaves AC-1 unmet on that path.
