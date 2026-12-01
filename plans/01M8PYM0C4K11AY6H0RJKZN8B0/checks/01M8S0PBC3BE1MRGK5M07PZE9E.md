---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T14:38:43Z
agent: claude-code
plan: 01M8PYM0C4K11AY6H0RJKZN8B0
pr: 151
head_sha: 42131fec1e8fa87c81b49dcf346afeca48fc5e04
base_sha: 26a761b0a1f35a0024d1031d6ac41f8c30a72776
plan_blob: 90e2801424f587e0dca6177b13190e196f07dd1c
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: cannot-verify
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: met
  AC-10: met
  AC-11: met
out_of_scope: []
---

10 met, 0 not met, 1 cannot verify, no out-of-scope changes.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `tuiPlans.Detail` sets `CanImplement` from `core.CheckImplement`; the tasks tab offers `p` and `i` (golden `TestImplementOfferedOnTheTasksTab`, `TestDetailOffersImplementOnTheCurrentPlan`). |
| AC-2 | met | `TestCheckImplement` covers every state, Task states and an agent; the adapter returns before the check inside an agent; `TestImplementNotOffered` shows `run bfc start bfc-5v7x first` and that `i`/`p` do nothing. |
| AC-3 | met | `p` returns `tea.SetClipboard(prompt)` (OSC 52) and sets `implementation prompt copied` (`TestImplementCopiesThePrompt`). |
| AC-4 | met | `implementPrompt` names the Short ID, `bfc prime implement <id>`, every open or Paused Task one at a time, claim/handoff/`bfc push`, `bfc ask` to the plan author, stop when Paused, no Gate, no pull request (`TestImplementPromptNamesThePlanAndTheRules`). |
| AC-5 | cannot-verify | A manual check in a real Claude Code session; the pull request leaves it unchecked and records no result. |
| AC-6 | met | The confirmation shows the command with `-p`, `--permission-mode acceptEdits`, `--allowedTools 'Bash(bfc:*)' 'Bash(git:*)'` and the log path; Esc starts nothing; the run starts in the root with `claude.command`. The prompt is shown as `<implementation prompt>`. |
| AC-7 | met | The detail now shows `lastLine(r.result)`; `TestImplementRunsInTheBackground` expects the last line of a two-line result; running, `i` withheld, usable TUI and the reload are covered. |
| AC-8 | met | Every Event goes as a JSON line to `<git dir>/beforecode/implement/<plan ULID>-<ULID>.log`; the test checks the log and an unchanged `git status`. |
| AC-9 | met | On yes the app cancels the run and quits only on `implementDoneMsg`, which comes after the adapter waited for the process (`TestImplementQuitDuringARunAsks`, `TestImplementRunEndsOnlyAfterTheProcessStopped` with a hanging fake `claude`); Esc keeps the run. |
| AC-10 | met | CI passed on 42131fe: build, `go test -race` on Linux and macOS, `go test` on Windows, Lint; the goldens fit 80x24. |
| AC-11 | met | ADR 0020 records the permissions, the Current plan rule and the background run with its log; `docs/design.md` and `CONTEXT.md` describe both actions. |

No out-of-scope changes.
