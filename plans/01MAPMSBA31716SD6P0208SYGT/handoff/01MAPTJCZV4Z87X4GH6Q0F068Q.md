---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-25T14:44:36Z
agent: claude-code
task: T-5
done: false
---

The app shows the questions and the cost limit and its tests pass; the real run of AC-15 is not finished.

## Changed
desktop/src (shared types, decode and api; main/crew.ts and service.ts; lib/crew.ts, CrewPanel, CrewSheet, App), desktop/e2e, desktop/README.md: commit 404db8d. Commit e00155a changes the firstmate skill and the refusal of the shell gate after what the real run showed.

## Acceptance criteria
- AC-14: covered by crew.test.ts (main, lib, renderer), clones.test.ts and the e2e test 'crewmates of two plans'
- AC-15: NOT met yet, see Left

## Tests
At 404db8d: npm run check, vitest (484 passed, 4 skipped) and playwright (6 passed). At e00155a: only the Go tests of the skill and of the First mate's reading commands were run.

## Left
- AC-15 with the real Claude Code (2.1.358, haiku), in a throwaway repository with a local bare remote, bfc and app built from this branch, BFC_WORKTREES set elsewhere, and no CLAUDE* or BFC_* variables in the app's environment. Seen so far: asked why a check fails, the First mate answered by reading, which is right. Asked to run the check, it said that it cannot and offered a plan instead of starting a crewmate; e00155a answers that, but the run after it was stopped before its result was looked at. Still to show: a question asked in the app, answered by a crewmate and told by the First mate; 'Fix it' gives a plan and no crewmate; a Task with a tiny crewmate.max_cost stops, is allowed more in the app and finishes. The log lines go into the pull request.
- A kept First mate session has the old skill until it starts anew; not solved.
- AC-9 names bfc usage --by role; bfc usage prints the roles without a flag and none was added. Not yet recorded with bfc ask.
- Then: hand off T-5 as done, bfc review bfc-1716 --no-fix, the pull request with Closes #326 and Plan: bfc-1716, the plan check if asked for, and CI. None of these was started.

## Questions
none
