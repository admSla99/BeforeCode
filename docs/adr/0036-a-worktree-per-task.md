# ADR 0036: Each Task that bfc runs gets a worktree of its own

Date: the day it merges. Status: accepted; where a worktree lies is amended by [ADR 0048](0048-worktrees-outside-the-git-directory.md), because Claude Code refuses writes beneath `.git`, and [ADR 0060](0060-a-question-without-a-plan-and-a-cost-limit.md) adds the worktree of a question, which has no branch. Decided by the maintainer after a Grill of the questions in #215. Amends [ADR 0025](0025-agent-starts-the-plan.md) for the runs that `bfc` starts; ADR 0025 still holds for the pasted Implementation prompt.

## Context

An implementation runs in the developer's own checkout today. `i` on the tasks tab starts `claude -p` there, and the agent runs `bfc start`, which switches the current branch ([ADR 0020](0020-implement-from-the-tui.md), ADR 0025). Two Tasks cannot run at once, a run changes the files the developer is editing, and a wrong command reaches everything in that checkout. The roadmap (#207) asks for a small blast radius: an agent that can damage only its own Task.

## Decision

- Every Task that `bfc` runs (`i` on the tasks tab and the runner of [ADR 0037](0037-the-runner.md)) gets its own git worktree at `.git/beforecode/worktrees/<Short ID>/T-<n>`, on the branch `<plan branch>--T-<n>`, created from the plan branch. The plan branch is the branch `bfc start` names today.
- `bfc` creates the worktree when it claims the Task for a run, and removes it with its branch after the Task's commits are merged into the plan branch. A Task released without `--done` (Paused) keeps its worktree and branch, so the next run continues there.
- The Task's commits reach the plan branch through an in-memory merge (`git merge-tree --write-tree`, `commit-tree`, `update-ref`), as the sync of the plans ref does ([ADR 0004](0004-sync-merge-and-retry.md)). The plan branch needs no worktree, and the developer's working tree, index and current branch are never touched.
- When a worktree has the plan branch checked out, the merge waits: the Task stays completed and unmerged, and the tasks tab says which checkout holds the branch.
- A merge conflict releases the Task with a Handoff that names the conflicting files. Its worktree stays for the next run. ([ADR 0058](0058-crewmates-report.md) amends this on 2026-12-24: the session of the Task first gets one more turn to resolve them.)
- The pasted Implementation prompt (`p`) keeps working in the developer's own session and checkout, as ADR 0025 describes: the developer watches that agent.
- The pull request is opened from the plan branch after every Task is merged into it ([ADR 0021](0021-run-opens-the-pull-request.md), [ADR 0040](0040-a-change-review-before-the-pull-request.md)).
- `bfc worktree list` and `bfc worktree remove` (#216) show and remove the worktrees of a plan, and the edit hook refuses an edit outside the session's worktree (#218).

## Considered options

- **The developer's checkout, as today.** No isolation and one Task at a time. Kept only for `p`, where a person watches.
- **One worktree per plan.** The developer's checkout is safe, but the Tasks of a plan still run one after another and share one blast radius.
- **One worktree per Task (chosen).** Tasks that [ADR 0038](0038-tasks-wait-with-after.md) lets run together work on separate files and branches, and a wrong command reaches one Task.

## Consequences

- One checkout per running Task on disk. The worktrees live under `.git/`, so they are never committed and the developer's `git status` does not list them; the Go module and build caches are shared.
- The first build of each Task runs in a fresh checkout and may take longer.
- `bfc doctor` reports worktrees whose Task is completed or whose plan is closed, and offers to remove them.
- `docs/design.md` describes where a run works; the settled decisions in `AGENTS.md` say that runs started by `bfc` work in a worktree per Task.
