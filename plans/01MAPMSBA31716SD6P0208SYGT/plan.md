## Context

Issue #326, the last slice of #312 that adds something new, on top of `bfc-g5ya` (ADR 0058). Read in the code of `main` at d8ae1ed. #312 holds the maintainer's decisions and links the sources in Infinitary.

What is there today:

- A crewmate is always a Task: `bfc crew` finds it by the runner's files under `.git/beforecode/run/<Short ID>/T-<n>.*` and by its Claim. Words, stop, reports and the log are these files (`crewwords.go`, `crewsteer.go`, `crewreport.go`), each reached by a pair (Short ID, Task).
- The edit hook blocks every edit without an approved plan, and knows a worktree of `bfc` by its path (`bfcWorktree` in `hook.go`). The shell gate allows commands outright only to a Task and the fix session (`allowedMark`).
- The First mate wakes for the reports of the crewmates of a plan (`gatherReports`, `CrewReader.news`).
- Only the roles `firstmate`, `grill`, `write-plan` and `thread` have personal settings. A Task never reads the personal file (ADR 0051).

Tried with Claude Code 2.1.358 and haiku, `--max-budget-usd`:

- At the limit the result has `subtype: error_max_budget_usd`, the usage of the turn, and exit status 1. The limit is looked at after a request to the model, so the last one goes over it: $0.00099 with a limit of $0.0004. A tool call of that request may not have run.
- `--resume` with a higher limit went on where it stopped.
- **The limit counts one process, not the session.** A resumed session that had cost $0.0012 ran on under a limit of $0.001. So `bfc` itself must add up the turns and give each process only what is left.

Decided in #312: one kind of crewmate for changes and answers; a change still needs a plan; no fixed number; the developer sets the limit in the Settings of the app; reports stay on disk.

Decided here, not grilled:

- One limit holds for every crewmate, of a Task or a question. It is only personal: it says what one developer wants to spend, not what the team relies on.
- What a Task cost counts over all its Claims and sessions in the clone; otherwise a Blocked Task would get a new limit with each answer.
- At the limit the crewmate is `stopped`, by `limit`. This waits on the developer, not on the First mate, who could do nothing.
- Each crewmate for a question is a process of its own that ends with its turn, not work of the runner: the runner schedules Tasks of plans. `run.parallel` does not count them until #323 replaces it.
- The First mate starts one only on words of the developer in this turn, which `bfc` checks as for a Gate. So no wake starts one.
- An answered one stays open, so that the developer can ask further, and closes by itself after 7 days without activity, because its worktree takes room on the disk (the maintainer, 2026-12-25). One that is stopped, stuck or interrupted is not finished, so `bfc` only reminds of it.

## Approach

**The limit.** `bfc config set crewmate.max_cost 5` sets dollars for each crewmate: a positive number with at most two decimals. It is a key of the new role `crewmate` in the personal file alone. `bfc` keeps for each crewmate what its turns cost and what the developer allowed on top, in a file beside its others that outlives the Claim. Before each process it reads both and passes what is left as `--max-budget-usd` (a new field of `agent.Task`); with nothing left it starts none. A changed limit counts from the next process. The adapter gives the error of a used-up limit its own cause, so that `runTask` takes it neither for a failure nor for stuck.

At the limit the crewmate gets the mark of `bfc crew stop` with `by: limit`: Claim, session, worktree, changes and unread words stay, other Tasks go on, and `bfc` writes a report of the kind `limit` with what was spent. That report wakes nobody; the next turn of the First mate is told. Words are refused while nothing is left, from both senders, and name the way on. `bfc crew allow <ID> [<dollars>]` allows more, by default the limit once more, and starts it again. It refuses to run in any agent, as `bfc config set` does. A higher `max_cost`, or none, frees it too: then words start it again.

When the personal file cannot be read, no crewmate starts and the message names the file. This departs from ADR 0051, where a mistake in it stops no Task: a limit that silently does not hold is worse.

**A crewmate for a question.** `bfc crew spawn --goal "<one sentence>" --words "<the developer's words>" [--plan <id>]` makes the ID `crew-<4 characters>`, starts a detached process as `spawnRunner` does, prints the ID and returns. The process fetches (when that fails it goes on and says so in the prompt), makes a worktree `crew/<ID>` under the worktrees root with a detached HEAD at the default branch as the remote has it, or at the branch of the plan, runs the session with the words channel of ADR 0057 and ends with the turn. It keeps a lock with a heartbeat like the runner's, so a dead one shows as interrupted. Its files lie in `.git/beforecode/run/crew/`: with the pair (`crew`, ID) the words, stop, reports and log work as for a Task. None of it is in the Plans ref.

