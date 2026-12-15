## Context

The Desktop app (ADR 0027, `desktop/`) opens a repository on `PlanList.svelte`, a table of `bfc list --json`. The TUI opens on the Inbox (`internal/tui/inbox.go`, `docs/design.md` "Inbox"): Ready for you (Findings, reviews, Questions, from `core.WaitingOn`), Your work (plans where the user holds a Claim, with Tasks as Done, Now and Next), Ready for an agent (open Tasks of approved and in-progress plans) and Paused (with the first line of the latest Handoff note), all but the first from `core.WorkOf`.

`bfc inbox --json` (`cmd/bfc/inbox.go`, `inboxJSON`) prints `identity`, `findings`, `reviews` and `questions` only. The work part is gathered by `gatherWork` in the same file but used only by the TUI adapter. ADR 0027 decision 4: the Desktop app reaches plans only through `bfc … --json`, and what it needs is added to the CLI first; the rules stay in `core`, so the app must not compute `WorkOf` itself.

Reading Findings, reviews and Tasks is review and fits ADR 0027. Claiming (`c`) and acknowledging (`K`) stay in the TUI and the CLI (ADR 0027 decision 3); the Desktop Inbox only opens plans.

## Approach

- CLI: `bfc inbox --json` gets a field `work` with `yours`, `ready`, `paused` and `alone`, computed by `gatherWork` and `core.WorkOf`, the same as the TUI's Inbox. A Task is printed as `taskJSON` of `bfc show --json` (`id`, `text`, `state`, `holder`, `agent`); a plan reference as `inboxPlanJSON` (`plan`, `short_id`, `title`). `yours` items add `labels`, `state`, `done`, `now` and `next`; `paused` items add `note`. Empty lists print as `[]`. The text output of `bfc inbox` does not change.
- Desktop service: `Inbox(dir)` runs `bfc inbox --json` through `bfccli.JSON` and returns its shape as Go types bound to the frontend.
- Frontend: a new `Inbox.svelte` with the four sections in the TUI's order, each with its count or the TUI's empty text ("nothing ready", "nothing claimed", "nothing paused"); each line shows its kind, Short ID and text like the TUI, Your work shows each plan with its Tasks as Done (count), Now (each claimed Task with holder and harness) and Next (count and titles). Clicking a line, or Enter on it, opens its plan. `App.svelte` gets two tabs in its header, Inbox and Plans; a repository opens on Inbox; the back button of the plan view returns to the tab it was opened from. "Working alone" from `alone` shows in the footer of the Inbox, as in the TUI.
- The Inbox reloads with the list: after a sync that brings changes and after the app's own writes (`reload()` in `App.svelte`).

## Affected areas

- `cmd/bfc/inbox.go` and its tests in `cmd/bfc`.
- `docs/design.md`: the `bfc inbox --json` shape and the Desktop app's description.
- `desktop/internal/service`: a new `inbox.go` with tests; `desktop/internal/bfccli/testdata/fakebfc` answers `inbox --json`.
- `desktop/frontend/src/App.svelte`, a new `desktop/frontend/src/lib/Inbox.svelte` with `Inbox.test.ts`.
- `desktop/README.md`.

## Out of scope

- Claiming a Task or acknowledging a check from the Desktop app.
- Any change to the TUI's Inbox or to the text output of `bfc inbox`.
- System notifications (plan bfc-x2yd).

## Tasks

- T-1: Add `work` to `bfc inbox --json` from `gatherWork` and `core.WorkOf`, with tests from the fixtures (an approved plan with an open Task, a claimed Task, a Paused Task with a Handoff note, a plan with nothing) and the shape in `docs/design.md`.
- T-2: Add `Inbox(dir)` to the Desktop service with its Go types, the fake bfc's answer and service tests.
- T-3: Add `Inbox.svelte` and the Inbox and Plans tabs to `App.svelte`, opening on Inbox, opening plans from it and returning to it, reloading with the list, with vitest tests, and update `desktop/README.md`.

## Acceptance criteria

- AC-1: `bfc inbox --json` prints `work` with `yours`, `ready`, `paused` and `alone`, and for the same clone and git author it holds the same plans and Tasks as the TUI's Inbox shows under Your work, Ready for an agent and Paused; empty lists are `[]`.
- AC-2: The text output of `bfc inbox` and the other fields of `bfc inbox --json` are unchanged.
- AC-3: The Desktop app opens a repository on the Inbox, which shows Ready for you, Your work, Ready for an agent and Paused in that order, each with its count or its empty text.
- AC-4: Clicking an Inbox line, or pressing Enter on it, opens its plan; the back button returns to the Inbox; the Plans tab shows the plan list as before.
- AC-5: After a sync that brings changes, or a write by the app, the Inbox shows the new state without a click.
- AC-6: The Desktop Inbox offers no claim and no acknowledge, and the frontend contains no copy of the `WorkOf` or `WaitingOn` rules: every item comes from `bfc inbox --json`.
- AC-7: `docs/design.md` documents `work` in `bfc inbox --json`, and `desktop/README.md` and `docs/design.md` say that the Desktop app opens on the Inbox.
