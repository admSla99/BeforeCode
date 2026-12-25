# ADR 0060: A Crewmate answers a question without a plan, and each has a cost limit

Date: 2026-12-25. Status: accepted. Decided by the maintainer in #312 and in plan bfc-1716 (#326), the last slice of #312 that adds something new. Amends [ADR 0051](0051-what-a-session-starts-with.md), decision 3 (a mistake in the personal file stops Crewmates), [ADR 0055](0055-crewmates.md), decision 2, [ADR 0057](0057-steer-and-stop-a-crewmate.md), decision 3 (words do not start one at its limit), and [ADR 0058](0058-crewmates-report.md), decision 7 (the report `limit`).

## Context

Nothing limited what one Crewmate may cost: a session that goes round in circles is paid for until somebody looks.

Claude Code ends a process at `--max-budget-usd`. Tried with 2.1.358 (`internal/agent/claude/testdata/README.md`): it looks after each request to the model, so the last one goes over the limit; the turn reports its usage and an error of its own; `--resume` goes on where it stopped; and the limit counts one process, not the session, so a resumed session gets all of it again.

## Decision

1. **One limit for each Crewmate, set by the developer.** `bfc config set crewmate.max_cost 5` is in dollars, positive and with at most two decimals. It is a key of the role `crewmate` in the personal file alone: it says what one developer wants to spend, not what the team relies on. Without it there is no limit.
2. **`bfc` adds up the turns.** What a Crewmate cost, over all its sessions and Claims in this clone, is in a file beside its others that outlives the Claim; otherwise a Blocked Task would get a new limit with each answer. Each process gets only what is left, and none starts with nothing left. A changed limit counts from the next process.
3. **At the limit the Crewmate is stopped, by `limit`.** That is no failure and not stuck: its Claim, session, worktree, changes and unread words stay, nothing is retried or Blocked, and the other Tasks go on. `bfc` writes a report of the kind `limit` with what it cost. It wakes nobody, because the First mate could do nothing; its next turn is told.
4. **Only the developer allows more.** Words are refused while nothing is left, also from the developer, and name the way on. `bfc crew allow <ID> [<dollars>]` allows more, by default the limit once more, and starts the Crewmate again. It refuses to run in any agent, as `bfc config set` does. What is allowed counts from what the Crewmate cost, so that the last request over the limit does not eat it up. A higher `max_cost`, or none, frees it too: then words start it again.
5. **When the personal file cannot be read, no Crewmate starts**, and `bfc run status` names the file and the mistake. ADR 0051 let no mistake in that file stop a Task. A limit that silently does not hold is worse.

## Considered options

- **Give each process the whole limit.** Rejected: every answer, word and merge conflict would start it anew.
- **Block the Task at the limit.** Not chosen: the Claim and the session would be given up for something that only needs a yes.
- **A limit in the team's file.** Not chosen: see decision 1.
- **A limit for a plan or a day.** Not chosen here; each Crewmate has one, and the usage log has the sums.

## Consequences

- A Crewmate can cost at most one request to the model more than its limit.
- A turn that ends without saying what it used, such as a process that was killed, is not counted: `bfc` does not know its cost.
- The cost is at the list prices of the API, also when a subscription pays, as in the usage log ([ADR 0050](0050-usage-stays-in-the-clone.md)).
- A Crewmate that reached the limit in the request after its report `done` is stopped too, and goes on once more is allowed.
