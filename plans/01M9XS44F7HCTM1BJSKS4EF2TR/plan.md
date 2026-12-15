## Context

ADR 0027 decision 3 makes approve the only Gate of the Desktop app. Plan bfc-x7dq amends it to add request changes. The maintainer decided on 2026-12-15 that the Desktop app also offers submit; withdraw, close and done stay in the TUI and the CLI.

`bfc submit <id>` (`newSubmitCmd` in `cmd/bfc/review.go`, through `runReview` and `writeReview`) moves a draft to in-review and fixes the number of Approvals of the round from `approval.required_approvals`. `core.CheckSubmit` refuses a plan that is not a draft, an actor who is not the plan author, a plan without `plan.md` and a `plan.md` with problems (`core.ValidatePlan`), listing them. Like every Gate it refuses inside an agent (ADR 0011). It has no `--json`.

`bfc show --json` already lists the action `submit` with `allowed` and `reason` (`planActions` in `cmd/bfc/actions.go`), so the Desktop app needs no rule of its own.

The Desktop app's Gate box sits under the document in `PlanView.svelte`: `ApproveBox.svelte` today, `ReviewBox.svelte` once plan bfc-x7dq has renamed it. With `approval.required_approvals: 0` the author may approve right after submitting (ADR 0016), and the box then shows Approve.

## Approach

- ADR: a new ADR with the next free number, "The Desktop app submits plans", that amends ADR 0027 decision 3: the Desktop app also offers submit; withdraw, close and done stay in the TUI and the CLI; ADR 0011 and `core.CheckSubmit` hold, checked by `bfc`. ADR 0027's status line names it next to the amendment of bfc-x7dq, if that is merged. `docs/design.md`, `CLAUDE.md` (the settled decision about the Desktop app) and `desktop/README.md` list submit among its Gates.
- CLI: `bfc submit --json` prints the plan afterwards in the shape of `bfc approve --json` (`short_id`, `state`, `approvals`, `required_approvals`, `approvers`); without `--json` nothing changes.
- Desktop service: `Submit(dir, id)` runs `bfc submit <id> --json`, returns the result and starts a sync, like `Approve`.
- Frontend: for a draft, the Gate box shows "Submit for review" when the `submit` action is allowed, with a line that says how many Approvals the round will need is decided by the repository's config, and a Submit button; when it is not allowed and the viewer is the plan author, it shows `bfc`'s reason (for example the problems of `plan.md`); for other viewers of a draft it shows nothing. After a submit the plan reloads, so the box follows the new state. An error of `bfc` stays in the box.

## Affected areas

- A new ADR in `docs/adr/`, `docs/adr/0027-desktop-review-app.md` (status line), `docs/design.md`, `CLAUDE.md`, `desktop/README.md`.
- `cmd/bfc/review.go` and its tests.
- `desktop/internal/service` (`Submit`, with tests); `desktop/internal/bfccli/testdata/fakebfc`.
- `desktop/frontend/src/lib/ApproveBox.svelte` or `ReviewBox.svelte`, its test, `PlanView.svelte`, `App.svelte`.

## Out of scope

- Withdraw, close and done in the Desktop app.
- Writing or editing `plan.md` or `intent.md` in the Desktop app.
- Any change to `core.CheckSubmit`, to the approval policy or to the TUI.

## Tasks

- T-1: Write the ADR that amends ADR 0027 decision 3 for submit, update ADR 0027's status line and the Desktop app's description in `docs/design.md`, `CLAUDE.md` and `desktop/README.md`.
- T-2: Add `--json` to `bfc submit`, printing the plan in the shape of `bfc approve --json`, with tests.
- T-3: Add `Submit` to the Desktop service and the submit part of the Gate box for drafts, with Go and vitest tests.

## Acceptance criteria

- AC-1: The author of a draft with a valid `plan.md` clicks Submit in the Desktop app: the plan is in review, with the number of required Approvals from the config, and the box shows the approve part when the author may approve (self-approval).
- AC-2: For the author of a draft without `plan.md` or with problems in it, the box shows `bfc`'s reason, including the listed problems, and no Submit button.
- AC-3: For a viewer who is not the plan author, a draft shows no submit part.
- AC-4: `bfc submit <id> --json` prints `short_id`, `state`, `approvals`, `required_approvals` and `approvers`; without `--json` its output is unchanged.
- AC-5: The new ADR is in `docs/adr/`, ADR 0027 names it, and `docs/design.md`, `CLAUDE.md` and `desktop/README.md` list submit among the Gates of the Desktop app.
- AC-6: The Desktop app offers no withdraw, close or done.
