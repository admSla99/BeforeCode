## Context

The desktop review app (ADR 0026 from plan `bfc-58ge`, GitHub #83, #178) ends a review with an Approval: the box at the bottom of the plan in the reference screen (`docs/references/desktop-plan-view.webp`) with an optional note and the reviewer's identity. Approve is the only Gate in the app; it runs as the developer, so ADR 0011 holds.

It builds on the plan view (`bfc-9gfj`) and the discussion and sync (`bfc-5p7g`), and uses the CLI of plan `bfc-e7ma`: `bfc show --json` has `viewer` (the current git author) and `actions` (each review action with `allowed` and, when not allowed, `reason`, decided by the same function as the TUI), and `bfc approve <id> [-m <note>] [--json]` stores the note as a Message linked from the `approved` Event.

Rules that matter here, all decided by the CLI: the plan must be `in-review`; the author approves only under self-approval (ADR 0016); a person approves one version once; an open Question blocks approval; any later edit of plan.md makes the Approval stale.

## Approach

- Under the plan document, a fixed box "Approve this plan" with an optional note field, the identity from `viewer` ("Approving as <name> <email>") and an Approve button, shown only when `actions` lists `approve` with `allowed: true`.
- When `approve` is listed but not allowed, the box is replaced by one line with its `reason` (for example the open Questions or "your own plan"); when the plan is not in review, nothing is shown.
- Approve runs `bfc approve <id> [-m <note>] --json`; on success the header shows the new state and approval count, the note appears in the discussion, the box disappears and the app syncs. A `bfc` refusal (for example the plan changed since it was loaded) is shown in the box, the note is kept and the plan reloads.
- After every reload (sync, write) `actions` is read again, so the box follows the current rules.

## Affected areas

- `desktop/`: the approve box and blocked-reason line in the plan view, the service method `Approve(dir, id, note)` over `desktop/internal/bfccli`, and their Go and frontend tests.

## Out of scope

- Any other Gate: submit, request changes, withdraw, close, done stay in the TUI and CLI.
- Any change to the approval rules or the CLI.
- Approving a selected older version of plan.md.

## Tasks

- T-1: Add the approve box (note, identity from `viewer`, Approve) and the blocked-reason line, both driven by `actions` from `bfc show --json` and refreshed on every reload; with frontend tests for allowed, not allowed with reason, and not in review.
- T-2: Add approving through `bfc approve <id> [-m <note>] --json`: new state in the header, note in the discussion, sync afterwards, refusals shown with the note kept; with Go tests against a fake `bfc`.

## Acceptance criteria

- AC-1: A reviewer for whom `actions` allows `approve` sees the box with their name and email, approves with a note, and the header shows the new state and approval count at once.
- AC-2: After the approval, `bfc show` in a second clone lists the Approval and the note as a Message after both sync.
- AC-3: Approving with an empty note runs `bfc approve` without `-m`.
- AC-4: The plan author sees no Approve button unless the plan was submitted under self-approval; the line shows the reason from `actions`.
- AC-5: With an open Question on the plan, the box is replaced by the reason naming the open Questions; once they are answered and the app reloads, the box appears.
- AC-6: When `bfc approve` refuses, the error is shown in the box, the typed note is kept and the plan reloads.
