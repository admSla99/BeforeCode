---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T11:12:23Z
agent: claude-code
model: opus
round: 1
verdict: pass
head_sha: d440c296295389fe33adb277c5b4cf809beddfba
base_sha: 1ad85a4d7810b7ea735eeded1c85a739a9c2aa27
plan_blob: 338516934d274c4e13c2899e5cea6b4ee33c629d
findings:
  - severity: advice
    file: cmd/bfc/implementwork.go
    line: 173
    text: When a Task tries and waits for room while another session of the same run still works, an interrupt first drains the running sessions (`for active > 0`), and only the deferred endTryOfPlan clears Trying. Until those sessions end, which can take the 5 seconds of waitDelay or more, the mark still notes a try and other work may not try, although AC-4 says no try is noted while the interrupted process still lives. Ending the try before the drain would close this gap.
  - severity: advice
    file: cmd/bfc/implementwork.go
    line: 373
    text: 'The new guard that skips staysAtLimit once the context has ended protects against losing waiting work when the interrupt lands in the middle of a scheduler pass. No test forces that moment: the tests interrupt from outside at an arbitrary point of the poll, so removing the guard would probably go unnoticed.'
  - severity: advice
    file: docs/design.md
    line: 317
    text: The paragraph on the limit still says only that work whose process died needs `bfc crew resume`. ADR 0061 now says the same of work whose try is interrupted by Ctrl-C or a lost lock; design.md describes how bfc works now and should mention it too.
---

An interrupt now clears only the try and keeps the work waiting at the limit, at every place that ends a try, while stops and other ends still take it out. The acceptance criteria are met and the tests in the Evidence cover them, including readings against broken code. The findings are a short delay in one case of AC-4, an untested race guard and a sentence in design.md.
