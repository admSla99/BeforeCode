---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-26T10:43:01Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 4e313b071f390cf32c69fef0bf51c38cf93728f3
base_sha: d8ae1edf918fc0cefdc5cee241546de449a4cb6d
plan_blob: 118137025359272e72f1c6f4bc0c327f676f3e3e
findings:
  - severity: blocking
    file: desktop/src/renderer/src/crew.test.ts
    text: 'Commit 404db8d adds or edits tests in desktop/src/main/crew.test.ts, desktop/src/renderer/src/crew.test.ts, desktop/src/renderer/src/lib/crew.test.ts, desktop/src/main/clones.test.ts and desktop/e2e/app.spec.ts (AC-14, and AC-8 through CrewReader.news). No Handoff has a run of them against code they should reject: the released T-5 Handoff lists only passing runs, and the completed one has rejecting runs only for ipc.test.ts and TestACrewmateStopsAtItsCostLimit. AGENTS.md requires that run for every new or edited test.'
  - severity: advice
    file: internal/shellgate/ships.go
    line: 72
    text: git checkout counts as reading whenever `--` appears anywhere in it, so `git checkout -b copy --` makes a branch and `git checkout <branch> --` puts HEAD on a branch of the clone; after that the allowed git merge, git reset --hard and git cherry-pick move that branch. This goes against ADR 0060 decision 7 and AC-3's 'no new branch'. Treat `--` as reading only when a path follows it and neither -b, -B nor --orphan is given, and add these cases to TestShips.
  - severity: advice
    file: cmd/bfc/usagelog.go
    line: 32
    text: AC-9 names `bfc usage --by role`, which has no such flag; the departure is only an open Question to the plan author. It needs a decision, and a note in the pull request or an edit of AC-9, before the pull request.
  - severity: advice
    text: The AC-15 question run (question in the app, crewmate answers, First mate tells it, 'Fix it.' gives a plan) used a longer skill wording than the committed one, by the Handoff's own account; the committed skill was only checked for whether it starts a crewmate (12 of 12). Re-run the whole flow with the committed skill and put the log lines into the pull request, as AC-15 asks.
  - severity: advice
    file: cmd/bfc/firstmate.go
    line: 85
    text: Commit e00155a adds the pointer to `bfc crew spawn` to the refusal the First mate gets from the shell gate. That pointer is what fixed the real run, but no test checks it and no rejecting run was recorded.
  - severity: advice
    file: cmd/bfc/implementwork.go
    line: 1072
    text: Cost is added only when a usage event reaches session(). In usagelog.go, mid-stream results are dropped once the context is cancelled, so a stopped turn whose usage is dropped is not counted, and repeated stop and steer could get past max_cost (AC-10). The last results get a grace wait, so this is probably rare; a test that stops a turn and checks what was added to cost.json would settle it.
---

The Go side mostly does what the criteria ask, and its tests were each run once against code they should reject. The new Desktop app tests of commit 404db8d (AC-14, the app waking the First mate for an answer) were never run against code they should reject. The shell gate's branch check has a gap with `git checkout ... --`, and AC-9 and AC-15 still need a decision or a re-run before the pull request.
