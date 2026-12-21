# ADR 0048: The worktrees of Tasks live outside the git directory

Date: the day it merges. Status: accepted. Amends [ADR 0036](0036-a-worktree-per-task.md) and [ADR 0040](0040-a-change-review-before-the-pull-request.md) on where a worktree lies; everything else they decide still holds.

## Context

ADR 0036 put each Task's worktree at `.git/beforecode/worktrees/<Short ID>/T-<n>`. Claude Code treats every path beneath a `.git` directory as protected: in a `claude -p` session in the `acceptEdits` mode that `bfc` uses, it refuses the write ("Claude requested permissions to edit … which is a sensitive file"), from `Write` and `Edit` and from a shell redirect alike. `permissions.allow` rules cannot lift that, because the check runs before them; only the `bypassPermissions` mode would, and it drops every other check too. A manual run of `bfc run` with real Claude Code showed the result: both Tasks of a plan handed off Paused without writing a file. The tests did not see it, because the fake Claude Code did not refuse.

## Decision

- The worktree of a Task lies at `<base>/<name>-<hash>/<Short ID>/T-<n>`, and the Change review's at `<base>/<name>-<hash>/<Short ID>/review`. `<base>` is `~/.beforecode/worktrees`, or the directory that `BFC_WORKTREES` names; `<name>` is the directory of the clone (of a bare repository, its name without `.git`); `<hash>` is the first 8 hex digits of the SHA-256 of the clone's git common directory, so two clones of the same name never share a directory. `store.WorktreesRoot` computes it from the common directory alone, so the edit hook needs no extra git start.
- The branch, the in-memory merge, the removal and everything else of ADR 0036 stay as they are. `git worktree list` of the clone still knows each worktree, so `bfc worktree list`, `remove`, `prune` and `bfc doctor` find them there.
- A worktree an older `bfc` made beneath `.git` is still listed, removed and pruned. Before a session runs in one, `bfc` moves it to its new place with `git worktree move`, which keeps its branch, commits and uncommitted changes: the runner before the session of the Task (its log says so), `bfc worktree add` before it prints the path, and the Change review before it reuses the review's worktree. A session ID of the old place is not resumed by Claude Code in the new one, so the runner starts a new session briefed with the Task's Handoffs, as for any failed resume.
- The edit hook knows a worktree of `bfc` by its place beneath the worktrees root of its clone (or beneath `.git`, for an older one), and an edit of a file in one from another checkout still needs a plan, as it did when the worktrees lay inside the repository's `.git`.
- The run state (`.git/beforecode/run/`), the Evidence files and the other local files of `bfc` stay beneath `.git`: `bfc` writes them, never the agent.
- The fake Claude Code of the tests refuses to run its tool command in a working directory beneath `.git`, as Claude Code does, so the tests of the runner fail if a worktree goes back there.

## Considered options

- **Grant the path to Claude Code.** An allow rule does not reach protected paths; `bypassPermissions` lifts every check of the session, not only this one.
- **A directory in the developer's checkout,** such as `.claude/worktrees/`, which Claude Code exempts for its own worktrees. The developer's `git status`, editors and searches would see every Task's checkout, and it ties the place to one harness.
- **A directory beside the clone.** It writes outside the clone into a directory `bfc` does not own, which may be shared or not writable.
- **A directory of `bfc` in the home directory, per clone (chosen).** Nothing appears in the developer's checkout or beside it, no `.git` lies on the path, and `BFC_WORKTREES` moves it where a person wants it.

## Consequences

- Deleting a clone without `bfc worktree prune` leaves its worktrees under `~/.beforecode/worktrees/<name>-<hash>/`; they are plain directories a person can delete.
- Moving a clone breaks the links of its worktrees as it does for any git worktree; `git worktree repair` mends them, and the worktrees root of the moved clone is a new one.
- `docs/design.md` and `docs/guide.md` name the new place.
