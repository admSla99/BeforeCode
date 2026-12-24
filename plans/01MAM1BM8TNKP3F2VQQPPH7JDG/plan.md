## Context

Issue #324, the third slice of #312, on top of `bfc-hpc6` (ADR 0055). Read in the code of `main` at 40ef0ba.

What is there today:

- The Claude Code adapter (`internal/agent/claude`) gives the prompt as an argument. A session takes no input after that.
- A stop cancels the context, which kills the process of Claude Code. `bfc run stop` and `x` in the TUI then release the Task with a Handoff, and the record with the session goes.
- `runTask` resumes a Task whose Claim and record this clone still has, so a kept Claim with a mark is enough to continue later.

Tried with Claude Code 2.1.356 on Windows, `-p --input-format stream-json --output-format stream-json --replay-user-messages`:

- Words written to the input during a command are read when that command ends, in the same turn, and were followed. Claude Code then prints the message again with `isReplay` and the `uuid` that it was sent with: this says that it was read, not only received.
- Words that came just before the result were not lost: a second turn followed, with a `result` of its own, also after the input was closed. The process ends only when the input is closed.
- `control_request` with `interrupt` ended the turn at once and ended the running command. Killing the process left the command running: its script went on writing to the folder. After either, `--resume` knew what it had been doing.

Decided in #312: both the developer and the First mate steer and stop; words reach a running turn; a stopped crewmate keeps its session and work; words never change what was approved.

Decided here, not grilled:

- Words to a **completed** crewmate are refused, although the issue says a finished turn starts again: its change is merged and its worktree is gone. The error says that a different wish is an edit of the plan.
- Words to a **blocked** one are refused and name the open Question: its answer belongs in the plan (ADR 0047).
- A **paused** one has given its Task back. Words make the runner claim it again, with a new session that gets the Handoffs and the words, as after an answer.
- Only words start a stopped crewmate again. `bfc run <id>` leaves it stopped and says so. `bfc run stop` and `x` in the TUI still give the Task back.

## Approach

**The adapter.** `agent.Task` can carry a channel of words, each with an ID and a text. With it the adapter starts Claude Code with stream-json input, sends the prompt first, and passes on each of the words. A new kind of Event says that the words with an ID were read. After a `result` it closes the input unless words are still unread; `Run` ends with the process, as today. The usage of a second `result` in one process counts only its own turn, as for a resumed session. When the context is cancelled, a session with this input gets `interrupt` first, and is killed when it has not ended after 5 seconds. Only the sessions of Tasks use it; every other role starts as before.

**Words on disk.** `bfc crew steer <Short ID>/T-<n> [-m <text>]`, or the text on stdin, writes one file in `.git/beforecode/run/<Short ID>/T-<n>.words/`, named by a ULID, with the text, the time and the sender: `developer` or `firstmate`. The runner looks there as often as it looks for a stop, hands them to the session in order, and writes a line of the kind `words` with ID and sender to the log when they were read; then the file goes. Words that are still unread when the session ends are given in one more turn of it before anything is merged. The look before the merge and the writing of the words exclude each other, so no words are accepted for a Task that is being merged.

`steer` waits up to 5 seconds and says, also with `--json`, one of: `read`; `waiting` (it reads them when its command ends); `starting` (a stopped, interrupted or paused one goes on with them). For the last it starts the runner or hands it the plan, as `bfc reply` does; a live runner takes the Task up although it has already tried it in this run. All three exit with 0.

**Stop.** `bfc crew stop <Short ID>/T-<n>` ends the turn and marks the record of the Task as stopped, with who and when. Claim, session and worktree stay, the runner does not merge or release, and the other Tasks go on. The mark survives the end of the runner. A runner that has nothing left but stopped crewmates ends, and its message names them and `bfc crew steer`. Words take the mark away and resume the session. A stop for one that is interrupted sets only the mark; for any other state it is an error that names the state. When the session ended by itself first, the stop says that it came too late.

**Who may.** A person, and the First mate in its own session (`sessionKind`). Every other agent is refused, so no crewmate steers another. The words are not messages of the developer for a Gate (ADR 0049).

**What the crewmate is told.** The prompt of a Task says that words may come while it works, and each of them comes with its sender and this rule: they may say how to do the Task, not widen it or change an acceptance criterion. Asked for that, it does not do it, says so at once in one sentence and in its last answer, which becomes the Handoff, and goes on with the Task.

**What the First mate is told.** Its skill: pass on what the developer wants said to a crewmate; when the wish changes the scope or a criterion, do not steer but offer an edit of the plan; stop one when the developer asks or when it works against the plan, and say so. Its preset gets the two commands, whose text may come in a heredoc like that of `bfc edit`.

