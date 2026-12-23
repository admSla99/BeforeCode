## Context

Issue #301, part of #299. Every session `bfc` starts runs through `claude.Agent.Run` (`internal/agent/claude/claude.go`), which reads the `result` line of Claude Code's stream and keeps only its text. The callers are in `cmd/bfc` (`implementwork.go`, `changereview.go`, `checkturn.go`, `tuigrill.go`, `tuithread.go`, `firstmate.go`) and in `internal/doctor/models.go`.

Measured with Claude Code 2.1.356 on 2026-12-23:

- A `result` line has `modelUsage` and `total_cost_usd`. In a resumed session both are the sum of the whole conversation, not of the turn. `model_usage_since_last_result` holds the turn alone. The First mate, the Grill and a resumed Task all resume, so adding up `total_cost_usd` counts the same tokens again.
- One turn may use several models: a small helper model stands beside the main one in `modelUsage`. `usage` leaves the helper out.
- A failed turn (`is_error: true`) has the same fields. A session that was stopped prints no `result` line, so it reports nothing.
- `costUSD` is at API list prices, also for a subscription.

It comes after #303 (plan bfc-mab5), which removes the model of the shell gate, so there is no role for it.

Assumed, because the issue leaves it open:

- The log is one file per clone, `.git/beforecode/usage.jsonl` in the common git directory, so that the worktrees of a clone share it. It holds no prompt, command or answer.
- A session that reported nothing gets a line too, marked as not reported, and `bfc usage` counts these: a sum that hides them would look complete.
- The model probes of `bfc doctor` are sessions `bfc` starts, so they count, with the role `doctor`.

## Approach

`agent.Event` gets a `Usage`: one entry per model (input, cache read, cache write and output tokens, cost) and the duration of the turn. The Claude adapter fills it on the `Result`, or on the `Error` of a failed turn, from `model_usage_since_last_result`. Without that field it uses `modelUsage` for a new session, and reports nothing for a resumed one, where the numbers would be sums of earlier turns.

The adapter does not see role names (ADR 0044, decision 7), so the log is written in `cmd/bfc`: one function starts an agent Task for a role, a plan and a Task, passes every Event on, and appends the line. It appends before it passes on the `Result`, because some callers stop reading there and the process may end. When the stream ends without a `result`, it appends a line without usage. Each line is one write to a file opened for appending, as in `gate.log`, so that two sessions never mix their lines. A failed write is ignored. `internal/doctor` gets the same recorder as a function from its caller.

The roles are `task`, `pull-request`, `review`, `review-fix`, `plan-check`, `grill`, `write-plan`, `thread`, `firstmate` and `doctor`.

`bfc usage` reads the file, skips lines it cannot read and says how many.

## Affected areas

- `internal/agent/agent.go`, `internal/agent/claude` with its fixtures.
- `cmd/bfc`: new `usage.go`, and each place that starts a session.
- `internal/doctor/models.go`.
- `docs/design.md`, `docs/guide.md`, `CONTEXT.md` (**Usage log**), new `docs/adr/0050-usage-stays-in-the-clone.md`.

## Out of scope

- A cost limit, or a warning about the cost.
- The cost in the Desktop app or the TUI, and `bfc usage` in the First mate's preset.
- Sessions that a developer opens, such as one that got the pasted Implementation prompt.
- The Plans ref: no usage goes there, not in a Handoff either.
- Removing old lines from the log.

## Tasks

- T-1: Add `Usage` to `agent.Event` and fill it in the Claude adapter. Record fixtures of a real new turn, a real resumed turn and a real failed turn. Tests first.
- T-2: Write the usage log from one function that every session of `bfc` starts through, the probes of `bfc doctor` included. Write ADR 0050. Tests first.
  after: T-1
- T-3: Add `bfc usage [<id>] [--json]`, and update `docs/design.md`, `docs/guide.md` and `CONTEXT.md`. Tests first. Do the real run of AC-9 and open the pull request with `Closes #301`.
  after: T-2

## Acceptance criteria

- AC-1: The `Result` of a new session has the input, cache read, cache write and output tokens and the cost of each model that the `result` line names, and the duration of the turn.
- AC-2: The `Result` of a resumed session has the usage of that turn alone. With the fixture of a real resumed turn, the usage is less than the session's `total_cost_usd`. When the line has no usage of the turn alone, a resumed session has no usage.
- AC-3: The `Error` of a turn that failed with a `result` line has the usage of that line.
- AC-4: For each role of the Approach, a session with the fake Claude Code appends exactly one line to `.git/beforecode/usage.jsonl` with the time, the role, the Short ID, the Task where there is one, the duration and the usage per model. A session in a worktree writes to the same file as one in the checkout.
- AC-5: A session that is stopped, or whose Claude Code exits without a `result` line, appends one line marked as not reported.
- AC-6: No line has a prompt, a command, an answer or an email address, and the Plans ref does not change.
- AC-7: When the log cannot be written, every role ends as it does today, with the same output and exit status. When the log cannot be read, only `bfc usage` reports it.
- AC-8: `bfc usage` prints the sessions, the tokens and the cost per plan and per role; sessions without a plan have a row of their own. `bfc usage <id>` prints them per role for one plan. Both name the number of sessions that reported nothing and of lines they could not read, and say that the cost is at API list prices. `--json` prints the same sums and, with `<id>`, each session.
- AC-9: In a test repository, a real run of a plan with one Task records at least a Task and a review session, and the sum of `bfc usage` equals the sum of what Claude Code reported for them. The numbers stand in the pull request.
