## Context

Issue #294. The maintainer wants the work visible on its own, in a pane on the right that can be hidden, not as a line inside one plan. It follows the Tasks panel of Infinitary (MIT, `src/panels/now/` of `infinitary-labs/infinitary-apps`): one rule derives the group of each row, a review is a row of its own, and work nobody has started is a folded Backlog.

The Desktop app shows either the Inbox, the plan list and the conversation, or one plan (`App.svelte`, `PlanView.svelte`). What tells how the work goes is spread over these places:

- `bfc list --json` has the Tasks with state and holder, but not what a Task waits for or since when. `bfc show` reads the Handoffs, open Questions, Change reviews, Findings and merges of one plan. `core.BlockedTasks` gives the Blocked Tasks.
- What the runner does is in this clone only, in `.git/beforecode/run/` (`cmd/bfc/runstate.go`): the lock, the queue and `<Short ID>/state.json` with `state`, `message` and `at`. `bfc run status --json` prints it, and the app does not call it.
- Pull requests are read through `gh`, which uses the network.

Constraints: the app reads plans only through `bfc … --json`, and what it lacks is added to the CLI first (ADR 0027, decision 4). Gates stay as they are (ADR 0011, 0033). The runner's files never go into the Plans ref (ADR 0037). The lifecycle state derived from Events does not change; what is added here is derived too and never stored.

`state.json` can be older than the Tasks: a person may complete a Task by hand after the runner ended. It can also say `running` when the runner died. The app's window starts at 1100 pixels, and an open plan already has two side columns of 240 and 340 pixels.

Assumed, not yet grilled:

- The names are **Plan phase** and **Tasks pane**.
- The pane groups plans and lists the Tasks inside each, instead of one flat list of Tasks.
- A Task says in words which Tasks it waits for; no lines are drawn between them.
- The pane offers a command to copy, not a button that runs it.
- What waits for a person waits for the plan's author.
- The pane is open the first time, and Done holds the plans finished in the last 7 days.
- A draft and a plan in review stay in Backlog also when they wait for the viewer: the Inbox asks for that Gate.

## Approach

**One rule in `internal/core`.** `core.PhaseOf` takes what is known of a plan, plus what the runner does, and returns the Plan phase: a name, a one-line message, the people it waits for (none while something works) and a command, or "". It reads nothing itself, so a table test covers it. It returns no phase for a plan that is not approved or in progress. The first row that matches wins, so a decision a person owes comes before work that goes on beside it:

| Name | When | Waits for | Command |
| --- | --- | --- | --- |
| `asking` | a Task is Blocked by an open Question | author | none; the message names the Task and quotes the Question's first line |
| `findings` | the newest plan check has a Finding that is not acknowledged | author | none; the message names the pull request and the number of Findings |
| `merged` | every counted pull request is merged | author | `bfc done <id>` |
| `working` | the runner is alive and works on the plan and a Task is not completed, or someone else holds a Task | nobody | none; the message names the Tasks and their holders |
| `reviewing` | the runner is alive and works on the plan, and every Task is completed | nobody | none; the message says whether the Change review or the pull request is under way |
| `queued` | the runner is alive and has the plan in its queue | nobody | none; the message says the runner takes it up next |
| `review-blocked` | the newest Change review has a blocking Review finding | author | `bfc review <id>` |
| `merge` | every Task is completed and a pull request is open | author | none; the message names the pull request |
| `stopped` | the runner stopped, failed or died on the plan, or a Task is Paused | author | `bfc run <id> --background` |
| `no-pull-request` | every Task is completed and no pull request exists | author | `bfc run <id> --background` |
| `ready` | a Task is open and nothing works on the plan | author | `bfc run <id> --background` |

Details:

- The runner's own message is used in `stopped` only when no Event of a Task is newer than `at`; else the phase comes from the Tasks alone. A run that ended `finished`, `asking`, `blocked` or `idle` never gives `stopped` by itself. The message of an `idle` run, such as a merge that waits for a checkout, is added to that of `ready` and `no-pull-request` under the same rule.
- A dead runner is a `state.json` that says `running`, or a Claim the runner made, without a live lock. The message says the run was interrupted.
- When `gh` cannot be read, every Task is completed and no row above `no-pull-request` matches, the phase is `merge` with a message that says the pull request could not be read. It never claims that none exists.