**What shows it.** `bfc crew status` has the state `stopped`, with `stopped_by`, and `bfc crew log --json` also lists the unread words. A plan whose work waits only for stopped crewmates waits on its author in `bfc work`, with `bfc crew steer` as the command. In the app the sheet of a crewmate gets a text box at its foot (Enter sends, Shift+Enter breaks the line) and Stop in its head, as in the prototype of #330. Sent words show at once, marked as unread until they are read, with "You" or "First mate". For a completed or blocked crewmate the box is replaced by one sentence that says why. The panel also stays while a crewmate is stopped, and marks it as waiting for the developer. The app sends the text exactly as typed. With a `bfc` that does not know `steer` the sheet has no box and no Stop.

**Documents.** A new ADR amends ADR 0055, 0037 and 0044; `CONTEXT.md` (**Crewmate**, **Runner**, **First mate**), `AGENTS.md`, `docs/design.md`, `docs/guide.md` and `desktop/README.md` follow.

## Affected areas

- `internal/agent`, `internal/agent/claude`.
- `cmd/bfc`: `crew.go` and new files beside it, `implementwork.go`, `implement.go`, `runstate.go`, `run.go`, `work.go`, `firstmate.go`; `internal/core/phase.go`.
- `desktop/src`: `shared/`, `main/`, `renderer/src/lib/crew.ts`, `views/CrewSheet.tsx`, `views/CrewPanel.tsx`, the fake `bfc` of the tests.
- The `firstmate` skill in both places and the documents above.

## Out of scope

- Steering in the TUI; `x` there keeps giving the Task back.
- Words to the Change review, its fix session, the Grill or the pull request session.
- Pictures and files with the words.
- `bfc` checking whether words widen a Task: the crewmate and the First mate judge that.
- Reports and wakes (#325), a cost limit (#326), how many run at once (#323).

## Tasks

- T-1: Let the adapter take words during a turn, say when they were read, count the usage of each turn, and end a turn with an interrupt before a kill. Tests first.
  after: none
- T-2: Add `bfc crew steer` and `bfc crew stop` with the words on disk, the stopped mark and the runner's part of both, the state in `bfc crew` and `bfc work`, and the rule in the prompt of a Task; describe the JSON in `docs/design.md`. Tests first.
  after: T-1
- T-3: Let the First mate use both, and write its skill, the ADR, `CONTEXT.md`, `AGENTS.md` and `docs/guide.md`. Tests first.
  after: T-2
- T-4: Add the text box, the unread words and Stop to the sheet, and the stopped crewmate to the panel, and update `desktop/README.md`. Tests first.
  after: T-2

## Acceptance criteria

- AC-1: Words to a working crewmate reach the session that runs, without a new process, and `bfc crew steer` says `read` or `waiting`. Two sent one after the other are read once each, in that order.
- AC-2: Words that arrive as the turn ends are read in one more turn before the Task is merged. Once the merge began, `steer` refuses. No words are accepted and then dropped.
- AC-3: `bfc crew stop` ends the turn within 10 seconds and the command that it ran too. The Task stays claimed, the session, the worktree and uncommitted changes stay, and there is no Handoff.
- AC-4: A stopped crewmate stays stopped when other Tasks end, when the runner ends and starts, and after `bfc run <id>`. Independent Tasks go on. No Change review and no pull request start while one is stopped.
- AC-5: Words to a stopped or interrupted crewmate resume its session in the same worktree with these words, whether or not a runner is alive. When the session cannot be resumed, a new one gets the Handoffs and the words. Words to a paused one claim its Task again.
- AC-6: Words to a completed or blocked crewmate, to one that this clone does not know, and empty words are refused with a sentence that says what to do instead, and nothing is written.
- AC-7: The First mate can run both commands, also with quotes, `$` and several lines in the text. In every other session that `bfc` started, and in a developer's own agent session, both refuse. Words to a crewmate do not let it take a Gate.
- AC-8: The prompt of a Task and each of the words say that they cannot widen the Task or change an acceptance criterion and what to do when asked; the skill of the First mate sends such a wish to an edit of the plan.
- AC-9: The log has one line for each of the words, with its text, sender and time, and `bfc crew log` prints it. `bfc crew log --json` lists the words not read yet.
- AC-10: `bfc usage` counts each turn once for a session with two results. A stopped session is in the usage log.
- AC-11: In the app, words sent from the sheet show at once as unread and turn into read words without a second line. A failure keeps the text in the box. Stop and sending work with the keyboard alone, and the box of the First mate gets none of it.
- AC-12: A stopped crewmate stays in the panel with who stopped it, and its plan is under "Waits for you" when only stopped crewmates are left. With an older `bfc` the sheet has neither the box nor Stop, and no error.
- AC-13: With the real Claude Code, in a throwaway repository with a plan of one tiny Task: words during a command change what the crewmate does; Stop ends the command; words after it finish the Task; and words that ask for more than the Task are not followed and are named in the Handoff. The pull request has the lines of the log.
