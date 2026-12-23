## Context

Issue #327. The fix rounds of the Change review (ADR 0040) do not work without a person.

The cause, read in the code of `main` at 410ab2b: `reviewFixTask` (`cmd/bfc/changereview.go`) gives the session the tools and the permission mode of a Task, but no `BFC_RUN`. So `bfc hook shell` takes it for a developer's own session and returns without a decision. Three things follow:

- Nothing allows its commands beyond the short list of `implementTools`, so `npm ci` and `node --check` wait for an approval. `git add` is on that list and was held all the same.
- No verdict of it is in `gate.log`.
- The shell gate does not hold for it: a force push or a path outside the worktree is not refused by `bfc`. This makes the fix also one of safety.

`sessionKind` (`cmd/bfc/words.go`) already refuses it a Gate, because the adapter marks every session it starts (`claude.StartedEnv`); that must stay so.

A mark alone is not enough: `runShellHook` answers `allow` only when the mark is a Task's (`taskMark`), because an allow overrides the tool list of the session, which the thread, check and pull-request sessions must keep (ADR 0022, 0035).

Assumed, not grilled: the mark is `<Short ID>/review-fix`, the name of its role.

## Approach

- `reviewFixTask` sets `BFC_RUN=<Short ID>/review-fix`.
- The shell hook answers `allow` for a command that passes when the session works on a Task or is the fix session. One function says which marks these are, so that a new kind of session gets no allow by accident.
- The advice at the end of a refusal tells a Task's session to release its Task. The fix session has none: it is told to leave the finding, and to say in its last answer which command was refused and why.
- `fixPrompt` stays as it is, also its ban on a push.
- ADR 0042, `CONTEXT.md` (Shell gate), `docs/design.md` and `docs/guide.md` name the fix session beside a Task where they say whose commands are allowed.

## Affected areas

- `cmd/bfc/changereview.go`, `cmd/bfc/hookshell.go`, the comment of `runMark` in `cmd/bfc/agent.go`.
- `cmd/bfc/hookshell_test.go`, `cmd/bfc/changereview_test.go`.
- `docs/adr/0042-a-gate-on-shell-commands.md`, `CONTEXT.md`, `docs/design.md`, `docs/guide.md`.

## Out of scope

- The tools, model, effort and number of the fix rounds.
- A mark for the reviewer's session: it has a short list of commands that only read.
- What the shell gate refuses, and `gate.allow`.
- The environment that sessions inherit from npm (#328).

## Tasks

- T-1: Mark the fix session, let the shell hook allow what passes for it as for a Task, give it its own advice on a refusal, and update the documents. Tests first. Do the run of AC-6 and open the pull request with `Closes #327`.

## Acceptance criteria

- AC-1: The fix session is started with `BFC_RUN=<Short ID>/review-fix`, also when `bfc review` runs inside another session that has a `BFC_RUN` of its own.
- AC-2: With that mark `bfc hook shell` answers `allow` for `npm ci`, `go test ./...`, `node --check x.mjs`, `git add a.go` and `git commit -m x`.
- AC-3: With that mark it refuses what it refuses a Task: a force push, a push to the default branch, a Gate, a path outside the worktree, and `curl` without an entry in `gate.allow`. The refusal does not speak of releasing a Task.
- AC-4: Each verdict of a fix session is a line in `gate.log` with the session `<Short ID>/review-fix`.
- AC-5: With the marks of the thread, the check and the pull request the hook still gives a command that passes neither an allow nor a denial, and a session with an unknown mark gets no allow. A Gate with `--words` still refuses in the fix session.
- AC-6: In a test repository, with the real Claude Code and the hooks of `bfc setup claude`, a Change review with a blocking finding ends in a commit of the fix session, its merge and a second round without a person. The pull request has the lines of `gate.log` and the rounds.
