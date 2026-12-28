---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T13:12:43Z
agent: claude-code
plan: 01MAY4RA6GPN5B8CEYXJTQMJGH
pr: 349
head_sha: f2f539f782b4bd3840f5dbfd330e5d5532d1c283
base_sha: cc6133a12169f6ad4a166c5b2f244f19ed06e3b2
plan_blob: e4d2a2519bd40a4ec238388a2622fa42990d693a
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
out_of_scope: []
---

**10 met, 0 not met, 0 cannot verify.** CI was still running when this was checked, so no test result comes from it.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | T-5's recorded run of the script at 4e65442f: largest plan, app click, median 0.28 s (slowest 0.29 s). |
| AC-2 | met | Same run: largest plan, TUI Enter, 0.19 s (slowest 0.21 s). |
| AC-3 | met | Same run: bfc-pn5b in-progress, 0.35 s in the app (slowest 0.39 s), 0.19 s in the TUI. |
| AC-4 | met | The description has before and after times from the script for both plans in the app and the TUI. |
| AC-5 | met | TestShowStartsFewGitProcesses holds show and show --json at 12 or fewer with no growth; T-2 recorded it failing without the fix. Only an up-to-date index is covered. |
| AC-6 | met | TestTheTUIDetailStartsFewGitProcesses does the same for the TUI Detail. Only an up-to-date index is covered. |
| AC-7 | met | From reading the diff: without --no-prs the printing is unchanged and the new single read gives the same data. The byte-for-byte comparison in the description is not a recorded reading. |
| AC-8 | met | show --no-prs skips showMerges for an in-progress plan, TestShowNoPRsStartsNoGh covers it, and the app passes the flag. |
| AC-9 | met | Detail starts no gh, offers no done while unread and the screen says it is reading; adapter and screen tests cover before and after the read. |
| AC-10 | met | A stale entry keeps the merges and done while it is read again; adapter and screen tests cover it. |

No out-of-scope changes.

Notes, not Findings: the times were taken before the last commit f2f539f7, which only adds a retry for a bfc without --no-prs; no run of its test is recorded.
