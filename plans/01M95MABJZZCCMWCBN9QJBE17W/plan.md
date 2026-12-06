## Context

GitHub issue #82. The layout was chosen in #113 (variant **B**, the stages tree, decided 2026-12-06) and written into #82 AC-4. The throwaway prototype is on the branch `prototype-113-inbox-v2` (`go run ./prototype/inbox_v2 -print` prints the frames); it is a reference for the look, not code to copy.

What exists:
- Inbox v1 (#106): `internal/tui/inbox.go` with sections Findings, Reviews, Questions from `core.Waiting`, loaded through `Plans.Inbox` (`tuiPlans.Inbox` in `cmd/bfc/tui.go`, which uses `core.WaitingOn` like `bfc inbox` in `cmd/bfc/inbox.go`). Enter opens the plan, Tab switches to the plan list.
- Tasks and Claims: `core.TaskViews(st, plan)` gives each Task of `plan.md` with its state (open, claimed, Paused, completed), holder and agent; `core.NextTask`, `core.CheckClaim`. `bfc claim` (`cmd/bfc/claim.go`) writes the Claim, pushes and checks `claimOutcome`. Handoffs are read with `readHandoffs` in `cmd/bfc/handoff.go`.
- TUI conventions in `CLAUDE.md`: one screen per file, a small interface the adapter implements, I/O in a `tea.Cmd`, keys in `keys.go`, styles in `styles.go`, 80x24, golden files with `teatest/v2` and `waitFor`.

Layout (from #82 AC-4):
- A summary box on top: `You're clear.  Nothing needs you right now.` or `<n> things need you.` with the counts by kind.
- **Ready for you**: the Findings, reviews and Questions of Inbox v1 in one flat list, each line with its kind (`Finding`, `Review`, `Question`), the Short ID and the text.
- **Your work** (by plan): each plan where I hold a Claim, on one line (title, Short ID, labels as plain text, state), then a tree derived from the Task states, not stored: **Done (n)** collapsed to one line with the first completed Task's title, **▾ Now** with each claimed Task (icon `◐`, title, `claimed`, `T-n`, holder; `you` highlighted, an agent as `Name (harness)`), **Next (n)** with the open Tasks on one line in list order, joined with →. A part with no Tasks is left out.
- **Ready for an agent**: the open Tasks of approved and in-progress plans, one line each: Short ID, `T-n`, title.
- **Paused**: the Paused Tasks, one line each: Short ID, `T-n`, title, `by <holder>` and the start of the latest Handoff note.
- Each section header is a rule with the name and a count, or `nothing ready` / `nothing paused` when empty.
- Keys: `enter` opens the plan of the selected line; `c` claims the selected Task (a line in **Ready for an agent** or **Paused**, or a Next Task is not selectable); `x` hides the hint in the footer for the session; Tab and q as today.

Assumed (not decided in #113; the author may change it in review):
- The footer hint is `Working alone` when no plan has an author or Claim holder other than me, and is not shown otherwise.
- Open Tasks appear both in the Next line of **Your work** and in **Ready for an agent**, as in the prototype.
- The cursor moves over selectable lines only: items of Ready for you, plan lines and Now Tasks in Your work, and the lines of Ready for an agent and Paused.

## Approach

1. **Data in core.** A pure function next to `core.WaitingOn` builds the Inbox's work part for one person from the plans: my plans in progress with their Task views, the ready Tasks, the Paused Tasks with the latest Handoff. `core.PlanWork` gets what it needs (plan.md text or Task views, labels, Handoff notes). Unit tests in `internal/core`.
2. **Adapter.** `Plans.Inbox` returns the Waiting and the work together (a new struct in `tui` or `core`); `tuiPlans.Inbox` fills it from the index and the ref, as it does for v1. A new `Plans.Claim(ctx, shortID, task)` reuses the CLI's claim code, extracted from `newClaimCmd` into a function both call (never a copy).
3. **Screen.** Rewrite `internal/tui/inbox.go` to the layout above, with the keys in `keys.go` and any new styles in `styles.go`. A Claim from the Inbox returns a result message so the app syncs, then the Inbox reloads.
4. **Docs.** Update `docs/design.md` (the Inbox) and `CONTEXT.md` if a term is added.

## Affected areas

- `internal/core/waiting.go` (or a new file next to it) and tests.
- `internal/tui/inbox.go`, `internal/tui/plans.go`, `internal/tui/keys.go`, `internal/tui/styles.go`, the fake adapter and golden files in `internal/tui/testdata/`.
- `cmd/bfc/tui.go` (`tuiPlans.Inbox`, `tuiPlans.Claim`), `cmd/bfc/claim.go` (extract the write), their tests.
- `docs/design.md`, maybe `CONTEXT.md`.

## Out of scope

- The `tasks` tab of the plan detail (#112) stays a flat list.
- Starting an agent from the Inbox (the Build screen, phase 4); handing off from the Inbox.
- `bfc inbox` (the CLI) and `bfc prime`: their output stays as it is.
- Labels as badges, a Short ID per Task, Until's "Workspace" wording.

## Tasks

- T-1: In `core`, a pure function that builds the work part of the Inbox for one person (Your work by plan with Done, Now, Next; Ready for an agent; Paused with the latest Handoff note), with unit tests. Extend `core.PlanWork` as needed.
- T-2: Extract the Claim write from `newClaimCmd` into a function the CLI and the TUI adapter share; add `Plans.Claim` and fill the extended `Plans.Inbox` in `tuiPlans`, with tests in `cmd/bfc`.
- T-3: Rewrite the Inbox screen to the layout and keys of the Context: summary box, the four sections, empty sections on one line, the stages tree, cursor over selectable lines, `enter`, `c`, `x`, Tab, q. Golden-file tests with the fake adapter at 80x24: a plan in progress with my Claim and an agent's Claim, everything empty, a Claim from the Inbox, the hint hidden.
- T-4: Update `docs/design.md` (Inbox v2) and `CONTEXT.md` if needed.

## Acceptance criteria

- AC-1: The Inbox shows the summary box and the sections **Ready for you**, **Your work**, **Ready for an agent** and **Paused** for the git author of the clone; an empty section says so on its header line (`nothing ready`, `nothing paused`), and with nothing at all the box says `You're clear.  Nothing needs you right now.`
- AC-2: **Ready for you** lists the same Findings, reviews and Questions as `bfc inbox`, each with its kind.
- AC-3: Under **Your work**, a plan where I hold a Claim shows Done (n) on one line, Now with every claimed Task of the plan (title, state, `T-n`, holder, `you` highlighted for mine, `Name (harness)` for an agent's), and Next (n) with the open Tasks on one line in plan.md order, joined with →.
- AC-4: **Ready for an agent** lists the open Tasks of approved and in-progress plans; **Paused** lists the Paused Tasks with their holder and the start of the latest Handoff note.
- AC-5: `enter` opens the plan of the selected line; `c` on a line of Ready for an agent or Paused claims that Task as me, and after the sync the Task appears under Now in Your work; a Claim that loses shows the error from `bfc claim`.
- AC-6: `x` hides the footer hint until the TUI is closed.
- AC-7: Every view fits 80x24 with the help line on the bottom row, and the screen follows the TUI conventions in `CLAUDE.md`: golden files reviewed by eye, tests run with `-race`.
- AC-8: The Claim from the TUI and `bfc claim` share one write function; no copy of the claim code.