**The CLI.** A new command `bfc work [--json]` prints every plan that is not closed or invalid, a done one only for 7 days, newest activity first. Each has its state, its phase when it has one, and its Tasks with state, holder, agent, `since` (the Event that gave the Task its state) and `waits_for` (the Tasks of its `after:` rule that are not completed). A plan also has `steps`, the work after its last Task: `change-review` once one runs or has run, with the round and the verdict of the newest, and `pull-request` once a session opens it or it exists, with its number. Each step is `working`, `passed`, `blocked`, `open` or `merged`. A step that has not begun is not listed, so a plan with rigor `quick` has no `change-review`. To tell the two steps apart, the runner writes an optional `step` into `state.json` when it begins one; a `state.json` without it gives `reviewing` without a working step. It asks `gh` only for plans whose Tasks are all completed. `--local` leaves `gh` out and reads only this clone. In a clone that did not run a plan there is no runner state, and the phase comes from the plan and its pull requests.

**The pane.** `TasksPane.svelte` sits at the right edge of the window beside every view, also beside an open plan. It has these groups, and an empty one is left out:

1. **Waits for you**: the phase waits for the viewer.
2. **Working**: `working` and `reviewing`.
3. **Queued**: `queued`, which starts without anyone.
4. **Waits for others**: the phase waits for someone else, with that person's name.
5. **Backlog**, folded: drafts, plans in review, and approved plans whose phase is `ready`, that is, nobody has started them. Each says its state in words.
6. **Done · 7 days**, folded.

An approved plan that is `ready` is in Backlog only; an in-progress one that is `ready` has stalled and waits for its author. A folded group shows its count.

A plan is one row with its Short ID, title and completed Tasks of all. Under it are the phase's message and, when there is one, the command with a Copy button. Its Tasks, and under them its steps ("Change review · round 2", "Pull request #293"), are unfolded in Working and folded elsewhere; a click on the count folds and unfolds them. A Task shows its state, its holder and for how long, or "Waits for T-2". A click on the plan opens it. Groups and states are told by text as well as by colour.

**Hiding it.** Hide in the pane's header leaves a narrow rail with the number of plans that wait for the viewer and of those worked on; a click on it opens the pane. The choice is kept in the app's `settings.json`. Below 1400 pixels with a plan open, the pane would squeeze the document: there it starts as the rail, opens over the content, closes with Escape, and that does not change the kept choice.

**Keeping it current.** A loop beside the sync loop of the service runs `bfc work --json --local` every 5 seconds while the window is focused and a repository is open. When the answer differs from the last one, it runs `bfc work --json` and sends the result to the window. The full command also runs when the repository opens, after a sync that brought changes, after the app's own writes, and once a minute while a plan waits for its merge, because a merge on GitHub changes nothing in the clone. The loop runs while the pane is hidden too, since the rail shows numbers.

Rejected: working out the phase in the frontend, because agents and the TUI could not use it; a line inside the open plan, because the developer sees it only after opening the right plan; and extending `bfc run status`, which knows only the plans this clone's runner has had.

## Affected areas

- `internal/core`: a new `phase.go` and its test.
- `cmd/bfc`: a new `work.go` with its test, registered in `root.go`, which reads the runner's state as `run.go` does; `runstate.go` and `implementwork.go` for `step`.
- `desktop/internal/service`: a new `work.go` with the loop and its event, the kept choice in `settings`, tests, and `testdata/fakebfc` in `desktop/internal/bfccli`; `desktop/main.go` registers the event.
- `desktop/frontend/src`: `lib/TasksPane.svelte` with its test, and `App.svelte`, which places it beside every view.
- `CONTEXT.md` (Plan phase, Tasks pane), `docs/design.md` (`bfc work`) and `desktop/README.md`.

## Out of scope

