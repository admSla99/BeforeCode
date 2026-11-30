---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-30T22:12:17Z
agent: claude-code
plan: 01M8PYM0C4K11AY6H0RJKZN8B0
pr: 151
head_sha: 8f0607ddf9990592db9e198f7e488d9c98ef1dbc
base_sha: 26a761b0a1f35a0024d1031d6ac41f8c30a72776
plan_blob: 90e2801424f587e0dca6177b13190e196f07dd1c
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: cannot-verify
  AC-6: met
  AC-7: not-met
  AC-8: met
  AC-9: not-met
  AC-10: cannot-verify
  AC-11: met
out_of_scope: []
---

7 met, 2 not met, 2 cannot verify, no out-of-scope changes.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `tuiPlans.Detail` sets `CanImplement` from `core.CheckImplement`; the tasks tab offers `p` and `i` (golden `TestImplementOfferedOnTheTasksTab`, `TestDetailOffersImplementOnTheCurrentPlan`). |
| AC-2 | met | `TestCheckImplement` covers every state, Task states and an agent; the adapter returns before the check inside an agent; `TestImplementNotOffered` shows `run bfc start bfc-5v7x first` and that `i`/`p` do nothing. |
| AC-3 | met | `p` returns `tea.SetClipboard(prompt)` (OSC 52) and sets `implementation prompt copied` (`TestImplementCopiesThePrompt`). |
| AC-4 | met | `implementPrompt` names the Short ID, `bfc prime implement <id>`, every open or Paused Task one at a time, `bfc claim`/`bfc handoff`/`bfc push`, `bfc ask` to the plan author, stop when Paused, no Gate and no pull request (`TestImplementPromptNamesThePlanAndTheRules`). |
| AC-5 | cannot-verify | A manual check in a real Claude Code session; the pull request leaves its box unchecked and records no result. |
| AC-6 | met | The confirmation shows the command with `-p`, `--permission-mode acceptEdits`, `--allowedTools 'Bash(bfc:*)' 'Bash(git:*)'` and the log path; Esc starts nothing; the run starts in the root with `claude.command` (`TestImplementConfirmation`, `TestImplementRunStartsClaudeAndKeepsTheLog`). The prompt itself is shown as `<implementation prompt>`, not its text. |
| AC-7 | not-met | The detail shows `firstLine(r.result)` (detail.go), the first line of the agent's result, where the criterion asks for its last line; the test expects the first line of a two-line result. Running, `i` withheld, usable TUI and the reload are met. |
| AC-8 | met | `tuiImplement.Run` writes every Event as a JSON line to `<git dir>/beforecode/implement/<plan ULID>-<ULID>.log`; the test checks the log and an unchanged `git status`. |
| AC-9 | not-met | `answerQuit` cancels the run's context and returns `tea.Quit` at once, without waiting for the `claude` process to end (the Grill waits, `quitting` in grill.go); bfc can exit before `exec.CommandContext` kills the process, which then keeps running. The test uses a fake that only observes the cancel. Asking and Esc keeping the run are met. |
| AC-10 | cannot-verify | Lint passed in CI; the CI test jobs (with `-race` on Linux and macOS) were still running, and `-race` could not run locally. The goldens fit 80x24. |
| AC-11 | met | ADR 0020 records the permissions, the Current plan rule and the background run with its log; `docs/design.md` and `CONTEXT.md` describe both actions. |

No out-of-scope changes.
