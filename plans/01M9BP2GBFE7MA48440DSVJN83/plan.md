## Context

The desktop review app (ADR 0026 from plan `bfc-58ge`, GitHub #83, #176) lets a reviewer approve a plan with an optional note, and must show the approve box only to someone who may approve now. It reaches plans only through `bfc … --json` (ADR 0008), so it must not re-implement the rules.

Today the rules are applied in two places: each Gate command checks its own `core.Check*` rule in `writeEvent` (`cmd/bfc/review.go`), and the TUI adapter `tuiPlans.Detail` (`cmd/bfc/tui.go`) runs the same checks to decide which keys to show (`tui.ActionSubmit`, `ActionApprove`, `ActionRequestChanges`, `ActionClose`, `ActionDone`), including "an open Question blocks approval" (`core.CheckOpenQuestions`) and "Gates are for people" (`checkPerson`, ADR 0011). `bfc show --json` exposes none of this, nor who the current user is.

`bfc approve` takes no note. `writeEvent` already stores a reason as a Message, linked from the Event's `message` field, for `changes-requested` and, when given, `closed` and `done`. The Event decoder accepts `message` on any type (`internal/core/event.go`), but ADR 0002's table lists it only for `changes-requested` and `closed`.

## Approach

- Extract the action decision from `tuiPlans.Detail` into one function in `cmd/bfc` that returns, for a plan and the current user, each review action with whether it is allowed and, when not, the reason (the error text of the `core.Check*` rule, or of `core.CheckOpenQuestions` for approve). `tuiPlans.Detail` builds `d.Actions` from it, so the TUI and the CLI cannot drift.
- `bfc show <id> --json` gets:
  - `viewer`: `{"name", "email"}` of the current git author, so a client can mark "You".
  - `actions`: an array of `{"name", "allowed", "reason"}` for `submit`, `approve`, `request-changes`, `close`, `done` and `comment` (allowed when the plan is writable, `core.CheckWritable`); `reason` only when `allowed` is false. Inside an agent the Gates are left out and only `comment` remains (ADR 0011).
- `bfc approve <id> [-m <note>] [--json]`: `writeEvent` also stores a non-empty reason as a Message for `approved`, linked by `message`, in the same commit. Without `-m` nothing changes. `--json` prints the plan after the write in the shape of `bfc show --json`'s plan fields (`short_id`, `state`, `approvals`, `required_approvals`, `approvers`).
- Record the optional `message` on `approved` in ADR 0013's list of changes (no format version bump: old readers already accept the field) and in ADR 0002's event table note; document `viewer`, `actions` and `approve -m` in `docs/design.md`.

## Affected areas

- `cmd/bfc/tui.go` (`tuiPlans.Detail` uses the extracted function) and a new `cmd/bfc/actions.go` holding it.
- `cmd/bfc/show.go`: `viewer` and `actions` in `showJSON`.
- `cmd/bfc/review.go`: `-m` and `--json` on `bfc approve`, the reason Message for `approved` in `writeEvent`.
- Tests in `cmd/bfc/show_test.go`, `cmd/bfc/review_test.go` and the existing TUI adapter tests.
- `docs/design.md`, `docs/adr/0002-data-format-v1.md` (note), `docs/adr/0013-data-format-v2.md` (note).

## Out of scope

- The desktop app itself.
- Changing who may approve, the approval policy or any `core.Check*` rule.
- A note on approve in the TUI; `a` keeps approving without one.
- Actions for Tasks, Claims, implementation or checks in `actions`.

## Tasks

- T-1: Extract the review action decision from `tuiPlans.Detail` into `cmd/bfc/actions.go`, returning each action with allowed and reason; make the TUI use it, with tests that its keys are unchanged.
- T-2: Add `viewer` and `actions` to `bfc show --json`, with tests for each Plan state, the plan author, another person, self-approval, an open Question and a run inside an agent, and the shape in `docs/design.md`.
- T-3: Add `-m <note>` and `--json` to `bfc approve`, storing the note as a Message linked from the `approved` Event in the same commit, with tests and notes in `docs/design.md`, ADR 0002 and ADR 0013.

## Acceptance criteria

- AC-1: For a plan in review, `bfc show --json` run by the plan author lists `approve` with `allowed: false` and a reason (unless the plan was submitted under self-approval), and run by another person lists it with `allowed: true`.
- AC-2: With an open Question on the plan, `approve` has `allowed: false` and a reason that names the open Questions.
- AC-3: For every Plan state and user, the allowed actions in `bfc show --json` are exactly the actions the TUI's plan detail offers; both come from one function.
- AC-4: Run inside an agent, `bfc show --json` lists no Gate in `actions`.
- AC-5: `bfc show --json` has `viewer` with the name and email of the current git author.
- AC-6: `bfc approve <id> -m "looks good"` writes the `approved` Event and a Message with that text in one commit; the Event's `message` names it and `bfc show` lists it.
- AC-7: `bfc approve <id>` without `-m` writes exactly what it writes today, and `bfc approve --json` prints the new state and approval counts.
- AC-8: `docs/design.md` documents `viewer`, `actions` and `bfc approve -m`; ADR 0002 and ADR 0013 note the optional `message` on `approved`.
