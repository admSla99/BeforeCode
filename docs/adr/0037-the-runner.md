# ADR 0037: The runner: a background process per clone that implements approved plans and ends itself

Date: 2026-12-17. Status: accepted. Decided by the maintainer after a Grill of the questions in #220. Amends [ADR 0008](0008-agents-use-the-cli.md) and [ADR 0020](0020-implement-from-the-tui.md) for the runner only. Amended by [ADR 0057](0057-steer-and-stop-a-crewmate.md) on 2026-12-24: the runner passes words to the sessions of its Tasks, gives a session one more turn for words that came as it ended, and keeps the Claim of a Crewmate that was stopped until words start it again. Amended by [ADR 0058](0058-crewmates-report.md) on 2026-12-24: the session of a Task ends with a report, not with `bfc handoff`; one that cannot go on keeps its Claim and waits for the First mate, and a merge conflict goes back to it once. Amended by [ADR 0061](0061-room-and-the-limit-of-the-subscription.md) on 2026-12-27: `run.parallel` limits nothing any more, a session starts when the computer has room, and work waits at the limit of the subscription. Amended by [ADR 0062](0062-the-runner-works-several-plans-at-once.md) on 2026-12-28: the one runner works all its plans at once, and a new one goes on with those the last one left.

## Context

`i` on the tasks tab runs one `claude -p` for the whole plan as a child of the TUI, and closing the TUI ends the run (ADR 0020, which rejected "a detached process that outlives the TUI"). There is no daemon (ADR 0008). The roadmap (#207) wants an approved plan to reach a finished pull request while nobody watches, with independent Tasks running at the same time ([ADR 0038](0038-tasks-wait-with-after.md)). The developer will also talk to one agent (track G), which has to start that work without a terminal of its own.

## Decision

- `bfc run <id>` implements an `approved` or `in-progress` plan. It claims the next Task whose `after:` Tasks are completed and merged (ADR 0038), starts `claude -p` in that Task's worktree ([ADR 0036](0036-a-worktree-per-task.md)) with the Implementation prompt of that one Task, waits for its Handoff, merges the Task into the plan branch, and goes on until every Task is completed. Then it runs the Change review ([ADR 0040](0040-a-change-review-before-the-pull-request.md)); when the review passes, a last session opens the pull request ([ADR 0021](0021-run-opens-the-pull-request.md)).
- At most `run.parallel` Task sessions run at once, 2 by default.
- `bfc run <id> --background` detaches: the runner outlives the terminal, the TUI and the session that started it. `i` on the tasks tab starts it this way. The one agent the developer talks to (track G) starts it the same way, as a `bfc` command, once a person has approved the plan. A runner never starts on a draft or on a plan in review.
- One runner per clone. A lock in `.git/beforecode/run/` holds it. `bfc run <id>` while a runner is alive hands the plan to that runner and exits. The runner ends itself when none of its plans has a Task it can run.
- The runner runs only the Claims it made. A Claim made in another clone shows on the tasks tab as running elsewhere; its holder releases it with `bfc handoff`.
- `bfc run stop <id>` stops the sessions of one plan: each running Task is released with a Handoff that says it was stopped. `bfc run status` (also with `--json`) lists the plans and Tasks the runner works on.
- An interrupted run (the machine slept, the process died) continues on the next start of the runner: each of its Claims without a Handoff resumes in the same worktree with `claude -p --resume <session>`; the session ID lives in `.git/beforecode/run/`, as the Grill keeps its own. When `--resume` fails, the runner starts a new session with the same prompt and the Task's Handoffs.
- Each session gets narrow permissions: `--permission-mode acceptEdits`, the tools `bfc` allows today for `i`, the edit hook ([ADR 0011](0011-gates-for-people-and-the-edit-hook.md), #218) and the shell gate ([ADR 0042](0042-a-gate-on-shell-commands.md)).
- A Task its agent cannot finish is released without `--done`, with a Question to the plan author (#224). It is a Blocked Task in the Inbox, where a person may also retry it on a stronger model ([ADR 0041](0041-a-stronger-model-for-a-blocked-task.md)). Other Tasks keep running.
- The runner takes no Gate: every session runs inside an agent, where `bfc` refuses Gates (ADR 0011). It writes nothing to GitHub except the pull request that ADR 0021 already lets the agent open.

## Considered options

- **A child of the TUI, as today.** The run ends with the window, so a plan does not finish while nobody watches.
- **A daemon per machine, or a server.** ADR 0008 holds: no service to install, start or keep running.
- **A background process per clone that ends itself (chosen).** Nothing runs when there is nothing to do, and nothing needs to be installed beyond `bfc`.

## Consequences

- ADR 0008 now reads: no daemon and no server; a runner that `bfc run --background` starts and that ends itself is not a daemon. ADR 0020's rejection of a detached process no longer holds for `i`. The settled decisions in `AGENTS.md` and `docs/design.md` say so.
- Each session writes its log to `.git/beforecode/run/<Short ID>/T-<n>.log`; the tasks tab shows each Task's run (#225).
- A runner on a laptop stops when the laptop sleeps or shuts down. The next `bfc run <id>` resumes it, and the tasks tab offers to.
- `CONTEXT.md` gains **Runner** (this process) and **Blocked**: a Paused Task whose Handoff names an open Question to the plan author or a denied shell command, or a plan whose Change review still has blocking Review findings after its last fix round. Both show in the Inbox and wait on a person.
- `bfc run` is #222, parallel Tasks are #223, and a blocked agent asking the author is #224.
