## Context

Issue #325, the fourth slice of #312, on top of `bfc-nkp3` (ADR 0057). Read in the code of `main` at d09e8dd. The issue and #312 hold the maintainer's decisions.

What is there today:

- A session of a Task ends and `runTask` (`cmd/bfc/implementwork.go`) reads what it left. A commit and a clean worktree are merged. An error, no commit, uncommitted changes or a merge conflict release the Task with a Handoff of an agent, which is at once an item under Blocked in the Inbox (`core.BlockedItems`). A Question named in the Handoff does the same (ADR 0047).
- `bfc firstmate wake` compares the plans with the snapshot of the last turn. Nothing of a crewmate is in it. A wake that starts no turn does not save the snapshot (ADR 0056).
- The Desktop app wakes when a repository opens and after a sync with changes. It reads `bfc crew status --json` every 5 seconds, only with the focus.
- A stopped crewmate keeps its Claim, session and worktree, and words resume it, with or without a live runner (ADR 0057). A stuck one can use the same files.

Decided by the maintainer on this plan (2026-12-24), narrower than AC-2 of the issue:

- A report `done` does not wake the First mate. It wakes once when the whole plan is finished: every Task is merged and the runner ended the plan as `finished`, after the Change review and the pull request. `stuck` and `decision` wake at once.
- With the app closed a stuck crewmate waits for it, and a session without a report is asked once. Both as below.

Decided here, not grilled:

- A stuck crewmate keeps its Claim, session and worktree while it waits for the First mate. It has no Handoff yet, so nothing is in the Inbox.
- The First mate gets one turn. When that turn ends and it said nothing to the crewmate, `bfc` itself makes the Task Blocked. So "this is the developer's decision" needs no command, and a wake that forgets it loses nothing.
- The attempt counts for one Claim: an answer, a retry or any other new Claim gives a new one, and so do words of the developer.
- A clone without a First mate (no snapshot in `.git/beforecode/firstmate`: neither the Desktop app nor `bfc firstmate` ever ran in it) has nobody to wake. There a stuck Task is Blocked at once, as today.
- With a First mate and the app closed, a stuck crewmate waits until the app opens. `bfc work`, the TUI and `bfc crew status` say so, and the developer can steer it from there.
- "Without a report" is asked once: before a session counts as stuck because it did not report, or left uncommitted changes or no commit, `bfc` sends it back once with what is missing. This costs a short turn of a session that has its context, not a turn of the First mate.

## Approach

**The report.** `bfc crew report <done|stuck|decision> [-m <text>]`, text from stdin without `-m`. It finds the Task from the mark of its own session (`BFC_RUN`), and refuses to run anywhere else. `decision` takes the Question with `--option` and `--recommend`, as `bfc ask` does. It writes `T-<n>.reports/<ULID>.json` beside the runner's other files, with the kind, the text, the options, the Claim and the time, and the runner writes it into the session's log. The last report of a turn counts. Reports are never rewritten or deleted by age.

`taskPrompt` tells a crewmate to end each turn with a report, and no longer to hand the Task off or ask when it cannot go on. In a session of a Task `bfc handoff` is refused and names `bfc crew report`. `bfc ask` stays, for a departure from the plan. The `implement-task` skill keeps its steps for an agent that a developer runs.

**What the runner does when a session ended**, under `stateMu` as today, unless it was stopped or interrupted:

1. An error of the session: `bfc` writes a report `stuck` with the error.
2. `done`: with a clean worktree and a commit, merge. The First mate is told of the report only after the merge, and it does not wake for it.
3. No report, or `done` with uncommitted changes or no commit: send the session back once for each Claim. Then `stuck`.
4. `stuck` or `decision`: when a First mate is there and the attempt is not used, write the mark `T-<n>.stuck.json` (the report and the Claim) and leave the Task as it is. Else make it Blocked.

**Blocked** is what it is today, so the Inbox, the answer and the stronger model work without a change. For `stuck`, `bfc` releases the Task with a Handoff of an agent that has the report. For `decision` it first records the Question to the plan author and names its ULID in the Handoff. This is one function, called by the runner and by `bfc firstmate`, under the lock of the Task.

**Words.** `bfc crew steer` starts a stuck crewmate again as a stopped one: it removes the mark and wakes the runner. Words of the First mate to a stuck one use the attempt (`T-<n>.helped`, with the Claim); words of the developer remove that file. In a wake the First mate can steer only a stuck crewmate whose attempt is not used. In a turn with a message of the developer it steers as today.

