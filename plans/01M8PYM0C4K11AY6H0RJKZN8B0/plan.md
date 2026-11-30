## Context

The tasks tab of the plan detail (`internal/tui/detail.go`, `DocTasks`) lists the Tasks of `plan.md` with their state and Handoffs, but nothing in `bfc` starts an agent on them. The person has to open Claude Code and phrase the request themselves. This plan adds two actions to the tasks tab: copy a ready-to-paste implementation prompt, and run that prompt non-interactively through `claude -p`.

What exists and is reused:

- `bfc prime implement [id] [T-n]` and the `implement-task` skill (`.beforecode/skills/implement-task/SKILL.md`) already describe the work: Current plan, `bfc pull`, Claim, tests first, checks, commit and push, Handoff, `bfc push`. The prompt points the agent there and does not repeat the skill. Their behaviour does not change.
- `internal/agent` (the `Agent` interface) and `internal/agent/claude` already run `claude -p --output-format stream-json` for the TUI Grill (`cmd/bfc/tuigrill.go`, ADR 0012). The command comes from `claude.command` in `.beforecode/config.yaml` (`cfg.Command()`, default `claude`).
- `checkPerson` (`cmd/bfc/agent.go`) tells a person from an agent; `tuiPlans.Detail` already leaves the Gates out inside an agent. `currentPlan` (`cmd/bfc/current.go`) resolves the Current plan.
- Bubble Tea v2 has `tea.SetClipboard` (OSC 52), which works in Windows Terminal, iTerm2 and over SSH without a native clipboard library.

Decisions from the author (Questions recorded on the plan):

