## Context

Issue #294. The Desktop app reads a plan with `bfc show --json` (`Service.Plan` in `desktop/internal/service/service.go`) and shows only its lifecycle state. What tells the rest is spread over these places:

- The Tasks and their Handoffs, open Questions, Change reviews, Findings and merges are already read by `bfc show` (`cmd/bfc/show.go`). `core.BlockedTasks` gives the Blocked Tasks. `showMerges` reads the pull requests through `gh` and returns nothing when `gh` fails.
- What the runner does is in this clone only, in `.git/beforecode/run/` (`cmd/bfc/runstate.go`): the lock, the queue and `<Short ID>/state.json` with `state`, `message` and `at`. `bfc run status --json` prints it (`runnerPlans` in `cmd/bfc/run.go`), and the app does not call it.

Constraints: the app reads plans only through `bfc … --json`, and what it lacks is added to the CLI first (ADR 0027, decision 4). Gates stay as they are (ADR 0011, 0033). The runner's files never go into the Plans ref (ADR 0037). The state derived from Events does not change; the phase is derived too and never stored.

`state.json` can be older than the Tasks: a person may complete a Task by hand after the runner ended. It can also say `running` when the runner died.

Assumed, not yet grilled:

- The name is **Plan phase**.
- The strip offers a command to copy, not a button that runs it.
- What waits for a person waits for the plan's author.
- The app looks at the runner every 5 seconds, and only while the window is focused.

## Approach

**One rule in `internal/core`.** `core.PhaseOf` takes what `bfc show` has read, plus what the runner does, and returns the phase: a name, a one-line message, the people it waits for (none while something works) and a command, or "". It reads nothing itself, so a table test covers it. It returns no phase for a plan that is not approved or in progress. The first row that matches wins, so a decision a person owes comes before work that goes on beside it:

| Name | When | Waits for | Command |
| --- | --- | --- | --- |
| `asking` | a Task is Blocked by an open Question | author | none; the message names the Task and quotes the Question's first line |
| `findings` | the newest plan check has a Finding that is not acknowledged | author | none; the message names the pull request and the number of Findings |
| `merged` | every counted pull request is merged | author | `bfc done <id>` |
| `working` | the runner is alive and works on the plan or has it in its queue and a Task is not completed, or someone else holds a Task | nobody | none; the message names the Tasks and their holders |
| `reviewing` | the runner is alive and works on the plan or has it in its queue, and every Task is completed | nobody | none; the message says the Change review or the pull request is under way |
| `review-blocked` | the newest Change review has a blocking Review finding | author | `bfc review <id>` |
| `merge` | every Task is completed and a pull request is open | author | none; the message names the pull request |
| `stopped` | the runner stopped, failed or died on the plan, or a Task is Paused | author | `bfc run <id> --background` |
| `no-pull-request` | every Task is completed and no pull request exists | author | `bfc run <id> --background` |
| `ready` | a Task is open and nothing works on the plan | author | `bfc run <id> --background` |

Details:

- The runner's own message is used in `stopped` only when no Event of a Task is newer than `at`; else the phase comes from the Tasks alone. A run that ended `finished`, `asking`, `blocked` or `idle` never gives `stopped` by itself. The message of an `idle` run, such as a merge that waits for a checkout, is added to that of `ready` and `no-pull-request` under the same rule.
- A dead runner is a `state.json` that says `running`, or a Claim the runner made, without a live lock. The message says the run was interrupted.
- When `gh` cannot be read, every Task is completed and no row above `no-pull-request` matches, the phase is `merge` with a message that says the pull request could not be read. It never claims that none exists.

**The CLI.** `bfc show --json` gets `phase`: `{"name", "message", "waits_on": [Person], "command"}`, left out when there is none. `bfc show` prints `Phase:` in the header. In a clone that did not run the plan there is no runner state, and the phase comes from the plan and its pull requests.