**The First mate.** The snapshot also has the reports it was told of. A new report `stuck` or `decision` wakes, and so does a plan that the runner of this clone finished since the last turn, once for each plan; whoever authors the plan, because the crewmates are of this clone. A report `done` alone does not wake; the next turn is told of it. The changes list each new report with the crewmate, the kind and the text. All that are there at the start of a turn are told in that turn. After the turn succeeded, and before the snapshot is saved, `bfc` makes each Task Blocked whose stuck report was told and whose mark is still there. A turn that failed changes nothing, and the next one is told again.

The skill says: for a stuck crewmate, read its report and at most the tail of its log, then say once how to go on, when the plan, the Grill or the code answers it. When only the developer can decide, say nothing to it and do not ask with `bfc ask`: `bfc` puts it in the Inbox. Never widen the Task. Tell the developer in one sentence. The skill and `bfc prime firstmate` stay within 8 kB.

**A conflict.** When the merge into the plan branch conflicts and the Task is claimed, the runner sends the session back once with the files and the plan branch: run `git merge <plan branch>`, resolve, run the checks again with `bfc evidence run`, commit, report. The merge is tried again only with a reading made after the conflict; `report done --no-checks "<reason>"` replaces it. A second conflict, or no new reading, is a report `stuck` of `bfc` with the files. The First mate is not woken for the first conflict. A Task that a person completed has no session, so it reports as today.

**What shows.** `bfc crew status` has the state `stuck`. A plan whose other Tasks cannot go on has the phase `stuck`, which waits on nobody while the attempt is open and names `bfc crew steer`. The runner ends when only stopped and stuck crewmates are left. `bfc crew status --json` gets `report`, the ID and kind of the newest one of each crewmate, and `finished`, the plans that the runner finished, each with when, documented in `docs/design.md`; the TUI shows the state in the tasks tab.

**The Desktop app** reads the crewmates also without the focus while the runner works a plan or a crewmate is stuck, every 15 seconds. When a report `stuck` or `decision` is new to it, or a plan became finished, it queues one wake; the queue already joins wakes. It does not try the same report or finished plan twice, so a turn that fails does not repeat without end. The panel and the sheet show `stuck` as "Waits for the First mate". With an older `bfc`, which has no `report`, nothing changes.

## Affected areas

- `cmd/bfc`: `implementwork.go`, `implement.go`, `crew.go`, `crewsteer.go`, `crewwords.go`, a new `crewreport.go`, `handoff.go`, `firstmate.go`, `firstmatesnapshot.go`, `run*.go`, `work.go`, and their tests.
- `internal/core/phase.go`, the tasks tab in `internal/tui`.
- `desktop/src/main` (`crew.ts`, `service.ts`), `desktop/src/shared`, the panel and the sheet, `desktop/README.md`.
- The `firstmate` skill in both places, ADR 0058, notes in ADR 0037, 0044, 0047, 0055, 0056 and 0057, `CONTEXT.md` (**Crewmate**, **Blocked**, **Wake**, new **Report**), `AGENTS.md` (pointers only), `docs/design.md`, `docs/guide.md`.

## Out of scope

