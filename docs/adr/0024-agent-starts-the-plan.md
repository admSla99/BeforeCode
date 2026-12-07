# ADR 0024: The agent runs `bfc start` when the person starts the implementation from the tasks tab

Date: 2026-12-07. Status: accepted. Decided by the maintainer in plan bfc-cvxz. Supersedes ADR 0020 decision 4.

## Context

The tasks tab of the plan detail starts the implementation of a plan: `p` copies the Implementation prompt and `i` runs the run prompt with `claude -p` (ADR 0020, ADR 0021). Both were offered only on the Current plan. On any other approved plan the tab said `run bfc start <id> first`: the person left `bfc`, ran `bfc start <id>` in a terminal, came back and pressed `p` or `i`. `bfc start` always picks the same branch for a plan (the local one with the Short ID, else the remote's, else a new `<Short ID>-<slug>`), and the person has already named the plan by pressing `p` or `i` on it. ADR 0020 had rejected letting the agent run `bfc start`, because only the person decides to switch the branch (ADR 0009).

## Decision

1. **`p` and `i` on every plan that may be implemented.** `core.CheckImplement` allows an agent on a plan that is `approved` or `in-progress` with an open or Paused Task, started by a person; the Current plan is no longer part of the rule. Pressing `p` or `i` on a plan is the person's explicit request to work on it, which ADR 0009 requires before the branch changes.
2. **The prompt starts the plan.** Both prompts begin with one step: when `bfc prime` does not name the plan as the Current plan, run `bfc start <id>`. The step is a condition, so the same text works on the Current plan and after the person switched by hand. The `implement-task` skill's step 1 says the same: the Implementation prompt is the user's request to work on the plan it names.
3. **The screen names the branch.** On a plan that is not the Current plan, `p` copies at once and says `implementation prompt copied; the agent switches to <branch> (<kind>)`, and the confirmation of `i` says `Switches to <branch> (<kind>) first.`. The branch and its kind (`local`, `from <remote>`, `new`) come from `planBranch` with what the clone knows, without a fetch, so opening the confirmation changes nothing. When several branches carry the Short ID, the tab offers neither key and shows `bfc start`'s error.
4. **`bfc start` refuses uncommitted changes inside an agent.** When it would switch the branch and the working tree has staged, modified, deleted or untracked files (`git status --porcelain`; ignored files do not count), `bfc start` run inside an agent exits with an error that names the plan and says to commit or stash the changes or ask the person; nothing is switched. The prompts and the skill tell the agent to stop and tell the person then. On the plan's own branch `bfc start` succeeds as before, and run by a person it carries the changes as `git switch` does.
5. **A new branch is pushed at once.** When `bfc start` created the branch, the agent pushes it with the `git push -u` command `bfc start` printed, before anything else, so a teammate who runs `bfc start` joins it. `bfc start` itself still never pushes.

## Considered options

- **A key on the tasks tab that runs `bfc start`**, then `p` and `i` as before. Not chosen: a second step for the person, where the agent already has `bfc start` and the person's request.
- **A separate worktree for the run**, so the person's checkout stays as it is. Not now: it needs a place for the worktree, cleanup and a way to show it; it fits the `Build` screen of phase 4.
- **Carry uncommitted changes along**, as `bfc start` does for a person. Rejected: the person's unrelated changes would land on the plan's branch without anyone looking.
- **The rule only in the instructions.** Rejected: `bfc start` is where every agent passes, also one not started from the TUI.

## Consequences

- An agent started from the tasks tab switches the branch of the checkout it runs in. The person sees which branch before the run (`i`) or in the notice (`p`).
- A Claim the person holds on the plan the checkout leaves stays, and shows in `bfc ready` and the Inbox as before.
- Whether the run switches the branch is information for the screen, not a refusal; `core.ErrNotCurrentPlan` is gone.
