---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-25T08:16:18Z
agent: claude-code
plan: 01MAMX5QNXG5YA35MQT6XN45WM
pr: 340
head_sha: 27d5a64ff5f5713f80e01cb112fee2f249861bc8
base_sha: 379853461df1d8de67c2465a61cf0a559c1d6773
plan_blob: e2f0f283af5f8394317a2d7b22bd47c8a63faf93
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: met
  AC-10: met
  AC-11: met
  AC-12: met
  AC-13: met
  AC-14: not-met
  AC-15: met
  AC-16: not-met
out_of_scope:
  - cmd/bfc/crewwords.go and cmd/bfc/runstate.go fix an existing race that let a reader see half of a Task record (atomic write with retries on Windows), which the plan does not call for.
  - desktop/src/main/crew.ts and service.ts also look at the crewmates once a minute without the focus while nobody is at work, beyond the plan's approach (the maintainer agreed in Question 01MAN1HKDBXRXHMY2FDHF3AN66).
---

**14 met, 2 not met, 0 cannot verify** (head 27d5a64, base 3798534).

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `crew report` needs the mark of a Task session, and `handoff` is refused there and names it; TestOnlyACrewmateReports. |
| AC-2 | met | `turnResult` and `takeSendBack` give one more turn per Claim, an error is stuck at once, a stop or interrupt is neither; tests cover each. |
| AC-3 | met | The stuck mark keeps Claim and worktree and the runner skips it; TestAStuckCrewmateKeepsEverything. |
| AC-4 | met | `gatherReports` and the finished plans in the snapshot wake as described; crewwake tests. |
| AC-5 | met | The runner needs no app; reports stay untold until one turn gets them all. |
| AC-6 | met | Words resume the session and use the attempt; stuck again, the Task is Blocked; TestTheFirstmateHelpsOnce. |
| AC-7 | met | `blockUnhelped` runs only after a successful turn; a decision is one Question in the same commit; tests cover failure and answer. |
| AC-8 | met | `refuseHelp` limits a wake and says why; words of the developer remove the used attempt. |
| AC-9 | met | Without a snapshot the Task is Blocked at once. A decision lists its Question beside the Blocked Task, as Blocked Tasks already did. |
| AC-10 | met | The session is sent back with the files and the plan branch and merged after a new reading; TestAConflictIsResolvedByItsCrewmate. |
| AC-11 | met | A second conflict or no new reading merges nothing and is stuck with the files; TestAConflictThatStaysIsStuck. |
| AC-12 | met | No path changes the model; retry is refused for a stuck Task and for the First mate. |
| AC-13 | met | 15 s look while a crewmate works or is stuck, one wake per report or plan, state and words shown. Exception the maintainer accepted: with nobody at work the look is every 60 s, so a runner started elsewhere can be noticed later than 20 s. |
| AC-14 | **not met** | `crew status` and the tasks tab name it, but `bfc work` does so only when no other Task can go on. While another Task works, the phase is `working`, the message leaves the stuck Task out and its row says nothing of it; TestWordsStartAStuckCrewmateInTheSameRun pins that. |
| AC-15 | met | The firstmate skill says to help once, never widen and leave decisions to `bfc`; the size test passed at 1f6da2f. |
| AC-16 | **not met** | The pull request says the manual run is not done and has no log lines. |

Out-of-scope changes:

- `cmd/bfc/crewwords.go`, `cmd/bfc/runstate.go`: a fix of an existing half-written Task record race.
- `desktop/src/main/crew.ts`, `service.ts`: the look once a minute without the focus (accepted in Question 01MAN1HKDBXRXHMY2FDHF3AN66).

Note: the Task readings end at 1f6da2f, so the later commits (a38e581, cfb731b, 21113cb, 27d5a64) have no recorded reading; CI was still running when this was checked.