- A retry on a stronger model without a person's press; the ladder of ADR 0041 does not change.
- The Change review, the session that opens the pull request, the Grill and the plan check: they are not crewmates and do not report.
- Waiting for the reset of the subscription (#323): a session that ends for that reason is stuck here.
- Crewmates for a question, and `bfc crew close` (#326).
- What an agent that a developer runs with the pasted prompt does: it still uses `bfc handoff` and `bfc ask`.
- Notifications of the system, and steering in the TUI.
- `STRATEGY.md`, the format of the Plans ref and the config version.

## Tasks

- T-1: Add `bfc crew report`, the prompt and the refusal of `bfc handoff` in a crewmate's session, the runner's part (sending back once, the stuck mark, Blocked without a First mate), the state and phase `stuck` with the words that end it, and the TUI. Write ADR 0058, `CONTEXT.md` and the JSON in `docs/design.md`. Tests first.
  after: none
- T-2: Send a merge conflict back to its crewmate once, and merge again only with new Evidence. Write it in ADR 0058 and `docs/guide.md`. Tests first.
  after: T-1
- T-3: Let reports wake the First mate, count its one attempt, make the Task Blocked after a turn that did not help, limit steering in a wake, and write the skill, the notes in the older ADRs, `AGENTS.md` and `docs/guide.md`. Tests first.
  after: T-2
- T-4: Let the Desktop app wake for a new report, also without the focus, show `stuck` in the panel and the sheet, and update `desktop/README.md`. Tests first.
  after: T-1

## Acceptance criteria

- AC-1: In a crewmate's session `bfc crew report done`, `stuck` and `decision` each write one report and exit 0. In the developer's terminal, in the First mate's session and in any other session they write nothing and exit non-zero. In a crewmate's session `bfc handoff` writes nothing and its error names `bfc crew report`.
- AC-2: A session that ends without a report, or reports `done` with uncommitted changes or without a commit, gets exactly one more turn that says what is missing. When that turn does not repair it, the crewmate is `stuck` with a report that says why. A session that ends with an error is `stuck` with the error, without that extra turn. A stopped or interrupted one is neither.
- AC-3: A stuck crewmate keeps its Claim, session, worktree and uncommitted changes, has no Handoff and is not in the Inbox. Independent Tasks go on, no Change review and no pull request start, and it stays stuck after the runner ends and after `bfc run <id>`.
- AC-4: With a new report `stuck` or `decision` `bfc firstmate wake` starts one turn whose prompt has the crewmate, the kind and the text; with three of them it starts one turn with all three; a second wake after it prints `{"woke":false}`. With only reports `done` it prints `{"woke":false}` while the plan is not finished, and starts exactly one turn, told of all of them, once the runner finished the plan.
- AC-5: While the Desktop app is closed the runner goes on with the other Tasks. When it opens, one turn is told of every report since the last one.
- AC-6: When the First mate steers a stuck crewmate, its session resumes in the same worktree with these words. When it is stuck again under the same Claim, no second attempt is offered: the Task is Blocked and has exactly one item in the Inbox.
- AC-7: When the turn that was told of a stuck report ends without words to the crewmate, the Task is Blocked with the report as its Handoff. For `decision` the Question is recorded once, to the plan author, with its options and the recommended one; its answer starts the runner as before. When the turn fails, nothing changes and the next wake is told again.
- AC-8: In a wake `bfc crew steer` is refused for a crewmate that is not stuck and for one whose attempt is used, and says why. In a turn that answers the developer it works as before. Words of the developer to a stuck crewmate resume it and give the First mate a new attempt.
- AC-9: In a clone where neither the Desktop app nor `bfc firstmate` ever ran, a stuck crewmate is Blocked at once, with one item in the Inbox, and no crewmate waits.
- AC-10: Two Tasks that change the same line: the second one's session gets one more turn that names the conflicting files and the plan branch. When it resolves them and records a new reading, the Task is merged, its Handoff has the new reading, and the First mate was not woken for the conflict.
- AC-11: A second conflict, or a report `done` after the conflict without a new reading or `--no-checks`, does not merge and makes the crewmate stuck with the files in the report.
- AC-12: A stuck or Blocked Task never runs on another model by itself. The stronger model is offered on the Blocked Task as before and only a person's press starts it; the First mate's `bfc` cannot.
- AC-13: The Desktop app queues one wake for a new report `stuck` or `decision`, or for a finished plan, within 20 seconds without the focus, one for several, none for a report `done`, and none again for the same report after a turn that failed. A stuck crewmate shows "Waits for the First mate" in the panel and the sheet and takes words there. With an older `bfc` there is no wake for reports and no error.
- AC-14: `bfc crew status`, `bfc work` and the tasks tab of the TUI name a stuck crewmate, that it waits for the First mate, and the command that says something to it.
- AC-15: The prompt of the First mate tells it to help a stuck crewmate once, never to widen the Task, and to leave a decision of the developer to `bfc`; `bfc prime firstmate` stays within 8 kB.
- AC-16: Before the merge, once by hand with the real Claude Code and the Desktop app, in a throwaway repository whose plan the maintainer approves: a crewmate that needs a fact from the plan is helped by the First mate and finishes; one that needs a decision ends as one Question in the Inbox and finishes after the answer; and a conflict of two Tasks is resolved by the crewmate. The pull request has the lines of the logs.
