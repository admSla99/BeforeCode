# ADR 0060: A Crewmate answers a question without a plan, and each has a cost limit

Date: 2026-12-25. Status: accepted. Decided by the maintainer in #312 and in plan bfc-1716 (#326), the last slice of #312 that adds something new. Adds config version 13 to [ADR 0003](0003-config-file-v1.md). Amends [ADR 0036](0036-a-worktree-per-task.md) (a worktree without a branch), [ADR 0042](0042-a-gate-on-shell-commands.md) (a rule that no config lifts), [ADR 0050](0050-usage-stays-in-the-clone.md) (a line of the usage log names the Crewmate for a question), [ADR 0051](0051-what-a-session-starts-with.md), decision 3 (the role `crewmate`, and a mistake in the personal file stops Crewmates), [ADR 0055](0055-crewmates.md), decision 2, [ADR 0057](0057-steer-and-stop-a-crewmate.md), decision 3 (words do not start one at its limit), and [ADR 0058](0058-crewmates-report.md), decisions 1 and 7 (the reports `answer` and `limit`). Adds to what [ADR 0044](0044-the-first-mate.md) lets the First mate run. Amended by [ADR 0061](0061-room-and-the-limit-of-the-subscription.md) on 2026-12-27: questions wait for room too, before the Tasks (decision 9).

## Context

"Look at why CI fails" or "can we drop this package?" needs commands and a longer look, which the First mate cannot do. The only way was a plan with an Approval, for something that changes nothing.

Nothing limited what one Crewmate may cost: a session that goes round in circles is paid for until somebody looks.

Claude Code ends a process at `--max-budget-usd`. Tried with 2.1.358 (`internal/agent/claude/testdata/README.md`): it looks after each request to the model, so the last one goes over the limit; the turn reports its usage and an error of its own; `--resume` goes on where it stopped; and the limit counts one process, not the session, so a resumed session gets all of it again.

## Decision

1. **One limit for each Crewmate, set by the developer.** `bfc config set crewmate.max_cost 5` is in dollars, positive and with at most two decimals. It is a key of the role `crewmate` in the personal file alone: it says what one developer wants to spend, not what the team relies on. Without it there is no limit.
2. **`bfc` adds up the turns.** What a Crewmate cost, over all its sessions and Claims in this clone, is in a file beside its others that outlives the Claim; otherwise a Blocked Task would get a new limit with each answer. Each process gets only what is left, and none starts with nothing left. A changed limit counts from the next process. Its prompt says that the limit is no reason to stop: Claude Code shows a session its budget, and in runs with the real one a Crewmate stopped itself as stuck just before the limit, which waits for the First mate instead of the developer.
3. **At the limit the Crewmate is stopped, by `limit`.** That is no failure and not stuck: its Claim, session, worktree, changes and unread words stay, nothing is retried or Blocked, and the other Tasks go on. `bfc` writes a report of the kind `limit` with what it cost. It wakes nobody, because the First mate could do nothing; its next turn is told.
4. **Only the developer allows more.** Words are refused while nothing is left, also from the developer, and name the way on. `bfc crew allow <ID> [<dollars>]` allows more, by default the limit once more, and starts the Crewmate again. It refuses to run in any agent, as `bfc config set` does. What is allowed counts from what the Crewmate cost, so that the last request over the limit does not eat it up. A higher `max_cost`, or none, frees it too: then words start it again.
5. **When the personal file cannot be read, no Crewmate starts**, and `bfc run status` names the file and the mistake. ADR 0051 let no mistake in that file stop a Task. A limit that silently does not hold is worse.

6. **A question gets a laboratory.** Its worktree is `crew/<ID>` under the worktrees root ([ADR 0048](0048-worktrees-outside-the-git-directory.md)) with a detached HEAD, so there is no branch. The edit hook lets it edit there without a plan, and only there, because nothing leaves it.
7. **Nothing ships from it, and `gate.allow` cannot lift that.** The shell gate refuses a commit, a push, whatever makes or moves a branch of the clone, `gh` except to read, what publishes, and every `bfc` command but those that read and `bfc crew report`. HEAD stays detached, so that a merge to try something moves no branch. The session's own list of tools leaves the same out, for a repository without the hooks. As in ADR 0042 this stops mistakes, not a script that hides a command.
8. **Its role is `crewmate`**: the tools of a Task, effort medium, the project's skills, `rtk` as for a Task and the first of `claude.models`. It works for one developer, so its keys can be personal. In the team's file the role needs config version 13; a file without it stays valid in its version.

9. **`bfc crew spawn` starts a Crewmate for one question**, with the goal in one sentence and the developer's words, and no plan, Claim or Approval. Each is a process of its own that ends with its turn, not work of the runner, which schedules the Tasks of plans; `run.parallel` does not count it until #323. Its ID is `crew-<4 characters>`, and its files are those of a Task for the pair (`crew`, ID), so that words, stop, reports, log and limit are the same code. None of it is in the Plans ref.
10. **It ends each turn with the report `answer` or `stuck`.** An answer says how sure it is, comes first, and has the headings `## Evidence` and `## Not checked`; `bfc` refuses it otherwise. A turn without a report is sent back once. The prompt says that the worktree goes away, so what matters must be in the report.
11. **An answered one stays open, so that the developer can ask further, and closes by itself after 7 days** without activity, because its worktree takes room on the disk (the maintainer, 2026-12-25). `bfc sync` and `spawn` do that. One that is stopped, stuck or interrupted is not finished, so `bfc doctor` only names it. `bfc crew close` does it at once. Closing removes the worktree with every change and nothing else: reports, log and cost stay, and no code deletes a report by age.
12. **Only the worktree of a question can be removed this way.** The place follows from the ID alone, which has one form, and must be a worktree that git knows there. The files go before what git knows of them, so that a file in use leaves something to try again.

13. **The First mate starts, reads and closes one**, and never runs `allow`. It starts one only with whole sentences of the message that its turn answers, which `bfc` checks against its record ([ADR 0049](0049-gates-in-the-developers-words.md)), so no wake starts one. No other agent runs `spawn`, `close` or `allow`. For a change it offers a plan and starts none.
14. **A report `answer` or `stuck` wakes it once**, with the whole text. It tells the developer the answer and how sure it is. It helps a stuck one once; when it does not, the Crewmate stays stuck and the First mate says why, because there is no Task to make Blocked and no plan author to ask.

## Considered options

- **A Task without a plan for a question.** Rejected: a Claim, a branch and a merge for something that changes nothing.
- **Work of the runner.** Not chosen: it schedules Tasks after their `after:` lines, and a question would wait for them.
- **Turn the worktree of a question into the change.** Rejected: a change needs a plan (#312).

- **Give each process the whole limit.** Rejected: every answer, word and merge conflict would start it anew.
- **Block the Task at the limit.** Not chosen: the Claim and the session would be given up for something that only needs a yes.
- **A limit in the team's file.** Not chosen: see decision 1.
- **A limit for a plan or a day.** Not chosen here; each Crewmate has one, and the usage log has the sums.

## Consequences

- A Crewmate can cost at most one request to the model more than its limit.
- A turn that ends without saying what it used, such as a process that was killed, is not counted: `bfc` does not know its cost.
- The cost is at the list prices of the API, also when a subscription pays, as in the usage log ([ADR 0050](0050-usage-stays-in-the-clone.md)).
- A Crewmate that reached the limit in the request after its report `done` is stopped too, and goes on once more is allowed.
