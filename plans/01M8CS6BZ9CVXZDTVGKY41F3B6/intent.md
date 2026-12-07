---
title: "Implement an approved plan without running bfc start by hand"
labels: [tui, agent]
---

## Problem

The tasks tab of the plan detail starts the implementation of a plan: `p` copies the Implementation prompt for an interactive Claude Code session, and `i` runs it non-interactively with `claude -p`, which works every open or Paused Task and opens the pull request at the end (bfc-k11a, ADR 0020; bfc-k4m7, ADR 0021). Both are offered only for the Current plan. On any other approved plan the tab says `run bfc start <id> first`, and the person leaves the TUI, runs `bfc start <id>` in a terminal, comes back and only then presses `p` or `i`.

That step is the bottleneck. Opening Claude Code and pasting the prompt is fine, because the person then watches what the agent does. Switching to the plan's branch is pure routine: `bfc start` always picks the same branch (the local one with the Short ID, else the remote's, else a new `<Short ID>-<slug>`), and the person has already said which plan they want by pressing `p` or `i` on it.

ADR 0020 decision 4 rejected "offer the prompt for any approved plan and let the agent run `bfc start`", because `bfc start` switches the branch, which only the person decides (ADR 0009). This plan revisits that decision: pressing `p` or `i` on a plan, after a confirmation that names the branch, is the person's explicit request.

## Who it is for

- The developer who wants an approved plan implemented now and does not want to leave `bfc` to switch branches first.
- Teammates, indirectly: the work still lands on the one shared branch of the plan, so a second person who starts it joins the same branch.

## Possible approaches

1. **The prompt starts the plan.** `p` and `i` are offered on every approved or in-progress plan with an open or Paused Task, not only the Current plan. When the plan is not the Current plan, the prompt's first step is `bfc start <id>`; the `implement-task` skill already allows `bfc start` when the user asked to work on that plan. `i`'s confirmation says that the run switches to the branch it names. Smallest change; the agent switches the branch of the checkout it runs in.
2. **The TUI starts the plan.** The tasks tab offers a key that runs `bfc start <id>` (through the same code as the CLI, after a confirmation that names the branch), and then offers `p` and `i` as today. The person stays in `bfc`; the prompts do not change.
3. **A worktree for the plan.** `bfc start --worktree` (or the `i` run itself) checks out the plan's branch in a separate worktree, for example under `.git/beforecode/worktrees/<Short ID>`, and the run works there. Every worktree has its own HEAD and so its own Current plan (ADR 0009), so the person's checkout, branch and uncommitted changes stay as they are. Fits `i` well; for `p` the person opens Claude Code in that directory. A step toward the worktrees of the phase 4 Build screen.

1 and 2 can be combined; 3 can come on top of either for `i`.

## Questions for the Grill

- Which approach, and whether `p` and `i` follow the same one.
- Uncommitted changes in the person's checkout: carry them along as `git switch` does, refuse, or use a worktree.
- Where a worktree lives, who removes it, and what the TUI shows about it.
- Whether the confirmation of `i` names the branch only, or also says whether it is new, the remote's or local.
- A new branch: `bfc start` never pushes; the run already pushes the code branch before the pull request (ADR 0021). Is that enough, or should the first Handoff push it.

## How we know it worked

- On an approved plan that is not the Current plan, the tasks tab offers `p` and `i` without `run bfc start <id> first`.
- Pasting the copied prompt into a fresh Claude Code session started on another branch makes the plan the Current plan and the agent claims its first Task, without any command from the person.
- `i` on such a plan works its Tasks on the plan's branch (the one `bfc start` would pick) and records the Claims and Handoffs, without any command from the person beyond the confirmation.
- The branch is switched only after the person pressed `p` or `i` on that plan and, for `i`, confirmed; the confirmation names the branch.
- When git refuses the switch, nothing changes and the person sees why.
- `bfc start` behaves as before when run by hand.

## Out of scope

- Starting the implementation automatically when a plan becomes `approved`, with an on/off switch (the earlier subject of this plan). It can be a later plan that reuses this one.
- Harnesses other than Claude Code (phase 4).
- Several agents working Tasks of one plan in parallel.
- Merging the pull request or marking the plan `done` automatically.
- Running implementation in GitHub Actions or any other remote service (ADR 0015).