**The app.** `PlanDetail` decodes `phase`. A new `PhaseStrip.svelte` under the header of `PlanView.svelte` shows the message, "Waits for you" when the viewer is among `waits_on`, else "Waits for <name>", and the command with a Copy button. It is marked by text as well as by colour. A `bfc` without `phase` shows no strip.

**Keeping it current.** A loop beside the sync loop of the service runs `bfc run status --json` every 5 seconds while the window is focused and an approved or in-progress plan is open. When the plan's entry or `runner.alive` changed since the last read, it sends an event and the window reloads the plan. `bfc show` starts `gh`, so it runs only on such a change, not on the timer.

Rejected: working out the phase in the frontend. The rules would live twice, and agents, the TUI and the First mate could not use them.

## Affected areas

- `internal/core`: a new `phase.go` and its test.
- `cmd/bfc/show.go`, with the runner's state read as in `cmd/bfc/run.go`, and their tests.
- `desktop/internal/service`: `PlanDetail`, the new loop and its event, tests, and `testdata/fakebfc` in `desktop/internal/bfccli`; `desktop/main.go` registers the event.
- `desktop/frontend/src`: `lib/PhaseStrip.svelte` with its test, `lib/PlanView.svelte`, `App.svelte`.
- `CONTEXT.md` (Plan phase), `docs/design.md` (`bfc show --json`) and `desktop/README.md`.

## Out of scope

- Starting, stopping or retrying a run from the app.
- The list of Tasks and Handoffs and the count of completed Tasks (plan `bfc-h8x2`).
- Reloading on writes to the Plans ref by other processes (plan `bfc-n5et`), and notifications (plan `bfc-x2yd`).
- The phase in `bfc list`, the Inbox and the TUI.
- Changes to what the runner writes, to the lifecycle states or to the data format.

## Tasks

- T-1: Add `core.PhaseOf` with a table test that has a case for every row, for the order of the rows and for each detail above, and add Plan phase to `CONTEXT.md`.
- T-2: Give `bfc show --json` the `phase` field and `bfc show` the `Phase:` line, reading the runner's lock, queue and state of this clone, with tests in `cmd/bfc`, and document the field in `docs/design.md`.
- T-3: Decode `phase` in the Desktop service and show it with `PhaseStrip.svelte` under the plan header, with Go and vitest tests, and describe it in `desktop/README.md`.
- T-4: Add the loop that reads `bfc run status --json` and reloads the open plan when its run changed, with tests against the fake `bfc`, and describe it in `desktop/README.md`.

## Acceptance criteria

- AC-1: `bfc show --json` of an approved or in-progress plan has `phase` with a name from the table, a message, `waits_on` and `command`; a plan in any other state has no `phase`. `bfc show` prints the message in its header.
- AC-2: While a Blocked Task waits for an answer, the phase is `asking`, names the Task and waits for the author, also when the runner works another Task.
- AC-3: With every Task completed, no pull request and no live runner, the phase is `no-pull-request` and the command is `bfc run <id> --background`. When `gh` cannot be read, the message says so and does not claim that no pull request exists.
- AC-4: A run that stopped or failed gives `stopped` with the runner's message. Once a later Event completes the Task it stopped on, the old message is no longer shown. A run whose runner died gives `stopped` and says it was interrupted.
- AC-5: With every Task completed, an open pull request gives `merge` and names it, and a merged one gives `merged`. A Finding that is not acknowledged gives `findings` before either.
- AC-6: In a clone without the runner's files, `bfc show` still gives the phase from the plan and its pull requests, without an error.
- AC-7: The Desktop app shows the message in a strip under the plan header, with "Waits for you" when the viewer is in `waits_on` and the name otherwise, and Copy puts the command on the clipboard. Without `phase` there is no strip.
- AC-8: With the plan open and the window focused, a change of its run shows in the strip within 10 seconds, without a sync and without a click.
- AC-9: While the window is not focused, no plan is open, or the open plan is neither approved nor in progress, the app does not run `bfc run status`. While nothing changes, the loop does not run `bfc show`.
