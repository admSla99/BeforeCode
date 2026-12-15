---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T16:05:51Z
agent: claude-code
plan: 01M9K44R000Q9ET4HHAA18WJN9
pr: 199
head_sha: 818d9c2f944efc21c20cd2bfec3ef797cb2e850d
base_sha: 65db947572717da59c078d5aac4967468bcfccbe
plan_blob: ace21c956b14b1cbbd680f9e9d3c9bedc4a62dbc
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
  AC-14: met
out_of_scope: []
---

**14 met, 0 not met, 0 cannot verify.**

| Criterion | Status | Reason |
|---|---|---|
| AC-1 | met | `cmd/bfc/checkrun.go` runs one `newCheckTurn` (checkPrompt, checkTools) per pending pull request, waits, prints `pull request #n: <last line>` and `log:`; `TestCheckRunChecksThePullRequestThatHasNoCheck` asserts one turn, prompt, tools, log and result. |
| AC-2 | met | With no pending pull request it prints `no pull request of <id> needs a plan check` and returns nil; `TestCheckRunWithNothingToCheck` covers checked, no pull request and closed only. |
| AC-3 | met | `runChecks` reads no config; the AC-1 test runs subtests `manual` and `no check section`. |
| AC-4 | met | `check run` is not in `gateCommands`; `newCheckTurn` passes `Unset: [CLAUDECODE]` to the new `claude.Options.Unset`; `TestCheckRunInsideClaudeCode` and `TestUnsetVariablesDoNotReachClaudeCode`. |
| AC-5 | met | A failed turn is collected and the loop continues; the error lists each failed pull request with its log; `TestCheckRunGoesOnAfterAFailedTurn`. |
| AC-6 | met | `checkRunJSON{pr, log, result, error}` encoded as a list (`[]` when empty); `TestCheckRunJSON`. |
| AC-7 | met | Uses `checkProblems`, the same path and gh error text as `bfc done` (which wraps it in its own prefix); `TestCheckRunWithoutGh` for missing and logged out, no turn. |
| AC-8 | met | `checkTools` replace `Bash(bfc check:*)` with `Bash(bfc check record:*)` and `Bash(bfc check find:*)`; `TestCheckToolsCannotStartACheckRun`. |
| AC-9 | met | `autoCheckNote` in `primeimplement.go`: after the pull request run `bfc check run <id> --json`, timeout of at least 10 minutes (`600000`), do not check it yourself; tests for the view and the config. |
| AC-10 | met | The note is appended only when `AutoCheck`; tests assert the manual / no-section note is byte-for-byte the old text. |
| AC-11 | met | The note is in the every-Task-completed branch only; test covers a Paused and an open Task under auto. |
| AC-12 | met | `runPrompt` gains the sentence; `TestOnlyTheRunPromptLeavesThePlanCheckToBfc` checks `implementPrompt` equals the old body. |
| AC-13 | met | `tuiChecker.Pending` keeps its gates and calls `pendingChecks`, whose body is the old loop moved verbatim; no TUI-check test changed, and CI passed on Linux and Windows (macOS cancelled). |
| AC-14 | met | New `docs/adr/0031-…md` records the decisions and amends ADR 0023 decision 6 (status line of 0023 updated); `docs/design.md` and `README.md` list `bfc check run`. |

No out-of-scope changes. `claude.Options.Unset` in `internal/agent/claude` was not listed under Affected areas, but it is how step 3 and AC-4 are met; it is recorded in ADR 0031 and in the open Question 01M9WZK0MDRSJM0ZXD5ZTJC5PN.
