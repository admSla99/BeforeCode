## Context

A plan check stores its result in the plans ref. Each `not-met` criterion or out-of-scope change of the newest check of a pull request is a Finding (`core.PullRequestChecks`, `core.Findings`). A Finding waits in the plan author's Inbox (`core.WaitingOn`) until a newer check of that pull request is clean or the check has an Acknowledgement. An Acknowledgement is a Message by a person with `ref: checks/<ULID>` (ADR 0013 section 7). Today only the CLI writes it: `bfc acknowledge <check-ULID> -m <reason>` (`cmd/bfc/acknowledge.go`), which finds the plan by the check's ULID (`findCheck`) and writes the Message with `writeMessage`. Like the Gates it refuses inside an agent (`gateCommands` in `cmd/bfc/agent.go`, ADR 0011).

In the TUI, the Inbox (`internal/tui/inbox.go`) shows Finding lines under "Ready for you", but its only keys are up/down, `enter` (open the plan), `c` (claim), `x` and `tab`. The plan detail (`internal/tui/detail.go`) has the tabs `plan.md`, `intent.md`, `tasks` and `discussion` and shows no plan checks. Prime (`cmd/bfc/prime.go`) tells the agent to send the user to `bfc acknowledge <check> -m <reason>`.

Decisions from the Grill:

- Only the plan author may acknowledge in the TUI. This is the person the Finding waits on.
- The action is in the Inbox and in the plan detail. The plan detail gets a view of the plan's checks for this.

Assumed:

- `bfc acknowledge` in the CLI keeps its current rules. The plan-author rule applies to the TUI action only.
- The reason is required and is one line, like the reason of `r` (request changes). An empty reason cancels. Longer reasons still go through the CLI.
- The key is `K` ("acknowledge") on both screens. `k` is up, `a` is approve and `A` is ask ai.
- One Acknowledgement covers the whole check. When the selected Finding's check has more Findings, the confirmation line says so, and all of them leave the Inbox together.

## Approach

1. **Rule in `core`.** Add `core.CheckAcknowledge(st Status, actor Person, c PullRequestCheck) error`. It returns nil only when the plan is writable (`CheckWritable`), the actor is the plan author, and the check has Findings or unverified criteria and no Acknowledgement. The screens offer the action only when this returns nil, as the review actions use the `core.Check*` rules.
2. **One write path.** Move the body of `bfc acknowledge` (find the plan of the check, load it, `writeMessage` with `ref: checks/<ULID>`) into a function `writeAcknowledgement` in `cmd/bfc/acknowledge.go`. The command calls it unchanged. The TUI adapter calls the same function, so the TUI writes the same Message, with the commit message `bfc acknowledge <id>`.
3. **Adapter.** Add `Acknowledge(ctx, checkID, reason string) error` to the `tui.Plans` interface. `tuiPlans.Acknowledge` refuses inside an agent (`checkPerson`), checks `core.CheckAcknowledge` again against the stored plan, then calls `writeAcknowledgement`. The fake adapter in the tests records the call and marks the check acknowledged.
4. **Inbox.** Each Finding item keeps the ULID of its check. `K` on a Finding line opens a one-line prompt above the help line: `Acknowledge the check of PR #<n> on <id>? Reason: …` (with `(covers <m> Findings)` when the check has more than one). `enter` writes, `esc` or an empty reason cancels. The Inbox returns a result message after the write, like `claimDoneMsg`. The app syncs after it, and the Inbox reloads, so the Finding leaves. An error is shown in the footer like a failed Claim. `K` is shown only on a Finding line. Every Finding line in the Inbox is already the user's own and unacknowledged, so no further rule is needed there.
5. **Plan detail.** Add a `checks` tab after `discussion` (`DocChecks`, in `docTabs`). `PlanDetail` gets `Checks []CheckRow`: per pull request, its newest check with ULID, time, a stale marker, its Findings, its unverified criteria, its Acknowledgement (author and first line of the reason), and `CanAcknowledge` from `core.CheckAcknowledge`. The tab lists them like the Checks section of `bfc show`, with "No plan checks yet." when there are none. ↑↓ select a check. `K` (shown only when the selected check has `CanAcknowledge`) asks for the reason on one line, like `r`, writes through `Plans.Acknowledge`, and returns a result message after which the app syncs and the detail reloads.
6. **Prime and docs.** Prime says that `acknowledge` is taken in the TUI like the Gates: the user selects the Finding in the Inbox, or the check on the plan's `checks` tab, and presses `K`. The text for Findings in "Waiting on you" says the same instead of the CLI command. Update `docs/design.md` (Inbox, plan detail, the plan check steps), the `plan-check` skill's step 12 if its wording needs it, and `CONTEXT.md` only if a term changes.

