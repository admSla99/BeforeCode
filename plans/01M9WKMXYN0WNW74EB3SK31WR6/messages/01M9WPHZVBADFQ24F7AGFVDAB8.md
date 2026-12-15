---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T11:14:13Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: plan.md#AC-3
---

AC-3 measurement on PR #197 (run 49524113352): every Windows job finished in at most 5:34, but the whole run took 15:14, 14 s over the 15-minute limit, because Test (macos-latest) waited 5:04 for a runner before it started (no other run of this repository was active; its own run time was 9:56). Does AC-3 count runner queue time? If it does, should I re-run CI for a new measurement, or do you accept this run, or change the workflow (e.g. nothing; macOS is already one job)?