Its states are `working`, `stopped`, `stuck`, `interrupted` and `answered`. Words to any but a working one resume its session in the same worktree, also after an answer. `bfc crew status` lists them after the Tasks, in JSON as a list `questions` of its own, so that an older app is not confused. `bfc crew show <ID>` prints the goal, the words, the state, the cost and every report whole, also after closing; `status --all` lists the closed ones too. `bfc crew close <ID>` removes the worktree with everything in it and keeps the other files; it refuses a working one. The developer and the First mate may run `spawn` and `close`. `bfc sync`, which the app and the TUI run all the time, and `spawn` close each answered one whose last activity is more than 7 days old, as `close` does, and say so in one line; a failure, such as a file in use, stops neither and is tried again later. `bfc doctor` names the unfinished ones without activity for 7 days and worktrees that belong to none.

**The report.** `bfc crew report answer --sure <high|medium|low>` with the text: the answer first, then `## Evidence` (paths, commands, a reproduction) and `## Not checked`. `bfc` refuses it without both headings. `stuck` is as for a Task; `done` and `decision` are refused there, and `answer` for a Task. A turn without a report is sent back once, then `bfc` writes `stuck`. The prompt says that the worktree is a laboratory which goes away: what matters must be in the report.

**Nothing ships.** The session has the mark `BFC_RUN=crew/<ID>` and is gated and allowed like a Task's, with a harder rule that `gate.allow` cannot lift: no `git commit`, no `git push`, no `gh` except to read, nothing that publishes, and of `bfc` only what reads and `bfc crew report`. Its list of tools leaves the same out, for a repository without the hooks. The edit hook lets it edit without a plan, only inside its worktree. As in ADR 0042 this stops mistakes, not a script that hides a command.

**The role `crewmate`**: the tools of a Task, effort medium, the project's skills, rtk as for a Task, and the first of `claude.models`. It works for one developer, so its keys can be personal. In the team's file it needs config version 13. The usage log names the crewmate of each line.

**The First mate** gets `crew spawn`, `close` and `show`, not `allow`. `answer` and `stuck` wake it, with the whole report. It tells the developer the answer and how sure it is in a few sentences, and offers a plan when a change should follow. It helps a stuck one once, as for a Task; when it does not, the crewmate stays stuck and the First mate says why. Its skill says when to start one (a command or a longer look is needed, and no plan and no short read answers it), never to use one for a change, and to close it when the developer goes on to something else.

**The app** shows them in the panel under the plans, one line each with the goal, the state and the last step, without the branching line. The sheet has the goal, the words and the newest report on top, then the session, the text box, Stop and Close. A crewmate at its limit, also of a Task, has the colour of what waits for you, says what it cost, and has a button that allows the limit once more and names the amount. The panel stays while a question is open. `CrewReader` wakes the First mate for a new `answer` or `stuck`.

**Documents.** ADR 0060 amends ADR 0003, 0036, 0042, 0050, 0051, 0055, 0057 and 0058; `CONTEXT.md` (**Crewmate**, **Report**, **Role**, **Personal setting**, **Shell gate**, **Wake**), `AGENTS.md`, `docs/design.md`, `docs/guide.md` and `desktop/README.md` follow. #313 then only adds the field.

## Affected areas

- `internal/agent`, `internal/agent/claude`: the limit of a process and its cause.
- `internal/config`: the role `crewmate`, the key `max_cost`, version 13.
- `internal/shellgate`, `cmd/bfc/hook.go`, `cmd/bfc/hookshell.go`.
- `internal/store/taskworktree.go`, `internal/doctor/worktrees.go`.
- `cmd/bfc`: `crew*.go` and new files beside them, the command of `bfc sync`, `implementwork.go`, `roles.go`, `usagelog.go`, `config.go`, `firstmate.go`, `firstmatesnapshot.go`, `work.go`.
- `desktop/src`: `shared/`, `main/crew.ts`, `renderer/src/lib/crew.ts`, `views/CrewPanel.tsx`, `views/CrewSheet.tsx`, the fake `bfc` of the tests.
- The `firstmate` skill in both places and the documents above.

## Out of scope

