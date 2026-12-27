---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-27T22:20:10Z
agent: claude-code
plan: 01MAS2RKPM8DFCGXGHRS733Y44
pr: 344
head_sha: a9b3216c009f22dbcfb01ab862574cac237c83e2
base_sha: 431f31e5a9e652e671f5eeaef9c2b24c0b613ac0
plan_blob: be53d5e1adb49823a2c6535f6f8abf7470f46198
criteria:
  AC-1: cannot-verify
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
  AC-14: met
  AC-15: met
  AC-16: cannot-verify
out_of_scope: []
---

**14 met, 0 not met, 2 could not be verified.** Judged from the diff and the Task Evidence; no test was run again.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | cannot-verify | The three readings use no cgo, a failed reading is an error, and Linux passed in T-1. No Windows or macOS result was visible: the Windows test jobs were still running, and the macOS run is only linked in the description. |
| AC-2 | met | `Reading.Fits` computes both bounds and takes the smaller; `TestAC2Fits` covers the edges. |
| AC-3 | met | `run.parallel` limits nothing, `bfc doctor` says to remove it, and `TestTasksStartByRoom/5` expects five sessions at once with `parallel: 2`. |
| AC-4 | met | The ledger counts each unsettled start and changes under a lock; tests cover ten Tasks with room for three and eight askers for the last room. |
| AC-5 | met | With nobody at work one starts without looking at the reading, and entries of dead processes are removed. |
| AC-6 | met | Questions stand before Tasks in the line, in the order they entered it, and nothing running is stopped. After a resume the question processes enter the line as they come up, which the code does not order. |
| AC-7 | met | Queued shows in `bfc crew status`, `bfc work` and the TUI without a Claim; a stop ends a queued question. |
| AC-8 | met | A top-level `rejected` of `five_hour` or `seven_day` keeps Claim, session, worktree and words, and logs the raw event. The form of a real refusal is an assumption, as the pull request says. |
| AC-9 | met | Tasks, questions (also those already in the line) and the steps look at the mark before they start; `bfc run` and words name `bfc crew resume`. |
| AC-10 | met | A refused review stores no round, the fix session is resumed with its changes, and the test ends with one finished plan. |
| AC-11 | met | What waited is held after the reset until a resume; crewmates and the fix session resume their sessions, while a review and the pull request session start anew. |
| AC-12 | met | One try at a time at the reset or after 30 minutes, the others after an answer, and the key is refused in a team file. |
| AC-13 | met | Only the First mate with whole sentences of its turn's message may resume, a wake is refused, and `bfc config set` refuses agents. |
| AC-14 | met | Another type of refusal stops the crewmate with `stopped_by: spend` and the message; only words start it. |
| AC-15 | met | The app shows Queued, the local reset time, Resume and the switch, with one card without auto resume; the Playwright test uses them by keyboard. |
| AC-16 | cannot-verify | The pull request has the log lines and says no real refusal was seen, but the runs stand only as prose, with no Evidence reading, and a diff cannot show them. |

No out-of-scope changes.
