## Context

Under `check.run: auto` (ADR 0023 decision 6) a plan check starts on its own only after a non-interactive run in the TUI (`i`), from `bfc done` on a terminal, or from `v` in the plan detail. An implementation from the pasted Implementation prompt (`p`, `implementPrompt` in `cmd/bfc/implement.go`) runs in the developer's own Claude Code session: the TUI does not see it end, and neither the prompt nor `bfc prime implement` mention the check, so the pull request stays unchecked (plan bfc-agh0, pull request #193).

Decisions from the Grill:

- The pasted session starts the check with a new command, `bfc check run <id>`. It starts the same new headless check turn as `v` (`newCheckTurn` in `cmd/bfc/checkturn.go`, a new session with only `checkTools`) for each pull request of the plan that needs a check. The implementing session never checks its own work (ADR 0023, considered options). One code path, not tied to Claude Code (01M9WYMKPA6M93RKECH72K0ZX0).
- The instruction comes from `bfc prime implement`: once every Task is completed and `check.run` is `auto`, it says that after the pull request the agent runs `bfc check run <id>`. The pasted prompt stays the same text. The run's prompt (`runPrompt`) says not to start the check, because the TUI starts it after the run (01M9WYMTXYRGCG3QCR51Y2VDFT).
- `bfc check run` waits for each check turn to end, shows its progress and its last line. The check is stored and pushed (by the turn's own `bfc check record` and `bfc push`) before the agent ends. A check takes minutes, so the instruction asks for a long command timeout (01M9WYMXV7XM5F90JGVHM0244C).
- `bfc check run` runs whatever the config says, because a person may start a check by hand; only the instruction in `bfc prime implement` depends on `check.run: auto` (01M9WYN85MCE8YR6SP987FPZPG).

Other facts an agent needs:

- `bfc check run` is not a Gate: it runs inside an agent, and `guardGates` must not list it.
- Inside Claude Code, `CLAUDECODE` is set. The check turn's `claude` is started without `CLAUDECODE` in its environment, so a nested `claude -p` is not refused as a session inside a session; Claude Code sets it again for the turn's own tools, so `bfc` inside the turn still knows it runs in an agent.
- Today `checkTools` allows `Bash(bfc check:*)`, which would let a check turn start `bfc check run` and so another turn. It is narrowed to the subcommands the plan-check skill uses.
- "Not twice": a pull request counts as needing a check only when `core.CheckRequirement` reports `NeedsCheck` for it (no check of the current `plan.md` and head). After the run's check, or after `bfc check run`, the other path finds nothing to check.
- Assumed: a Paused Task means not every Task is completed, so `bfc prime implement` shows its Task and not the note, and no check is asked for; the pasted prompt already opens no pull request then (ADR 0024).

## Approach

1. Move the selection of pull requests out of `tuiChecker.Pending` (`cmd/bfc/tuicheck.go`) into one helper, `pendingChecks(ctx, env, s, v) ([]int, error)`: the pull requests whose `RequirementProblem` has `NeedsCheck`, each once. `Pending` keeps its own gates (`check.run: auto`, every Task completed) and calls the helper; `bfc check run` calls it without those gates.
2. Add `bfc check run <id> [--json]` beside `check record` and `check find` in `cmd/bfc/check.go` (or its own file `checkrun.go`). It resolves the plan, reads its pull requests through `gh` like `bfc done` (gh missing or logged out is an error, as there), and runs one `checkTurn` per pending pull request, one after another, like `offerChecks` without the question: tool names as progress on stderr, then for each pull request its number, its log path and the last line of the turn's answer. With nothing to check it says so and exits 0. When a turn fails it goes on with the next pull request and exits non-zero at the end, naming each failed one. `--json` prints a list of `{"pr", "log", "result", "error"}`.
3. `newCheckTurn` drops `CLAUDECODE` from the environment it hands the `claude` adapter, and `checkTools` replaces `Bash(bfc check:*)` with `Bash(bfc check record:*)` and `Bash(bfc check find:*)`.
4. In `renderImplementTopic` (`cmd/bfc/primeimplement.go`), the "Every Task … is completed" note gets one more paragraph when the repository's config has `check.run: auto`: once the pull request is open, run `bfc check run <id> --json`, give it a timeout of at least 10 minutes because it waits for the check, report its result to the person, and do not check the pull request yourself. Without the config, or under `manual`, the note stays as it is.
5. `runPrompt` gets one sentence: do not run `bfc check run`; under `check.run: auto` bfc starts the plan check itself after this run. `implementPrompt` does not change.
6. The `implement-task` skill's "After the last Task" points to that note: when `bfc prime implement` asks for the plan check, run it after the pull request as it says.
7. Record the decision as ADR 0031, which adds a third automatic trigger to ADR 0023 decision 6, and update `docs/design.md` and the command list in `README.md`.

This way the end of the pasted flow is decided by the config at the time the agent finishes, not when the prompt was copied, and every check still runs in a fresh session with the restricted tools.

## Affected areas

- `cmd/bfc/check.go` (or new `cmd/bfc/checkrun.go`): the `run` subcommand.
- `cmd/bfc/tuicheck.go`: `pendingChecks` taken out of `tuiChecker.Pending`.
- `cmd/bfc/checkturn.go`: environment without `CLAUDECODE`, narrower `checkTools`.
- `cmd/bfc/primeimplement.go`: the note under `check.run: auto`.
- `cmd/bfc/implement.go`: one sentence in `runPrompt`.
- `.beforecode/skills/implement-task/SKILL.md`: "After the last Task".
- Tests beside each: `checkturn_test.go`, a new `checkrun_test.go`, `primeimplement_test.go`, the prompt tests.
- `docs/adr/0031-pasted-implementation-ends-with-a-plan-check.md`, `docs/design.md`, `README.md`.

## Out of scope

- What the plan check judges and how its result is stored (ADR 0015, `bfc prime check`, the plan-check skill).
- `check.required` and `bfc done`, including its question to run checks.
- The TUI: `v`, the automatic check after `i` and the tasks tab stay as they are, apart from sharing `pendingChecks`.
- A `--pr` option or re-checking a pull request that already has a valid check.
- Starting the check in the background or detached from the agent.
- Writing anything to GitHub (ADR 0015); a check on a schedule or by a daemon (ADR 0008).
- Other harnesses than Claude Code for the check turn.

## Tasks

- T-1: Add `bfc check run <id> [--json]` with the shared `pendingChecks` helper, the check turn's environment without `CLAUDECODE` and the narrowed `checkTools`, with tests against a fake `gh` (`BFC_GH`) and a fake `claude`.
- T-2: Make `bfc prime implement` ask for `bfc check run` under `check.run: auto` once every Task is completed, add the sentence to `runPrompt`, update the `implement-task` skill, with tests.
- T-3: Write ADR 0031 and update `docs/design.md` and `README.md` for `bfc check run` and the third automatic trigger.

## Acceptance criteria

- AC-1: With a plan whose open pull request has no plan check, `bfc check run <id>` starts exactly one check turn for it with `checkPrompt` and `checkTools`, waits for it to end, prints the pull request's number, the log path and the turn's last line, and exits 0.
- AC-2: When every counted pull request of the plan already has a check of the current `plan.md` and head, `bfc check run <id>` starts no turn, prints that no pull request needs a plan check, and exits 0. Likewise for a plan with no open or merged pull request.
- AC-3: `bfc check run <id>` behaves as in AC-1 with `check.run: manual` and with no `check` section in `.beforecode/config.yaml`.
- AC-4: `bfc check run` runs with `CLAUDECODE=1` set (it is not refused as a Gate), and the `claude` process of the check turn gets no `CLAUDECODE` in its environment.
- AC-5: With two pull requests to check where the first turn fails, `bfc check run` still runs the second, then exits non-zero naming the failed pull request and its log.
- AC-6: `bfc check run <id> --json` prints a JSON list with one object per checked pull request carrying `pr`, `log`, `result` and `error`.
- AC-7: With `gh` missing or logged out, `bfc check run` exits non-zero with the same message `bfc done` gives and starts no turn.
- AC-8: `checkTools` contains `Bash(bfc check record:*)` and `Bash(bfc check find:*)` and no longer `Bash(bfc check:*)`, so a check turn cannot start `bfc check run`.
- AC-9: Under `check.run: auto`, with every Task of the plan completed, `bfc prime implement <id>` tells the agent to run `bfc check run <id> --json` after the pull request is open, with a timeout of at least 10 minutes, and not to check the pull request itself.
- AC-10: Under `check.run: manual`, and without a `check` section, `bfc prime implement <id>` with every Task completed does not mention `bfc check run`, and its note is unchanged.
- AC-11: Under `check.run: auto`, with a Task Paused or still open, `bfc prime implement <id>` does not mention `bfc check run`.
- AC-12: `runPrompt` tells the run not to run `bfc check run` because bfc starts the check after the run; `implementPrompt` is unchanged.
- AC-13: The TUI's automatic check after a run (`tuiChecker.Pending`) still returns the same pull requests as before, now through `pendingChecks`; its existing tests pass unchanged.
- AC-14: ADR 0031 records the decisions of this plan and amends ADR 0023 decision 6; `docs/design.md` and `README.md` list `bfc check run`.