This keeps writes in the CLI's code (TUI convention "Writes reuse the CLI's code"), the decision of what to show in `core`, and the screens free of I/O.

## Affected areas

- `internal/core/check.go` (or `review.go`): `CheckAcknowledge`, with unit tests.
- `cmd/bfc/acknowledge.go`: `writeAcknowledgement`, shared by the command and the TUI.
- `cmd/bfc/tui.go`: `tuiPlans.Acknowledge`; `Detail` fills `Checks`.
- `internal/tui/plans.go`: `Plans.Acknowledge`, `PlanDetail.Checks`, `CheckRow`, `DocChecks`.
- `internal/tui/inbox.go`, `internal/tui/detail.go`, `internal/tui/keys.go`, `internal/tui/app.go` (sync after the new result messages).
- TUI tests and golden files in `internal/tui/testdata/`; the fake adapter.
- `cmd/bfc/prime.go` and its tests; `docs/design.md`; `.beforecode/skills/plan-check/SKILL.md` if needed.

## Out of scope

- What an Acknowledgement is, its data format, and the rules of `bfc acknowledge` in the CLI.
- Letting an agent acknowledge.
- Writing anything to the pull request on GitHub.
- Fixing the code or the plan from the TUI in answer to a Finding.
- Starting a plan check from the new `checks` tab (`v` stays as it is).
- Multi-line reasons in the TUI.

## Tasks

- T-1: Add `core.CheckAcknowledge` with unit tests, and move the write of `bfc acknowledge` into `writeAcknowledgement`, with the command's existing tests still passing.
- T-2: Add `Plans.Acknowledge` and `tuiPlans.Acknowledge` (refuses inside an agent, checks `core.CheckAcknowledge`, writes with `writeAcknowledgement`), and the `K` action on Finding lines of the Inbox with its prompt, result message, sync and teatest tests.
- T-3: Add the `checks` tab to the plan detail: `PlanDetail.Checks` filled by the adapter, the list with selection, and `K` with its reason line, result message and sync, with teatest tests and golden files.
- T-4: Update Prime's instructions and Findings text to send the user to the TUI for `acknowledge`, and update `docs/design.md` (and the `plan-check` skill if needed).

## Acceptance criteria

- AC-1: In the Inbox, with a Finding line selected, the help line shows `K acknowledge`; on any other line it does not.
- AC-2: `K` on a Finding line, then a reason and `enter`, writes one Message with `ref: checks/<ULID of that Finding's check>`, the reason as body, the git author as author and no `agent`, in the plan that holds the check, committed as `bfc acknowledge <id>`, the same as `bfc acknowledge <ULID> -m <reason>` writes.
- AC-3: After that write the Inbox reloads and no Finding of that check is listed; the summary box count drops by the number of its Findings.
- AC-4: After `bfc push` in this clone and `bfc pull` in another clone of the same remote, `bfc inbox` there no longer lists the Findings of that check.
- AC-5: `esc`, or `enter` with an empty reason, writes nothing and leaves the Finding in the Inbox.
- AC-6: When the check of the selected Finding has more than one Finding, the prompt says how many it covers.
- AC-7: The plan detail has a `checks` tab after `discussion` that lists, for each pull request, its newest check with stale marker, Findings, unverified criteria and Acknowledgement, or "No plan checks yet."
- AC-8: On the `checks` tab, `K` is shown and accepted only when the current user is the plan author, the plan is not closed or done, and the selected check has Findings or unverified criteria and no Acknowledgement; `K` with a reason writes the same Message as AC-2 and, after the reload, the check shows its Acknowledgement.
- AC-9: `tuiPlans.Acknowledge` refuses with the Gate error when `bfc` runs inside an agent, and refuses when the current user is not the plan author or the check is already acknowledged; nothing is written.
- AC-10: `bfc acknowledge` in the CLI behaves as before: its existing tests pass unchanged.
- AC-11: `bfc prime` tells the agent that `acknowledge` is taken in the `bfc` TUI with `K` (Inbox or the plan's `checks` tab), and its text for Findings no longer tells the user to run `bfc acknowledge <check> -m <reason>`.
- AC-12: Every new or changed view fits 80x24, and `go build ./...`, `go test -race ./...` and `golangci-lint run` pass.
