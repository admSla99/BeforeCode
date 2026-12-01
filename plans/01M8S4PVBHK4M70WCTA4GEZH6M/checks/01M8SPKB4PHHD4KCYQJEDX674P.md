---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T21:01:33Z
agent: claude-code
plan: 01M8S4PVBHK4M70WCTA4GEZH6M
pr: 152
head_sha: d68a1bf614935ac887800e45a6a4b349260ea21d
base_sha: 91b889fe1c887f10500764dfd4b79ff7019e134c
plan_blob: aed399160fdb3f870173aea0bd9ccd39dbf7a238
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
out_of_scope: []
---

8 met, 0 not met, 0 cannot verify; no out-of-scope changes.

| Criterion | Status | Reason |
|---|---|---|
| AC-1 | met | `internal/tui/detail.go` adds the line to the confirmation with no new key; `TestImplementConfirmation` asserts it, the golden file stays 80x24, Enter/Esc are unchanged. |
| AC-2 | met | `implementTools` adds `Bash(gh pr create:*)` and `Bash(gh pr view:*)`; `TestImplementPrepareShowsTheCommandAndTheLog` checks the shown line, `TestImplementRunStartsClaudeAndKeepsTheLog` the arguments passed to `claude`. |
| AC-3 | met | `runPrompt` says push the branch, `gh pr view`, else `gh pr create` with `Plan: <id>`, URL as the last line, and lacks "Do not open a pull request" (`TestRunPromptOpensThePullRequest`). |
| AC-4 | met | `runPrompt` says "When a Task ended Paused, open no pull request", "Never merge", and the shared body forbids Gates (`TestRunPromptOpensThePullRequest`). |
| AC-5 | met | `implementPrompt` is `promptBody` plus the old last sentence, the same text as before; `TestImplementPromptLeavesThePullRequestToThePerson`. |
| AC-6 | met | Neither prompt contains `bfc start` (both prompt tests); the diff adds no network or GitHub API code. |
| AC-7 | met | The `implement-task` skill's "After the last Task" opens a PR already asked for without asking again and otherwise offers it; `TestPrimeImplementOpensAPullRequestAlreadyAskedFor`. |
| AC-8 | met | `docs/adr/0021-run-opens-the-pull-request.md` is new and supersedes/extends ADR 0020 decisions 2 and 3; ADR 0020's status, `docs/design.md` and `CONTEXT.md` describe the run opening the PR. |

No out-of-scope changes.

Note (not a Finding): in the skill, the "already asked" branch names `gh pr view` but the `gh pr create` with a `Plan:` line is spelled out only in the sentence that follows the "Otherwise" branch; the run prompt states it explicitly, so the run is covered.