- Starting, stopping or retrying a run, and claiming a Task, from the app.
- The Handoffs of a Task (plan `bfc-h8x2`).
- Reloading the Inbox and the open plan on writes by other processes (plan `bfc-n5et`), and notifications (plan `bfc-x2yd`).
- Submitting and approving from the pane: the Inbox and the open plan do that.
- Sessions outside the runner, such as a Grill, a plan check or a Change review run by hand (#296).
- Lines between Tasks, search, sorting and a full-window view of the pane.
- Changes to the TUI, to what the runner writes besides `step`, to the lifecycle states or to the data format.

## Tasks

- T-1: Add `core.PhaseOf` with a table test that has a case for every row, for the order of the rows and for each detail above, and add Plan phase to `CONTEXT.md`.
- T-2: Let the runner write `step`, and add `bfc work [--json] [--local]` with phases, Tasks and steps, reading the runner's lock, queue and state of this clone, with tests in `cmd/bfc`, and document it in `docs/design.md`.
- T-3: Add `TasksPane.svelte` beside every view, with its groups, the rail and the kept choice, fed by `bfc work --json` when the app reloads, with Go and vitest tests, and add Tasks pane to `CONTEXT.md` and `desktop/README.md`.
- T-4: Add the loop that runs `bfc work --json --local` and refreshes the pane when the answer changed, with tests against the fake `bfc`, and describe it in `desktop/README.md`.

## Acceptance criteria

- AC-1: `bfc work --json` lists every draft, in-review, approved and in-progress plan and the plans done in the last 7 days, and no closed or invalid one. Exactly the approved and in-progress ones have a phase, with a name from the table, a message, `waits_on` and `command`. `bfc work` prints the same as text.
- AC-2: Each Task has its state, `since`, its holder and agent when it has them, and `waits_for` with exactly the Tasks it depends on that are not completed.
- AC-3: While a Blocked Task waits for an answer, the phase is `asking`, names the Task and waits for the author, also when the runner works another Task.
- AC-4: With every Task completed, no pull request and no live runner, the phase is `no-pull-request` and the command is `bfc run <id> --background`. When `gh` cannot be read, the message says so and does not claim that no pull request exists.
- AC-5: A run that stopped or failed gives `stopped` with the runner's message. Once a later Event completes the Task it stopped on, the old message is no longer shown. A run whose runner died gives `stopped` and says it was interrupted.
- AC-6: With every Task completed, an open pull request gives `merge` and names it, and a merged one gives `merged`. A Finding that is not acknowledged gives `findings` before either.
- AC-7: In a clone without the runner's files, `bfc work` gives the phases without an error. `bfc work --local` starts no `gh`.
- AC-8: The Tasks pane is at the right edge beside the Inbox, the plan list, the conversation and an open plan, and each plan is in the group the Approach names. A click on a plan opens it, and Copy puts its command on the clipboard.
- AC-9: Hide leaves the rail with the two numbers, and a click on the rail opens the pane. After a restart the app keeps the last choice. Below 1400 pixels with a plan open, the pane opens over the content and Escape closes it.
- AC-10: With the window focused, a claim, a Handoff or the end of a run in the clone shows in the pane within 10 seconds, without a sync and without a click.
- AC-11: While the window is not focused or no repository is open, the loop runs no `bfc`. While nothing changes, it runs only the `--local` form, and the full form at most once a minute while a plan waits for its merge.
- AC-12: The pane offers no action that writes to a plan or starts a run.
- AC-13: Backlog holds the drafts, the plans in review and the approved plans nobody has started, is folded when the app starts and shows its count. An approved plan in the runner's queue is in Queued, and moves to Working when its first Task is claimed.
- AC-14: While the runner's Change review runs, `bfc work --json` gives the plan the step `change-review` as `working`, and the pane shows it as a row under the plan's Tasks in Working. After it, the row says passed or blocked. The same holds for `pull-request`, which shows its number once it exists. Steps do not count in the number of completed Tasks.
- AC-15: A plan whose Tasks ran without a Change review shows no Change review row, and a `state.json` without `step` causes no error.
