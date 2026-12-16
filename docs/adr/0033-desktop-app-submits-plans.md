# ADR 0033: The Desktop app submits plans

Date: 2026-12-15. Status: accepted. Decided by the maintainer on 2026-12-15 in plan bfc-hctm. Amends decision 3 of [ADR 0027](0027-desktop-review-app.md).

## Context

ADR 0027 decision 3 makes approve the only Gate of the Desktop app; submit stays in the TUI and the CLI. A plan author who reads their draft in the Desktop app therefore cannot send it to review there: they leave the app, run `bfc submit` in the TUI or a terminal, and come back to approve it (with `approval.required_approvals: 0`, ADR 0016) or to wait for reviewers. The Desktop app shows the draft but cannot move it forward, so it cannot be the author's own place to finish a plan.

`bfc show --json` already lists the action `submit` with `allowed` and `reason` (`planActions`, from `core.CheckSubmit`), so the app needs no rule of its own to decide whether to offer it.

## Decision

1. **The Desktop app also offers submit.** For a draft, the Gate box under the document shows a Submit button when `bfc show --json` allows the action `submit`. When it is not allowed and the viewer is the plan author, the box shows `bfc`'s reason, such as a missing `plan.md` or the problems `core.ValidatePlan` lists; other viewers of a draft see no submit part. After a submit the plan reloads, so the box follows the new state: under self-approval the author sees Approve next.
2. **Withdraw, close and done stay in the TUI and the CLI.** They end or take back a plan rather than move a review forward, and are left out as in ADR 0027.
3. **`bfc` checks, as before.** The app runs `bfc submit <id> --json`, which gains `--json` and prints the plan afterwards in the shape of `bfc approve --json` (`short_id`, `state`, `approvals`, `required_approvals`, `approvers`); without `--json` its output is unchanged. `core.CheckSubmit` (draft, plan author, `plan.md` present and valid) and ADR 0011 (Gates refuse inside an agent; the Desktop app is run by a person) hold unchanged. The number of Approvals the round needs comes from the repository's config, as with `bfc submit` in the TUI.

## Considered options

- **Keep submit in the TUI and the CLI** (ADR 0027 as it was). Rejected by the maintainer: the author has to leave the app at the one step that moves the plan into review.
- **Add every Gate to the Desktop app.** Rejected: withdraw, close and done are not part of finishing or reviewing a plan, and ADR 0027's reason against a second full client stands.
- **Decide in the app whether submit is allowed.** Rejected: the rule would live twice; `bfc show --json` already reports it with its reason (ADR 0027 decision 4).

## Consequences

- `bfc submit` has `--json`, usable by agents' scripts too (the Gate itself still refuses inside an agent).
- The Desktop service gets `Submit(dir, id)`, which runs `bfc submit <id> --json` and starts a sync, like `Approve`.
- `docs/design.md`, `CLAUDE.md` and `desktop/README.md` list submit next to approve among the Gates of the Desktop app.
