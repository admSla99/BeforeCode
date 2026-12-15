## Context

ADR 0027 decision 3 made approve the only Gate of the Desktop app; request changes, submit, withdraw, close and done stay in the TUI and the CLI. The maintainer decided on 2026-12-15 that the Desktop app also offers request changes: a review that can only end in an Approval leaves a reviewer who disagrees without a way to send the plan back. The other Gates stay out.

`bfc request-changes <id> -m <reason>` (`cmd/bfc/review.go`) sends a plan in review, or an approved plan, back to draft and stores the reason as a Message linked from the `changes-requested` Event. It refuses the plan author (`core.CheckRequestChanges`: they use withdraw), a plan outside a review round and an empty reason, and it refuses inside an agent like every Gate (ADR 0011). It has no `--json`. `bfc show --json` already lists the action `request-changes` with `allowed` and `reason` (`cmd/bfc/actions.go`; the reason "a reason" is passed there, so `allowed` ignores the empty reason).

The Desktop app's approve box (`ApproveBox.svelte`, `service.Approve` in `desktop/internal/service/approve.go`) shows itself for a plan in review, follows the `approve` action and runs `bfc approve -m <note> --json`.

## Approach

- ADR: a new ADR with the next free number (0033 at the time of writing), "The Desktop app requests changes", that amends ADR 0027 decision 3: the Desktop app offers approve and request changes; the other Gates stay in the TUI and the CLI; ADR 0011 and the rules of `core.CheckRequestChanges` hold, checked by `bfc`. ADR 0027's status line names the amendment. `docs/design.md`, `CLAUDE.md` (the settled decision about the Desktop app: "approves, the only Gate it offers") and `desktop/README.md` say approve and request changes.
- CLI: `bfc request-changes --json` prints the plan afterwards in the shape of `bfc approve --json` (`short_id`, `state`, `approvals`, `required_approvals`, `approvers`); without `--json` nothing changes.
- Desktop service: `RequestChanges(dir, id, reason)` runs `bfc request-changes <id> -m <reason> --json`, returns the result and starts a sync, like `Approve`.
- Frontend: `ApproveBox.svelte` becomes `ReviewBox.svelte`. It shows for a plan in review or approved when `approve` or `request-changes` is in `actions`. It offers Approve with an optional note (as today, only in review) and Request changes with a required reason; the reason field must not be empty before the button is enabled. A refused action shows `bfc`'s reason, as approve does now; an error of `bfc` stays in the box and the plan reloads.

## Affected areas

- `docs/adr/0033-desktop-requests-changes.md` (new), `docs/adr/0027-desktop-review-app.md` (status line), `docs/design.md`, `CLAUDE.md`, `desktop/README.md`.
- `cmd/bfc/review.go` and its tests.
- `desktop/internal/service/approve.go` (or a new `review.go`) with tests; `desktop/internal/bfccli/testdata/fakebfc`.
- `desktop/frontend/src/lib/ApproveBox.svelte` renamed to `ReviewBox.svelte`, its test, `PlanView.svelte`, `App.svelte`.

## Out of scope

- Submit, withdraw, close and done in the Desktop app.
- Any change to who may request changes, to `core.CheckRequestChanges` or to the TUI.

## Tasks

- T-1: Write the ADR that amends ADR 0027 decision 3, update ADR 0027's status line and the Desktop app's description in `docs/design.md`, `CLAUDE.md` and `desktop/README.md`.
- T-2: Add `--json` to `bfc request-changes`, printing the plan in the shape of `bfc approve --json`, with tests.
- T-3: Add `RequestChanges` to the Desktop service and turn `ApproveBox.svelte` into `ReviewBox.svelte` with Approve and Request changes, with Go and vitest tests.

## Acceptance criteria

- AC-1: A reviewer other than the author opens a plan in review in the Desktop app, writes a reason and requests changes: the plan is in draft and the reason shows in the Discussion.
- AC-2: The same works for an approved plan; the Approve part is not shown there.
- AC-3: The Request changes button is disabled while the reason is empty.
- AC-4: For the plan author, the box shows `bfc`'s reason why they cannot request changes (use withdraw) and no button.
- AC-5: `bfc request-changes <id> -m <reason> --json` prints `short_id`, `state`, `approvals`, `required_approvals` and `approvers`; without `--json` its output is unchanged.
- AC-6: The new ADR is in `docs/adr/`, ADR 0027 names it, and `docs/design.md`, `CLAUDE.md` and `desktop/README.md` say that the Desktop app offers approve and request changes and no other Gate.
- AC-7: The Desktop app offers no other Gate than approve and request changes.
