# ADR 0031: An implementation from the pasted prompt ends with a plan check

Date: 2026-12-15. Status: accepted. Decided by the maintainer in plan bfc-0q9e. Amends ADR 0023: decision 6 gets a third automatic trigger, and the tools of decision 5 are narrowed.

## Context

Under `check.run: auto` (ADR 0023 decision 6) a plan check started on its own only after a non-interactive run in the TUI (`i`), from `bfc done` on a terminal, or from `v` in the plan detail. An implementation from the copied Implementation prompt (`p`, ADR 0024) runs in the developer's own Claude Code session: the TUI does not see it end, and neither the prompt nor `bfc prime implement` mentioned the check. The agent opened the pull request and stopped, and the pull request had no plan check although the repository asked for automatic checks (plan bfc-agh0, pull request #193).

## Decision

1. **`bfc check run <id> [--json]`.** A new command starts the same headless check turn as `v` (`newCheckTurn`: a new session with only `checkTools`, ADR 0023 decision 5) for each open or merged pull request of the plan that needs a check, one after another, and waits for each. A pull request needs one when `core.CheckRequirement` reports `NeedsCheck` for it: no check of the current `plan.md` and head. The TUI's check after a run uses the same selection (`pendingChecks`). The command prints the tools of each turn on stderr, then each pull request with the last line of the turn's answer and its log; with nothing to check it says so and succeeds. A failed turn does not stop the next; the command fails at the end naming each failed pull request and its log. `--json` prints a list of `{"pr", "log", "result", "error"}`. Like `bfc done`, it needs `gh`, logged in.
2. **It is not a Gate and follows no config.** It runs inside an agent and under `check.run: manual` too, because a person may start a check by hand; only the instruction to run it depends on `auto`.
3. **The instruction comes from `bfc prime implement`.** Under `check.run: auto`, once every Task of the plan is completed, its note says: once the pull request is open, run `bfc check run <id> --json` with a Bash timeout of at least 10 minutes, report the result, and do not check the pull request yourself. Under `manual`, without a `check` section, or while a Task is Paused or open, the note is as before. The pasted prompt does not change, so the config at the time the agent finishes decides, not the config when the prompt was copied. The `implement-task` skill's "After the last Task" points to the note.
4. **The run started with `i` does not start it.** `runPrompt` says not to run `bfc check run`, because the TUI starts the check after the run (ADR 0023 decision 6 A). Either way a pull request checked once no longer needs a check, so the other path finds nothing.
5. **The check turn starts from inside Claude Code.** Its `claude` process gets no `CLAUDECODE` (`claude.Options.Unset`), so it is not refused as a session inside a session; Claude Code sets the variable again for the turn's own tools, so `bfc` inside the turn still knows it runs in an agent.
6. **A check turn cannot start another.** `checkTools` allow `Bash(bfc check record:*)` and `Bash(bfc check find:*)` instead of `Bash(bfc check:*)`, so a check turn cannot run `bfc check run`.

ADR 0023 decision 6 now reads with a third trigger: (C) under `run: auto`, the agent of the pasted prompt runs `bfc check run` after it opened or found the pull request, as `bfc prime implement` tells it.

## Considered options

- **A Claude Code subagent that follows `bfc prime check`.** Rejected: it ties the check to one harness, and a subagent of the implementing session is not the new session with restricted tools that ADR 0023 asks for.
- **Check in the implementing session.** Rejected as in ADR 0023: the agent would review its own work.
- **Build the instruction into the pasted prompt when `p` copies it, from the config.** Rejected: the config could change between copying and finishing, and the prompt would differ by repository.
- **Start the check in the background and return at once.** Rejected: the check would not be stored and pushed before the agent ends, and the agent could not report its result.
- **A `--pr` option or re-checking a pull request that has a valid check.** Left out; `v` and a request in Claude Code remain for that.

## Consequences

- In a repository with `check.run: auto`, an implementation from the pasted prompt ends with a stored and pushed plan check of its pull request, without an extra request from the developer.
- The implementing agent waits minutes for the check, with a long Bash timeout.
- `bfc check run` is also a way for a person or a script to run the missing checks of a plan from the command line.
