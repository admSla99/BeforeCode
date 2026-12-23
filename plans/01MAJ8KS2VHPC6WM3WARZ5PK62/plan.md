## Context

Issue #322, the first of the five slices of #312, which defines a **Crewmate**: an agent that does one piece of work the First mate gave it, in one kept session and one worktree of its own. In this slice that is always one Task the runner started. The Runner stays the mechanism behind it.

Start this plan after two others are merged: `bfc-efwv`, which moves the Electron app from `desktop/app/` to `desktop/`, and `bfc-5gmf`, slice 1 of the new design (#330), which brings the list on the left and the conversation. The sheet is new in this plan; slice 3 uses it for the Discussion. The paths below are those after the move. The look is settled by the prototype linked in #330; its code is not reused.

What is there today:

- The runner keeps, in `.git/beforecode/run/<Short ID>/`, a record of each Task it claimed (`T-<n>.json`: model, Claim, session, worktree; dropped when the Task ends) and the whole output of its sessions (`T-<n>.log`, one JSON line for each text, tool call, result, error and note of `bfc`). The lines have no time and no output of a tool.
- `runDir.ours` tells a Claim of this runner from one made elsewhere. `runner.Alive` and `state.json` tell whether it works now.
- The tasks tab of the TUI shows the last output and opens the log (`cmd/bfc/tuirun.go`, `internal/tui/runview.go`).
- The Desktop app reads only `bfc … --json` (ADR 0027). Every 5 seconds it runs `bfc work --json --local` and, only when the answer changed, the full command, which may ask GitHub.

Decided in #312: the name, the click before anything of the session shows, and that a quiet crewmate is marked and never stopped.

Decided with the prototype: the crewmates show above the text box of the First mate, only while one works, as a line that starts at the First mate and branches along the `after:` lines of the Tasks; a click opens the session in a sheet from the right; colour only when a crewmate waits for the developer.

Assumed, not grilled:

- A finished or Paused Task opens the session it had, too.
- The last report of a crewmate is the first line of the latest Handoff of its Task until #325 adds reports.
- "Activity" is a new line in the log, so a crewmate that waits 20 minutes for one command is marked too. The mark says since when it is quiet, not that it is stuck.

## Approach

- **`bfc crew status [--json]`** lists the crewmates of this clone: each Task with a runner's record or log, of the plans `bfc work` shows. Each has an ID (`<Short ID>/T-<n>`), the plan and its title, the Task and its text, a state, model, start, end, last activity, `quiet` and the last report. The states are `working` (its runner is alive and holds the Claim), `interrupted` (the Claim is held and no runner is alive), `paused`, `blocked` and `completed`. Last activity is the change time of the log, and `quiet` is true for a `working` one without activity for 20 minutes. A time that is not known is `null`. It writes nothing and starts no `gh`.
- **`bfc crew log <Short ID>/T-<n> [--json] [--after <offset>]`** prints the session. With `--json` it prints the entries from the byte `offset` on and `next`, the offset for the next call. Without `--after`, or with one beyond the end of the file, it starts at the last 256 KiB. A last line that is still being written is left for the next call, and a line that is no JSON is skipped. The TUI and this command share one reader. New lines of the log get the time (`at`); older lines have none.
- **Why not in `bfc work`**: the last activity changes all the time, so each check of the app would find a change and run the full command.
- **The app**: the loop beside `bfc work` also runs `bfc crew status --json` and sends a `crew` event when the answer changed. The panel above the text box draws the Tasks of each plan that has a crewmate at work: those done, at work and still to come, each with its text and, at work, its last step. A Task without a crewmate of this clone keeps its place without a step. The panel folds to one line, is folded while a plan is open, and scrolls when it is higher than 260 pixels. The layout of the line (which column and lane a Task gets) is a function of its own without React. The sheet with the session asks for new entries every 2 seconds while it is shown, keeps to the end unless the developer scrolled up, and shows each text, and each tool call as one line in plain words ("Runs git log", "Edits run.go") with the whole input on a click. These words live in one module without React, which #321 uses for the First mate. The view shows text as text, never as HTML.
- **An older `bfc`** does not know `crew`: the panel then stays away and the app shows no error.
- **The word**: the TUI (tasks tab and log), the app, the `firstmate` skill (built-in and the repository's copy) and `bfc prime firstmate` say crewmate for these sessions. The First mate may run `bfc crew`, and its skill sends it to `status` before `log`, because every output stays in its conversation.
- **Documents**: `CONTEXT.md` gets **Crewmate** as #312 defines it, limited to what exists, and **Runner** changes. A new ADR records the definition and amends ADR 0044 decision 5 (a live session one click away) and its list of commands. The later slices amend it.

## Affected areas

- `cmd/bfc`: new `crew.go`; `implement.go` (log line), `tuirun.go`, `firstmate.go`, `primefirstmate.go`, `hookshell.go` if the list of commands is there.
- `internal/tui`: `runview.go`, `detail.go`.
- `desktop/src`: `shared/` (types, decode, calls, events), `main/` (loop, service), `renderer/src/lib` and `views` (the panel, the sheet with the session, and the module that lays out the line), the fake `bfc` of the tests.
- The `firstmate` skill, `CONTEXT.md`, `AGENTS.md`, `docs/design.md`, `docs/tui.md`, `desktop/README.md`, a new ADR.

## Out of scope

- Steer and stop from the app (#324); `x` of the TUI stays as it is.
- Reports and wakes (#325), crewmates without a plan (#326), the number that run at once (#323).
- The sessions that are not crewmates: the Change review, its fixes, the pull request, the Grill and the plan check (#296).
- The output of tools in the log, and sessions of other clones.
- The live activity of the First mate (#321).

## Tasks

- T-1: Add `bfc crew status` and `bfc crew log` with the shared reader and the time in new log lines, and describe their JSON in `docs/design.md`. Tests first.
  after: none
- T-2: Say crewmate in the TUI, the `firstmate` skill and `bfc prime firstmate`, let the First mate run `bfc crew`, and write the ADR, `CONTEXT.md`, `AGENTS.md` and `docs/tui.md`. Tests first.
  after: T-1
- T-3: Read the crewmates and their sessions in the main process of the Desktop app: types, decoding, the calls, the `crew` event in the loop, and the older `bfc`. Tests first.
  after: T-1
- T-4: Show the crewmates as the branching line above the text box and a crewmate's live session in a sheet, with the plain words of a step and the layout of the line in modules of their own, and update `desktop/README.md` with its manual checklist. Tests first.
  after: T-3

## Acceptance criteria

- AC-1: With a runner at work on two Tasks, `bfc crew status --json` lists both with ID, plan, Task, state `working`, model, start, last activity and last report (`null` before the first Handoff). A Claim made in another clone is not listed.
- AC-2: After the runner died, its Tasks are `interrupted`; a Paused, a Blocked and a completed Task are `paused`, `blocked` and `completed`, each with the first line of its latest Handoff as last report.
- AC-3: A `working` crewmate whose log did not change for 20 minutes has `quiet: true`, at 19 minutes `false`. Nothing stops it, and a new line in the log ends the mark.
- AC-4: `bfc crew log <id> --json` called again with its `next` returns only the entries written since, each once, also when the first call met a half-written line. An unknown crewmate is an error that names `bfc crew status`.
- AC-5: `bfc crew status` and `bfc crew log` write nothing to the clone or the Plans ref and start no `gh`.
- AC-6: While a crewmate works, the panel says how many are at work and shows each Task of the plan once, in the order of its `after:` lines, with its text and state; at most the last step of a session shows before a click. Without a crewmate at work the panel is gone. The quiet mark says since when.
- AC-7: A click on a crewmate, or Enter, opens its session in a sheet with its Task, state, model and how long it runs; Escape closes it and gives the focus back. A new entry of the log shows within 3 seconds without a click.
- AC-8: The view stays at the end while entries come, and stays where it is when the developer scrolled up. A tool call is one line in plain words, and a click shows its whole input.
- AC-9: The session of a completed Task opens the same way and says that it ended. When the log is gone, the view says so.
- AC-10: Closing the view ends its calls: after 5 seconds no `bfc crew log` runs.
- AC-11: With a `bfc` that does not know `crew`, the app shows the plans and Tasks as before, without the panel and without an error.
- AC-12: The TUI, the Desktop app and `bfc prime firstmate` call these sessions crewmates; the First mate may run `bfc crew status`; and `CONTEXT.md` defines **Crewmate** as #312 does.
- AC-13: A crewmate that starts grows out of the line from the First mate, and one that ends sends a mark back along it. With reduced motion both only change their state.
- AC-14: Twelve Tasks in up to eight lanes, and two plans at once, show without a text or a line over another.
