# ADR 0042: A gate on the shell commands of the sessions bfc starts

Date: 2026-12-17. Status: accepted. Decided by the maintainer after a Grill of the questions in #255. Amends the PreToolUse hook of [ADR 0011](0011-gates-for-people-and-the-edit-hook.md).

## Context

The edit hook blocks `Edit`, `Write`, `MultiEdit` and `NotebookEdit`; Bash is not blocked (`docs/design.md`). An agent that nobody watches ([ADR 0037](0037-the-runner.md)) can force-push, write to `refs/beforecode/`, delete files outside its worktree or pipe a download into a shell, and nobody sees it until later. A worktree per Task ([ADR 0036](0036-a-worktree-per-task.md)) limits what an edit reaches, not what a command reaches.

## Decision

- `bfc setup claude` adds a second PreToolUse hook, on `Bash`: `bfc hook shell`. It applies only to the sessions `bfc` starts (the runner, `i`, the Change review, the plan check, answers in a Thread), which `bfc` marks with `BFC_RUN=<Short ID>/T-<n>` in their environment. A developer's own Claude Code session follows its own permission settings.
- Each command passes three steps, in order:
  1. **Fixed denials**, which no model and no config can allow: force pushes, pushes to the default branch, writes to `refs/beforecode/` other than through `bfc`, Gates (already refused inside an agent by ADR 0011), and commands that name paths outside the session's worktree.
  2. **`gate.allow`** in `.beforecode/config.yaml`: command prefixes that run at once. The default list is `bfc`, `git status`, `git diff`, `git log`, `git show`, `git add`, `git commit`, `go build`, `go vet` and `go test`; a repository's own list replaces it. A command runs at once only when every part of it, split at `;`, `&`, `&&`, `||`, `|` and newlines (the `&` of `2>&1` is a redirection, not a split), starts with a listed prefix, and it has no `$()`, backticks or output redirection; any other command goes to step 3. The gate reads `gate.allow` and `gate.model` from a committed copy the session cannot change, such as the default branch's `.beforecode/config.yaml`, never from the session's worktree.
  3. **The reviewer model** for every other command: `claude -p` on `gate.model` (by default the first model of `claude.models` ([ADR 0041](0041-a-stronger-model-for-a-blocked-task.md)), else Claude Code's default) with the command, its working directory, the Task's text and the plan's acceptance criteria. It answers allow or deny, with a reason. An error, no answer within 20 seconds, or an answer it cannot read denies the command: the gate fails closed.
- A denied command returns its reason to the agent, with the instruction not to reach the same effect another way. An agent that cannot go on without it releases its Task without `--done`; the Task is Blocked in the Inbox with the command and the reason.
- Every verdict is logged in `.git/beforecode/run/<Short ID>/gate.log`: the command, the step that decided, the verdict and its reason.

## Considered options

- **Fixed rules only.** Misses every harmful command nobody listed.
- **Ask a person.** Nobody watches an unattended run.
- **The reviewer model on every command.** Every `go test` waits seconds and costs a call.
- **Fixed denials, an allow list, then the reviewer model (chosen).** Known commands run at once, unknown ones get a second opinion, and the worst ones are never allowed.

## Consequences

- A command in `gate.allow` always runs, even where the reviewer model would deny it.
- Each command outside the list waits a few seconds and costs one call on a small model.
- `gate.allow` and `gate.model` come with the next config version.
- `docs/design.md` no longer says that Bash is not blocked for sessions `bfc` starts; the settled decisions in `AGENTS.md` name the shell gate.
- The reviewer's prompt is a prompt `bfc` serves, which track F (#236) measures.
- Slice: the hook gates the shell commands of the sessions `bfc` starts. It needs the adapter's `Model` from ADR 0041.
