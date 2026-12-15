## Context

`bfc show --json` (`cmd/bfc/show.go`) prints `tasks` (`id`, `text`, `state` open, claimed, paused or completed, `holder`, `agent`) and `handoffs` (`id`, `task`, `author`, `at`, `agent`, `done`, `note`) of a plan. The Desktop app's `PlanDetail` (`desktop/internal/service/service.go`) does not decode them, and `PlanView.svelte` shows only the Plan document, the Intent, the outline, the Discussion and the approve box.

The TUI shows them on the tasks tab of the plan detail (`renderTasks` in `internal/tui/detail.go`): each Task with its state and holder, the latest Handoff note, and all Handoffs on Enter. ADR 0027 keeps Tasks and Claims (claim, release, handoff) in the TUI and the CLI; showing them is reading and fits the review app.

No change to `bfc` or the TUI is needed.

## Approach

- Service: `PlanDetail` gets `Tasks []Task` and `Handoffs []Handoff` with the JSON names of `bfc show --json`; the generated bindings follow.
- Frontend: the left switch of `PlanView.svelte` gets a third tab, Tasks, shown when the plan has Tasks. A new `Tasks.svelte` lists the Tasks in `plan.md` order: the ID, the text rendered as Markdown, a state badge (open, claimed, Paused, completed) and the holder, "AI · <harness>" when `agent` is set, "(You)" when the holder is the viewer. Each Task with Handoffs shows the latest note's first line and expands to all its Handoffs, oldest first, with author, harness, relative time, "done" or "released" and the full note.
- The plan header shows "<n> of <m> Tasks done" for a plan with Tasks in the states approved, in-progress and done.
- The tab keeps its selection and expanded Tasks across a reload of the same plan.

## Affected areas

- `desktop/internal/service/service.go` and its tests; `desktop/internal/bfccli/testdata/fakebfc` returns Tasks and Handoffs for a plan.
- `desktop/frontend/src/lib/PlanView.svelte`, a new `desktop/frontend/src/lib/Tasks.svelte` with `Tasks.test.ts`.
- `desktop/README.md` and the Desktop app's description in `docs/design.md`.

## Out of scope

- Claiming, releasing or handing off a Task, and starting an implementation run.
- Changes to `bfc`, `bfc show --json` or the TUI.

## Tasks

- T-1: Decode `tasks` and `handoffs` of `bfc show --json` in the Desktop service's `PlanDetail`, with a test against the fake bfc and one against a real clone with a claimed and a completed Task.
- T-2: Add the Tasks tab with `Tasks.svelte` (states, holders, agents, Handoffs expanded on click) and the progress in the plan header, with vitest tests, and update `desktop/README.md` and `docs/design.md`.

## Acceptance criteria

- AC-1: A plan with Tasks shows a Tasks tab that lists every Task in `plan.md` order with its ID, text and state; a plan without Tasks shows no Tasks tab.
- AC-2: A claimed or Paused Task shows its holder, as "AI · <harness>" when an agent holds it and with "(You)" when the holder is the viewer.
- AC-3: A Task with Handoffs shows the first line of its latest note and, on click, every Handoff oldest first with author, time, done or released, and the full note.
- AC-4: The plan header of an approved, in-progress or done plan with Tasks shows "<n> of <m> Tasks done", with n the completed Tasks.
- AC-5: After a reload that changes a Task's state, the tab shows the new state and keeps the expanded Tasks open.
- AC-6: The Desktop app offers no action on Tasks.