- **Permissions.** The non-interactive run passes `--permission-mode acceptEdits` and `--allowedTools` with `Bash(bfc:*)` and `Bash(git:*)`. Other commands (the repository's build, test and lint) come from the permissions in the repository's own `.claude/settings.json`. The confirmation shows the whole command line before it starts.
- **Current plan only.** Both actions are offered only when the plan is the Current plan of this clone (bound with `bfc start`, or `bfc use`). For another plan the tasks tab says to run `bfc start <id>` first. `bfc` never switches the branch, and the prompt never tells the agent to.
- **All open Tasks, one at a time.** One prompt asks the agent to work every open or Paused Task in turn, each from Claim to Handoff and `bfc push`, and to stop at the first Task it hands off without `--done` (Paused) or when none is left.
- **Background run with a status and a log.** The TUI stays usable while the run goes on. The detail shows that it runs and, at the end, its result: the agent's last text, or the error. The whole output goes to a log file in the clone's git directory. Quitting the TUI during a run asks for confirmation and then stops the run.

Assumed (not asked):

- Availability: the plan is `approved` or `in-progress`, has at least one Task that is open or Paused, is the Current plan, and `bfc` runs as a person (not inside an agent). The rule lives in `core` as a pure function, the way the `core.Check*` rules do.
- No pull request from the run: in a headless run nobody can say yes, so the prompt says not to open a pull request after the last Task and to say in the final text that every Task is done.
- One run at a time per TUI. While a run is going, `i` is not offered again.
- No new CLI command. The prompt text comes from one Go function in `cmd/bfc`, covered by a test, so a later `bfc implement` can reuse it.

## Approach

1. **The rule in `core`.** `core.CheckImplement(...)` takes the plan's state, its Tasks, whether it is the Current plan and whether an agent runs `bfc`, and returns nil when the plan may be implemented now, otherwise an error that says why (not approved, no open Task, not the Current plan, for people only). The adapter calls it; the screen only reads the result.
2. **The prompt.** `implementPrompt(shortID string) string` in `cmd/bfc/implement.go` builds one prompt. It names the plan by its Short ID and tells the agent to: run `bfc prime implement <id>` and follow it; work every open or Paused Task one at a time, Claim before the work, Handoff and `bfc push` after each; record a departure from `plan.md` or a missing decision with `bfc ask` to the plan author; stop at a Paused Task; leave the Gates and the pull request to people.
3. **The adapter.** The TUI gets the prompt and the run through a small interface beside `Grill` in `tui.Options` (or new methods on `Plans`; the implementer picks whichever keeps the fake small). `PlanDetail` gets an implement offer: whether the actions are offered, the reason when not (`run bfc start <id> first`), and the command line the confirmation shows. `tuiPlans.Detail` fills it with `core.CheckImplement` and `currentPlan`.
4. **The run.** `agent.Task` gets a `PermissionMode` field; the Claude adapter passes it as `--permission-mode`. `cmd/bfc` starts the Claude adapter with the prompt, `AllowedTools` `Bash(bfc:*)` and `Bash(git:*)`, `PermissionMode` `acceptEdits` and the repository root as `Dir`. It writes each Event as a line to `<git dir>/beforecode/implement/<plan ULID>-<ULID>.log` and sends the TUI the start, the last text and the end (or the error), not the stream.
5. **The screen.** On the tasks tab: `p` copies the prompt with `tea.SetClipboard` and shows `implementation prompt copied`; `i` opens a confirmation that shows the command line and the log path, Enter starts and Esc cancels. While the run goes, the tasks tab shows that it is running and the help line drops `i`; at the end it shows the last line of the result or the error, and the detail reloads so the new Claims and Handoffs appear. The run belongs to `tui.App`, not to the detail screen, so leaving the detail does not stop it. `q` during a run asks whether to stop it and quit. Keys go in `keys.go`; the view fits 80x24.
6. **Docs.** ADR 0020 records the non-interactive run: why `acceptEdits` and a short allow list instead of skipping permissions, why only the Current plan, why in the background with a log. `docs/design.md` (TUI screens, Agents and the Current plan) and `CONTEXT.md` (Implementation prompt) are updated.

This reuses the Grill's path to Claude Code instead of a second way of starting it, and keeps `core` free of I/O and of the harness.

## Affected areas

- `internal/core`: `CheckImplement` and its tests.
- `internal/agent/agent.go`: `Task.PermissionMode`. `internal/agent/claude/claude.go`: `--permission-mode` in the arguments, tests.
- `cmd/bfc/implement.go` (new): `implementPrompt`, the run and its log. `cmd/bfc/tui.go`: the adapter fills the implement offer and wires the run.
- `internal/tui`: `plans.go` (types, interface), `detail.go` (tasks tab: offer, confirmation, status), `app.go` (owns the run, quit confirmation), `keys.go`, tests and golden files in `testdata/`.
- `docs/adr/0020-implement-from-the-tui.md` (new), `docs/design.md`, `CONTEXT.md`.

## Out of scope

- Harnesses other than Claude Code.
- Several agents in parallel, scheduling, or a live view of the run's output in the TUI (only start, running, end and the log file).
- Switching the branch: `bfc start` stays the person's explicit step.
- Changes to `bfc prime implement`, the `implement-task` skill, Claims or Handoffs.
- A new CLI command such as `bfc implement`.
- A configurable list of allowed tools in `.beforecode/config.yaml`.
- Opening the pull request from the run.

## Tasks

- T-1: Add `core.CheckImplement` with table tests for every state, Tasks open, Paused, claimed or completed, Current plan or not, person or agent. Add `PermissionMode` to `agent.Task` and pass it as `--permission-mode` in the Claude adapter, with a test of the arguments.
- T-2: Write `implementPrompt` in `cmd/bfc/implement.go` with a test of its content, and the non-interactive run: start Claude Code through the agent adapter with the prompt, `acceptEdits` and the allow list in the repository root, write the log file, report start, last text and end. Test the run with a fake `claude.command` script against a temporary repository, the way the Grill tests do.
- T-3: Extend `tui.PlanDetail` and the adapter interface, fill them in `tuiPlans.Detail`, and build the tasks tab actions: `p` copies the prompt, `i` opens the confirmation with the command line, the running status, the result and the reload at the end, `q` asks during a run. teatest tests with the fake adapter and golden files for the tasks tab with the offer, with the `bfc start` hint, the confirmation and the finished run.
- T-4: Write ADR 0020 and update `docs/design.md` and `CONTEXT.md`.

## Acceptance criteria

- AC-1: On the Current plan in state `approved` or `in-progress` with at least one open or Paused Task, the tasks tab's help line shows `p` (copy prompt) and `i` (implement) when `bfc` runs as a person.
- AC-2: Neither key is shown nor accepted when the plan is in any other state, has no open or Paused Task, or `bfc` runs inside an agent (`CLAUDECODE` set). When only the Current plan is missing, the tasks tab shows `run bfc start <id> first`.
- AC-3: Pressing `p` puts the implementation prompt on the clipboard through OSC 52 and shows `implementation prompt copied`.
- AC-4: The prompt names the plan by its Short ID and tells the agent to run `bfc prime implement <id>` and follow it, to work every open or Paused Task one at a time with a Claim before and a Handoff and `bfc push` after each, to record departures and missing decisions with `bfc ask` to the plan author, to stop at a Paused Task, and not to take a Gate or open a pull request.
- AC-5: Pasting the prompt into a fresh Claude Code session in the repository, on the Current plan, leads the agent to claim a Task of that plan without any other words from the person (checked by hand on a sample plan and recorded in the pull request).
- AC-6: Pressing `i` shows a confirmation with the whole command line, including `-p`, `--permission-mode acceptEdits` and `--allowedTools` with `Bash(bfc:*)` and `Bash(git:*)`, and the log path. Esc starts nothing; Enter starts the run in the repository root with the configured `claude.command`.
- AC-7: While the run goes, the TUI stays usable, the tasks tab shows that it is running and `i` is not offered. At the end it shows the last line of the agent's result, or the error, and the detail reloads and shows the Claims and Handoffs the run made.
- AC-8: Every Event of the run is written to `<git dir>/beforecode/implement/<plan ULID>-<ULID>.log`, and `bfc` itself writes nothing of the run to the working tree or the Plans ref.
- AC-9: Pressing `q` during a run asks for confirmation; confirming stops the `claude` process and quits, cancelling keeps the run going.
- AC-10: `go build ./...`, `go test ./...` (the TUI tests with `-race`) and `golangci-lint run` pass, and every changed view fits 80x24.
- AC-11: ADR 0020 records the permissions, the Current plan rule and the background run with its log; `docs/design.md` and `CONTEXT.md` describe the two actions.
