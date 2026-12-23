## Context

Issue #303, part of #299. It amends ADR 0042. The gate is `cmd/bfc/hookshell.go`, its lexer `internal/shellgate`. This plan replaces the issue's approach, which kept the model and added rules around it.

Decided by the maintainer on 2026-12-23: the gate must be simpler and use fewer tokens.

Why no model:

- An agent may already write any code in its worktree with the Edit tool and run it with `go test`, and no model judges that. A model that reads only the command line guards one door of an open house.
- In the manual run 30 commands went to the model, and none of them was dangerous.
- ADR 0011 and ADR 0042 guard against mistakes of an agent, not against one that tries to get around the gate. A list does that.

What it gives up: a harmful command that is not on the list runs, for example from a script. The worktree, the refused paths outside it, the Change review and the pull request that a person merges are what is left against it.

## Approach

The gate has two steps instead of three:

1. **Always refused**, as today: a force push, a push to the default branch, a write to `refs/beforecode/` other than through `bfc`, a Gate, and a path outside the worktree.
2. **Refused unless `gate.allow` lists it**, new, in one table in `internal/shellgate`:

| Group | Commands |
| --- | --- |
| Sends or loads over the network | `curl`, `wget`, `ssh`, `scp`, `sftp`, `rsync`, `nc`; every other `git push`; `gh`, except to view, list or show a status |
| Changes the machine | `sudo`, `powershell`, `pwsh`, `cmd`, `reg`, `setx`, `taskkill`, `pkill`, `killall`; `git config` with `--global` or `--system`; an install with `npm` and `-g` |
| Changes what the clone shares with the developer | `git stash`, `git clean`, `git gc`, `git update-ref`, `git worktree`, `git remote` and `git branch`, except to show or list |
| Publishes | `npm publish`, `cargo publish`, `docker push` |

Everything else runs at once. The session that opens the pull request may also run `gh pr create`.

The gate reads each command of a line as it does today for the first step: also behind `env` or `NAME=value`, in `bash -c "…"` and in `bfc evidence run --`. A refusal names the command, its group and the entry of `gate.allow` that would permit it, which only a pull request to the config can add.

The reviewer goes away with its prompt, its timeout and its reading of the plan and the Questions. `gate.allow` now lists exceptions to the table and is empty by default; a list that a repository has today stays valid. `gate.model` stays a valid key, so that no new config version is needed; it does nothing, and `bfc doctor` says to remove it.

## Affected areas

- `internal/shellgate`, `cmd/bfc/hookshell.go`, `internal/config/config.go`, `internal/doctor`.
- `.beforecode/config.yaml` of this repository: `gate.model` goes.
- `docs/adr/0042-a-gate-on-shell-commands.md`, `docs/design.md`, `docs/guide.md`, `CONTEXT.md` (**Shell gate**), the line on the shell gate in `AGENTS.md`.

## Out of scope

- Any change to what step 1 refuses.
- Commands that a script or a program starts.
- The First mate's list of commands, and the tool lists of the check, thread and pull-request sessions.
- Removing the key `gate.model`, which needs a new config version.

## Tasks

- T-1: Add the table to `internal/shellgate`, use it as step 2 of the gate and remove the reviewer and its tests. Tests first.
- T-2: Give `gate.allow` its new meaning and default, let `bfc doctor` report `gate.model`, and update this repository's config, ADR 0042, `AGENTS.md`, `CONTEXT.md` and the docs. Tests first. Do the real run of AC-8 and open the pull request with `Closes #303`.

## Acceptance criteria

- AC-1: The gate starts no Claude Code for any command.
- AC-2: Each command of the table is refused, alone, joined with others, behind `env` and `NAME=value`, in `bash -c` and in `bfc evidence run --`. The refusal names the command, its group and the `gate.allow` entry.
- AC-3: The forms of `git` and `gh` that only show or list run at once, among them `git branch -a`, `git remote -v`, `git stash list` and `gh pr view`.
- AC-4: Of the 43 commands of the manual run, kept as a test fixture without personal data, 42 run at once. The one refused names a path outside the worktree, as it was then.
- AC-5: Every existing test of the fixed denials, of paths outside the worktree and of sessions that `bfc` did not start passes unchanged. The tests of the reviewer are removed with it; approving this plan approves that.
- AC-6: An entry in the default branch's `gate.allow` lets a command of the table run, and never one of step 1. A change of the config in the worktree changes nothing.
- AC-7: A config with `gate.model` loads as before, and `bfc doctor` warns that it does nothing. The pull-request session can still run `gh pr create`, and no other session can.
- AC-8: A real run of a plan with one Task in a test repository ends with a completed Task, and its `gate.log` has no verdict of a model.
- AC-9: The pull request says how many lines of code outside the tests went and came; fewer remain than before.
