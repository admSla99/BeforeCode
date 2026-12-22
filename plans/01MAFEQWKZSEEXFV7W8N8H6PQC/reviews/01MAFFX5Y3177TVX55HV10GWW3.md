---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:23:34Z
agent: claude-code
round: 1
verdict: pass
head_sha: 657940dd39cffdace4ca8e28661e5e77840344f9
base_sha: 2d332899d4445ed5b1bd530a144a5bcfd75b5a06
plan_blob: 71848f58fd8069e3fe75b43c677a7e8f8b91ab05
findings:
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 413
    text: The prompt now says that all bfc commands that read or write the plan are part of a Task's work, and it never mentions Gates. The plan reasons that the fixed denials refuse Gates first, but fixedPart compares only literal words. A Gate built at run time, such as `c=approve; bfc $c <id>` or `bfc $(echo approve) <id>`, passes step 1 and reaches the reviewer, which is now told that such commands belong to the Task. bfc's own refusal to run a Gate inside an agent is still a second guard. One clause such as "except the Gates (submit, approve, ...), which are for people" would close this. The same sentence excludes only `bfc evidence run --`, although docs/design.md says the wrapper also runs a command without the `--`.
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 330
    text: Naming the time limit when it ends before the reviewer starts is not in the plan. It is correct, still denies and has a test, but the Question that asks the author to accept this deviation is still open. It should be answered before the merge, and the pull request should name the deviation.
---

The change meets AC-1 to AC-8: the reviewer's prompt holds the Questions of the session's own Task with a person's answers, bounded to 8 KiB and marked as facts, and it says what bfc push is. The fixed denials still run before the reviewer, and retryPrompt prints the same text as before. The new tests cover each criterion; two points are advice only.
