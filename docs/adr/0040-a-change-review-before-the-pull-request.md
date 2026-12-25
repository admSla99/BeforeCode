# ADR 0040: A Change review before the pull request

Date: the day it merges. Status: accepted. Decided by the maintainer after a Grill of the questions in #230. Adds a file type to the plans ref of [ADR 0013](0013-data-format-v2.md); the data format stays v2. Amended by [ADR 0059](0059-commands-behind-rtk.md) on 2026-12-25: the reviewer runs with permission mode `dontAsk` and reads the diff past `rtk`.

## Context

The plan check ([ADR 0015](0015-plan-check-locally-on-request.md), [ADR 0023, required and automatic plan check](0023-required-and-automatic-plan-check.md)) reads a pull request against the plan's acceptance criteria after the pull request exists. Nothing reads the code itself, independently of the agent that wrote it, before a person sees it. A runner that nobody watches ([ADR 0037](0037-the-runner.md)) needs that second reading. "Review round" already names the time a plan is in review (`CONTEXT.md`), so this one is called a Change review.

## Decision

- After the last Task is merged into the plan branch and before the pull request, the runner runs a Change review; `bfc review <id>` (#231) runs one by hand, for example after a pasted implementation.
- The reviewer is a new `claude -p` session that never saw the work, with read-only tools (`Read`, `Grep`, `Glob`, `bfc show` and `git diff`, `git log`, `git show`, `git range-diff`), on the strongest model of `claude.models` ([ADR 0041](0041-a-stronger-model-for-a-blocked-task.md)); without that list it uses the model the Tasks ran on. It reads `plan.md` with its acceptance criteria, the Handoffs with their Evidence ([ADR 0039](0039-evidence-in-a-handoff.md)) and the diff of the plan branch against its base.
- It returns Review findings, each `blocking` or `advice`, with a file and line where it can. Its verdict is stored as `reviews/<ULID>.md` in the plan's directory of the plans ref, append-only like Handoffs.
- A Change review with only advice passes. The advice is shown with the plan before merge (#234).
- Blocking Review findings start a fix session in a worktree of the plan branch (`.git/beforecode/worktrees/<Short ID>/review`, branch `<plan branch>--review`), which commits its fixes locally and is merged like a Task (ADR 0036). The next round reads only what changed since the commit it reviewed (`git range-diff` and `git diff`), with the previous round's Review findings.
- At most 3 fix rounds. When the third still leaves blocking Review findings, the plan is Blocked in the Inbox with the last round's Review findings, and a person decides.
- A passing Change review authorizes nothing: approving the plan and merging stay with people, and the plan check stays the last word on the acceptance criteria.

## Considered options

- **A review after each Task.** Costs one review per Task and misses how the Tasks fit together.
- **Only the plan check after the pull request, as today.** A person sees code that nobody else read.
- **The same model as the Tasks.** Cheaper, but a model tends to repeat its own blind spots.
- **Fix rounds without a limit.** Nobody watches the runner, so a disagreement could run all night.
- **One Change review per plan, on the strongest model, with at most 3 fix rounds (chosen).** The stronger reading is paid once per plan.

## Consequences

- `CONTEXT.md` gains **Change review** and **Review finding**, and says that a Review finding is not a Finding of the plan check.
- `bfc show` and `bfc show --json` list the Change reviews of a plan; the tasks tab shows the newest one.
- `bfc review --no-fix` is what the pasted prompt runs; a round whose answer cannot be read is recorded as `failed` and not counted.
- A Change review costs one session on the strongest model per round, at most four sessions per plan.
- `bfc review` is #231; rigor levels that may skip or deepen it are #232.