- The field for the limit in the Settings of the app (#313).
- How many run at once, room on the computer, and the reset of the subscription (#323).
- A limit for sessions that are not crewmates, such as the Grill or the Change review, and one for a plan or a day.
- Turning the worktree of a question into the change of a plan.
- Web search by default; a developer can add it with `bfc config set crewmate.tools`.
- Starting a question from the TUI, or in the app other than through the First mate.

## Tasks

- T-1: Give every crewmate of a Task a cost limit: the field of the adapter with its cause, the role `crewmate` with `max_cost`, the sum of the turns, the stop at the limit, `bfc crew allow`, and what `bfc crew status`, `bfc work` and the TUI say of it. Start ADR 0060. Tests first.
  after: none
- T-2: Make the place where nothing ships: the worktree with a detached HEAD, the rule of the shell gate, the edit hook, the settings of the role with config version 13, and `bfc doctor`. Tests first.
  after: T-1
- T-3: Add `bfc crew spawn`, `show` and `close`, the report `answer`, and status, log, steer, stop and the limit for a question; describe the JSON in `docs/design.md`. Tests first.
  after: T-2
- T-4: Let the First mate start, read and close one, check the developer's words, wake for its reports, and write its skill, `CONTEXT.md`, `AGENTS.md` and `docs/guide.md`. Tests first.
  after: T-3
- T-5: Show the questions and the limit in the panel and the sheet of the app, wake for new reports, and update `desktop/README.md`. Tests first.
  after: T-3

## Acceptance criteria

- AC-1: `bfc crew spawn` prints an ID and returns within 5 seconds while the crewmate starts in the background. No plan, Claim or Approval is made or needed. Without a goal or words, or with a goal of more than one line, it refuses and starts nothing.
- AC-2: The worktree is at the newest commit of the default branch on the remote, or of the branch of `--plan`. The crewmate can edit and run there. An edit or a command that names a path outside it is refused, and the developer's checkout, index and branch are unchanged.
- AC-3: `git commit`, `git push`, `gh pr create` and a `bfc` command that writes a plan are refused in its session, also when `gate.allow` lists them and behind `rtk`. After the run the clone has no new branch and the Plans ref no new commit.
- AC-4: `bfc crew report answer` without `--sure`, `## Evidence` or `## Not checked` is refused and says what is missing. A turn without a report gets one more turn, then the crewmate is stuck.
- AC-5: `bfc crew show` prints every report whole, also after `bfc crew close`, which removes the worktree with its changes. `close` refuses a working crewmate. No code deletes a report by age.
- AC-6: Words to a working one are read in its turn; words to one that is answered, stopped, stuck or interrupted resume its session in the same worktree. Words to a closed one are refused. `bfc crew stop` ends the turn and its command within 10 seconds.
- AC-7: The First mate starts one only with words that stand in the developer's message of that turn; in a wake `spawn` is refused. No crewmate and no other agent can run `spawn`, `close` or `allow`, and the First mate cannot run `allow`.
- AC-8: `answer` and `stuck` wake the First mate once each, with the whole report, also when the app has no focus. The developer gets the answer and how sure it is in at most a few sentences. For "fix it" the First mate offers a plan and starts no crewmate.
- AC-9: `bfc usage --by role` shows these sessions as `crewmate` and those of Tasks as `task`. `bfc config` shows the role with the layer of each value. A team file with the role needs version 13; one of an older version stays valid.
- AC-10: `max_cost` holds for the sum of all processes, sessions and Claims of one crewmate, of a Task and of a question: a resumed session gets only what is left. It takes a positive amount with at most two decimals and refuses anything else. Without a value no session gets a limit.
- AC-11: At the limit the crewmate is stopped by `limit`, with Claim, session, worktree, uncommitted changes and unread words kept; its report has what it cost; other Tasks go on; and nothing is retried or Blocked. It spent at most one request to the model more than allowed.
- AC-12: Words and `bfc run <id>` do not start a crewmate at its limit, and the refusal names `bfc crew allow`. After `allow`, or after the developer raised the limit and says something to it, it goes on in the same session.
- AC-13: With a personal file that cannot be read, no crewmate starts, and `bfc run status` or `spawn` names the file and the mistake.
- AC-14: The app shows each open question once, with its goal, state, last step and newest report, and does it all with the keyboard: say something, Stop, Close. At the limit it shows the cost and allows more with one button that names the amount. With an older `bfc` there is no error and nothing of it shows.
- AC-15: With the real Claude Code, in a throwaway repository with a local bare remote: a question that needs a command is asked through the app, answered by a crewmate and told by the First mate; and a crewmate with a tiny limit stops, is allowed more and finishes. The pull request has the lines of the logs.
- AC-16: An answered crewmate without activity for more than 7 days is closed by the next `bfc sync` or `spawn`: its worktree is gone and its reports stay. One at 6 days, and one of any age that is working, stopped, stuck or interrupted, stays, and `bfc doctor` names the unfinished ones after 7 days.
