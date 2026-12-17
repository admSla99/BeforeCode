# ADR 0020: Start implementing a plan from the TUI: a ready-to-paste prompt, or a background run of `claude -p`

Date: 2026-11-30. Status: accepted; the pull request part of decision 2 is superseded and decision 3 extended by ADR 0021 (the non-interactive run opens the pull request with `gh`); decision 4 is superseded by ADR 0025 (the agent runs `bfc start` on a plan that is not the Current plan). Decided by the maintainer in plan bfc-k11a. Amended by [ADR 0037](0037-the-runner.md) on 2026-12-17: `i` starts a background runner that outlives the TUI, which this ADR rejected for `i`.

## Context

A plan with an Intent, a `plan.md` and Tasks did not lead to an agent that implements it: the person opened Claude Code and had to phrase the request themselves, and hope the agent ran `bfc prime implement`, claimed a Task and handed it off. The `Build` screen of `docs/design.md` (a harness picker, agents in worktrees, live output) belongs to phase 4. Something smaller was needed now.

## Decision

1. **Two actions on the tasks tab of the plan detail.** `p` copies the **Implementation prompt** to the clipboard (OSC 52, `tea.SetClipboard`, which works in Windows Terminal, iTerm2 and over SSH without a native clipboard library). `i` shows a confirmation with the whole command line and the log path, and Enter starts a **non-interactive run**: the same prompt through `claude -p`, through the agent adapter that the TUI Grill uses (ADR 0012), with the configured `claude.command`, in the repository root.
2. **The prompt points to Prime.** It names the plan by its Short ID and tells the agent to run `bfc prime implement <id>` and follow it, to work every open or Paused Task one at a time (Claim before the work, Handoff and `bfc push` after each), to record departures from `plan.md` and missing decisions with `bfc ask` to the plan author, to stop at the first Task it hands off without `--done`, and to leave the Gates and the pull request to people. It repeats nothing of the `implement-task` skill, so the binary's instructions stay in one place. One Go function (`implementPrompt` in `cmd/bfc`) builds it for both actions.
3. **Permissions.** A headless run cannot ask for permission. It gets `--permission-mode acceptEdits`, so edits pass (the `PreToolUse` hook still checks them, ADR 0011), and `--allowedTools 'Bash(bfc:*)' 'Bash(git:*)'`. The repository's own commands (build, tests, lint) come from the permissions in its `.claude/settings.json`, which the team controls. The confirmation shows the whole command before anything starts.
4. **The Current plan only** (superseded by ADR 0025). Both actions are offered only when `core.CheckImplement` allows them: a person (not inside an agent), a plan that is `approved` or `in-progress`, with an open or Paused Task, and the Current plan of the clone. When only the Current plan is missing, the tasks tab says `run bfc start <id> first`. `bfc` never switches the branch for the person, and the prompt never tells the agent to (ADR 0009).
5. **In the background, with a log.** The app, not the detail screen, owns the run, so the TUI stays usable and leaving the detail does not stop it; one run goes at a time. The detail of the plan shows "Implementing: running since …", then the last line of the agent's result (its final word) or the first line of the error, and reloads to show the Claims and Handoffs the run made. Every Event of the run is written as a JSON line to `.git/beforecode/implement/<plan ULID>-<ULID>.log`, a disposable local file like the Grill's session; `bfc` itself writes nothing of the run to the working tree or the Plans ref. Quitting during a run asks first; confirming stops the `claude` process, and `bfc` quits only once the run has ended, as the Grill does, so the process never outlives `bfc`; `ctrl+c` while it stops quits at once.

## Considered options

- **`--dangerously-skip-permissions`.** Rejected: an agent that may run any command, started from one key in a TUI, is too much for a default. The confirmation would have to warn every time.
- **A configurable allow list in `.beforecode/config.yaml`.** Not now: the repository's `.claude/settings.json` already says which commands Claude Code may run there, and it is the place a team looks.
- **Offer the prompt for any approved plan and let the agent run `bfc start`.** Rejected: `bfc start` switches the branch, which only the person decides (ADR 0009).
- **One Task per run**, as the `implement-task` skill does by default. Rejected: the person asked for the plan to be implemented; a run stops at a Paused Task anyway.
- **Run in the terminal through `tea.ExecProcess`.** Rejected: the TUI would be gone for the whole run, and `claude -p` prints nothing until its turn ends.
- **A detached process that outlives the TUI.** Rejected: nobody would see its end; the log and the Plans ref would be the only trace, and stopping it would need a process manager.

## Consequences

- The run's progress is in the log, not on the screen; a live view, several agents and a harness picker stay with the `Build` screen of phase 4.
- A run that hits a command the repository does not allow stops on a permission error, which it reports as its result or error; the team adds the command to `.claude/settings.json`.
- The confirmation says so before the run: it names the repository's `.claude/settings.json` by its full path and marks it `(not found)` when it is missing (plan bfc-rw5r). It does not read the permissions, and Claude Code also applies the user's and the local settings, so a user hook that rewrites a command (as `rtk` rewrites `git add`) can still be refused.
- There is no CLI command for the prompt or the run yet. `implementPrompt` is the place a later `bfc implement` would reuse.
