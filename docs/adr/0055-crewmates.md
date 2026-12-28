# ADR 0055: A Crewmate is the session of a Task, and its live work is one click away

Date: 2026-12-24. Status: accepted. Decided by the maintainer in #312 and in plan bfc-hpc6 (#322), the first of the five slices of #312, on the prototype of #330. Amends [ADR 0044](0044-the-first-mate.md), decision 5 (a live session is one click away) and decision 3 (the First mate runs `bfc crew status` and `bfc crew log`). The next slices of #312 amend this ADR. Amended by [ADR 0057](0057-steer-and-stop-a-crewmate.md) on 2026-12-24: a Crewmate can also be `stopped` (decision 2), the developer and the First mate say something to one and stop it, and the sheet has a text box and Stop (decisions 4 and 5). Amended by [ADR 0058](0058-crewmates-report.md) on 2026-12-24: a Crewmate can also be `stuck` (decision 2), and it reports by itself. Amended by [ADR 0060](0060-a-question-without-a-plan-and-a-cost-limit.md) on 2026-12-25: a Crewmate can also answer a question without a plan (decisions 1 and 2). Amended by [ADR 0061](0061-room-and-the-limit-of-the-subscription.md) on 2026-12-27: a Crewmate can also be `queued` (decision 2). Amended by [ADR 0062](0062-the-runner-works-several-plans-at-once.md) on 2026-12-28: the Change review, its fix sessions and the session for the pull request are still no Crewmates, but wait for room and count in it like one (decision 1).

## Context

After an Approval the runner ([ADR 0037](0037-the-runner.md)) starts a Claude Code session for each Task, but the sessions had no name a person sees. The Desktop app showed a Task as held by the developer, with `claude-code` beside it: nothing said that an agent of its own did the work, what it did, or that it went quiet. Only the tasks tab of the TUI showed its log. The maintainer did not know who did the work.

## Decision

1. **The name.** A **Crewmate** is an agent that does one piece of work the First mate gave it, in one kept session and one worktree of its own. Today that work is always one Task of an approved plan that the runner started. The Runner is the mechanism behind it, not an agent. The Grill, write-plan, a thread turn, the plan check, the Change review with its fixes and the session that opens the pull request are steps of `bfc`, not Crewmates. The TUI, the Desktop app and the First mate use the word.
2. **`bfc crew status` and `bfc crew log`** read what the runner keeps in the clone. They write nothing and start no `gh`. A Crewmate is `<Short ID>/T-<n>`; it is `working`, `interrupted`, `paused`, `blocked` or `completed`. It is known only in the clone that ran it, as every file of the runner. `status` is not part of `bfc work`: the last activity changes all the time, so each look of the app would find a change and run the full command, which may ask GitHub.
3. **Quiet is a mark, not a verdict.** A working Crewmate whose log did not change for 20 minutes is marked with since when. Nothing stops it: it may wait for one long command. New lines of the log have their time.
4. **A session shows only after a click.** The Desktop app shows the Crewmates above the First mate's text box while one works, as a line that branches along the `after:` lines of the Tasks, with at most the last step of each. A click opens the session in a sheet, which grows while it works. Nobody has to watch it (`STRATEGY.md`).
5. **The First mate asks `status` first.** It may run both commands, which only read ([ADR 0051](0051-what-a-session-starts-with.md)), and its skill sends it to `log` only when `status` does not answer, because every output stays in its conversation.

## Considered options

- **The last activity in `bfc work --json`.** Not chosen, see decision 2.
- **The app reads the log files itself.** Not chosen: the app reaches plans only through `bfc … --json` ([ADR 0027](0027-desktop-review-app.md)), and the TUI and the app would each have a reader.
- **`bfc crew log` that stays open and follows the file.** Not chosen: a process for each open sheet must be ended by someone. The app asks with an offset instead, and closing the sheet ends it.
- **Stop a quiet Crewmate.** Not chosen: a long test run looks the same.
- **Scenes and figures for the Crewmates.** Rejected by the maintainer on the prototype of #330.

## Consequences

- The last report of a Crewmate is the first line of the latest Handoff of its Task until #325 adds reports.
- The log has no output of a tool, so the sheet shows what the agent called, not what came back.
- An older `bfc` does not know `crew`; the app then shows no Crewmates and no error.
- Steering and stopping from the app (#324), reports that wake the First mate (#325), a Crewmate for a question (#326) and how many run at once (#323) are still to come.
