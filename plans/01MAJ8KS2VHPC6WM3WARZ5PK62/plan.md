## Context

Issue #322, the first of the five slices of #312, which defines a **Crewmate**: an agent that does one piece of work the First mate gave it, in one kept session and one worktree of its own. In this slice that is always one Task the runner started. The Runner stays the mechanism behind it.

Start this plan after `bfc-efwv` is merged: it moves the Electron app from `desktop/app/` to `desktop/` and removes the Wails app. The paths below are those after that move.

What is there today:

- The runner keeps, in `.git/beforecode/run/<Short ID>/`, a record of each Task it claimed (`T-<n>.json`: model, Claim, session, worktree; dropped when the Task ends) and the whole output of its sessions (`T-<n>.log`, one JSON line for each text, tool call, result, error and note of `bfc`). The lines have no time and no output of a tool.
- `runDir.ours` tells a Claim of this runner from one made elsewhere. `runner.Alive` and `state.json` tell whether it works now.
- The tasks tab of the TUI shows the last output and opens the log (`cmd/bfc/tuirun.go`, `internal/tui/runview.go`).
- The Desktop app reads only `bfc … --json` (ADR 0027). Every 5 seconds it runs `bfc work --json --local` and, only when the answer changed, the full command, which may ask GitHub.

Decided in #312: the name, the click before anything of the session shows, and that a quiet crewmate is marked and never stopped.

Assumed, not grilled:

- The session opens in the main area of the app, where a plan opens, and Back returns; the Tasks pane is too narrow for it.
- A finished or Paused Task opens the session it had, too.
- The last report of a crewmate is the first line of the latest Handoff of its Task until #325 adds reports.
- "Activity" is a new line in the log, so a crewmate that waits 20 minutes for one command is marked too. The mark says since when it is quiet, not that it is stuck.

## Approach

- **`bfc crew status [--json]`** lists the crewmates of this clone: each Task with a runner's record or log, of the plans `bfc work` shows. Each has an ID (`<Short ID>/T-<n>`), the plan and its title, the Task and its text, a state, model, start, end, last activity, `quiet` and the last report. The states are `working` (its runner is alive and holds the Claim), `interrupted` (the Claim is held and no runner is alive), `paused`, `blocked` and `completed`. Last activity is the change time of the log, and `quiet` is true for a `working` one without activity for 20 minutes. A time that is not known is `null`. It writes nothing and starts no `gh`.
- **`bfc crew log <Short ID>/T-<n> [--json] [--after <offset>]`** prints the session. With `--json` it prints the entries from the byte `offset` on and `next`, the offset for the next call. Without `--after`, or with one beyond the end of the file, it starts at the last 256 KiB. A last line that is still being written is left for the next call, and a line that is no JSON is skipped. The TUI and this command share one reader. New lines of the log get the time (`at`); older lines have none.
- **Why not in `bfc work`**: the last activity changes all the time, so each check of the app would find a change and run the full command.
- **The app**: the loop beside `bfc work` also runs `bfc crew status --json` and sends a `crew` event when the answer changed. The row of a Task with a crewmate says "Crewmate" with its state, model and time, is a button, and has the quiet mark. The session view asks for new entries every 2 seconds while it is shown, keeps to the end unless the developer scrolled up, and shows each text, and each tool call as one line in plain words ("Runs git log", "Edits run.go") with the whole input on a click. These words live in one module without React, which #321 uses for the First mate. The view shows text as text, never as HTML.
- **An older `bfc`** does not know `crew`: the pane then looks as it does today and shows no error.
- **The word**: the TUI (tasks tab and log), the app, the `firstmate` skill (built-in and the repository's copy) and `bfc prime firstmate` say crewmate for these sessions. The First mate may run `bfc crew`, and its skill sends it to `status` before `log`, because every output stays in its conversation.
- **Documents**: `CONTEXT.md` gets **Crewmate** as #312 defines it, limited to what exists, and **Runner** and **Tasks pane** change. A new ADR records the definition and amends ADR 0044 decision 5 (a live session one click away) and its list of commands. The later slices amend it.

## Affected areas

- `cmd/bfc`: new `crew.go`; `implement.go` (log line), `tuirun.go`, `firstmate.go`, `primefirstmate.go`, `hookshell.go` if the list of commands is there.
- `internal/tui`: `runview.go`, `detail.go`.
- `desktop/src`: `shared/` (types, decode, calls, events), `main/` (loop, service), `renderer/src/lib` and `views` (`TasksPane.tsx`, a new session view), the fake `bfc` of the tests.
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
- T-4: Show the crewmate on the row of its Task and its live session in the main area, with the plain words of a step in a module of their own, and update `desktop/README.md` with its manual checklist. Tests first.
  after: T-3

## Acceptance criteria

- AC-1: With a runner at work on two Tasks, `bfc crew status --json` lists both with ID, plan, Task, state `working`, model, start, last activity and last report (`null` before the first Handoff). A Claim made in another clone is not listed.
- AC-2: After the runner died, its Tasks are `interrupted`; a Paused, a Blocked and a completed Task are `paused`, `blocked` and `completed`, each with the first line of its latest Handoff as last report.
- AC-3: A `working` crewmate whose log did not change for 20 minutes has `quiet: true`, at 19 minutes `false`. Nothing stops it, and a new line in the log ends the mark.
- AC-4: `bfc crew log <id> --json` called again with its `next` returns only the entries written since, each once, also when the first call met a half-written line. An unknown crewmate is an error that names `bfc crew status`.
- AC-5: `bfc crew status` and `bfc crew log` write nothing to the clone or the Plans ref and start no `gh`.
- AC-6: In the Tasks pane the row of a Task with a crewmate says so with its state, model and how long it runs, and shows nothing of the session. A Task without one looks as today. The quiet mark says since when.
- AC-7: A click on the row, or Enter, opens the session in the main area, and Back returns to where the developer was. A new entry of the log shows within 3 seconds without a click.
- AC-8: The view stays at the end while entries come, and stays where it is when the developer scrolled up. A tool call is one line in plain words, and a click shows its whole input.
- AC-9: The session of a completed Task opens the same way and says that it ended. When the log is gone, the view says so.
- AC-10: Closing the view ends its calls: after 5 seconds no `bfc crew log` runs.
- AC-11: With a `bfc` that does not know `crew`, the pane shows the plans and Tasks as before, without an error.
- AC-12: The TUI, the Desktop app and `bfc prime firstmate` call these sessions crewmates; the First mate may run `bfc crew status`; and `CONTEXT.md` defines **Crewmate** as #312 does.
