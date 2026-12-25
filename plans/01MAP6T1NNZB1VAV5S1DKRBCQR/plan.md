## Context

Issue #341, which has the measurements. Read in the code of `main` at 3a2533b, with rtk 0.43.0 and Claude Code 2.1.356.

- rtk's PreToolUse hook gives Claude Code a changed command and no decision. `bfc hook shell` runs beside it and sees the command as the agent wrote it. Claude Code then matches the changed command against the session's tools.
- So a command runs when `bfc hook shell` allows it outright (a Task, the fix session, the First mate, in a repository with `bfc setup claude`), and is refused where only `--allowedTools` permits it.
- `shellgate` does not know rtk. `rtk git push --force` has the command name `rtk`, which no rule refuses, so a Task gets an outright allow.
- rtk runs a program that it does not know as it is: `rtk sh -c "…"`, `rtk bfc list`. `rtk proxy` runs its arguments, and splits a single one into words. `run`, `err`, `test` and `summary` give their arguments to a shell.
- rtk rewrites `cat`, `head` and `tail` to `rtk read`; `grep`, `wc`, `gh` and `git` keep their name behind `rtk`. It does not rewrite `bfc`, nor a command that starts with `RTK_DISABLED=1`.
- `rtk git diff` and `rtk git show` cut a long diff (398 of 3,607 changed lines for d09e8dd). `RTK_DISABLED` in the environment of the session does not help; as a prefix of the command it does, and without rtk the prefix has no effect. Claude Code permits such a command when the prefix stands in the list: `Bash(RTK_DISABLED=1 git diff:*)`. Tried with and without rtk.
- The review, the plan check and the pull request session name no permission mode, so they take the developer's own. With `auto` a rewritten command runs and the diff is cut; with `default` it is refused.

Decided by the maintainer (2026-12-25): always on, no setting; the Task, the fix session, the First mate and the pull request session get it; the review and the plan check get the whole diff, in this plan; rtk's own commands get no rules of their own; no model judges commands.

## Approach

**The gate sees the command behind rtk.** `shellgate` unwraps rtk where it unwraps `bfc evidence run --`, so the fixed denials, the table, `gate.allow` and the paths all judge the real command. It is plain code and uses no tokens.

- `rtk [-v…] [--ultra-compact] [--skip-env] <command>` is `<command>`; also `rtk.exe`, a path to it, and rtk behind rtk.
- `rtk proxy [--] <command>` is `<command>`. A single argument is read as a command line.
- `rtk run`, `err`, `test` and `summary`, also with `-c` and `--command=`, are read as a command line, as `sh -c` is.
- `rtk read` counts as `head`.
- Any other command of rtk's own, such as `rtk gain` or `rtk init`, is a command that no rule names: a Task runs it, the First mate does not.

**The First mate's list** is matched against the command behind `rtk` and `rtk proxy`, also for prefixes that the config adds. The forms that take a command line stay refused, as `sh -c` is.

**The lists of tools.** One function adds to each `Bash(<command>:*)` of a preset its `Bash(rtk <command>:*)`, and `Bash(rtk read:*)` for `cat`, `head` and `tail`. It serves the Task, the fix session, the First mate with the prefixes of its config, and the pull request session. This works without the hook and in any permission mode, and it does nothing where rtk is not installed. Not chosen: an outright allow by the hook for more sessions, because it overrides their list of tools (ADR 0042) and does not exist without `bfc setup claude`.

**The review and the plan check.** Their prompts tell them to write `git diff`, `git log` and `git show` with `RTK_DISABLED=1` before it, and their lists permit that form beside the plain one. Both run with permission mode `dontAsk`. A plain `git diff` that rtk rewrites is then refused and never cut, and the prompt says how to repeat it. Their other commands, such as `gh pr view` and `git fetch`, get the rtk form too.

This changes one thing for a developer whose own mode is `auto`: the reviewer and the plan check run only what their list permits, as ADR 0035 and ADR 0040 already say.

## Affected areas

- `internal/shellgate/shellgate.go` and its tests.
- `cmd/bfc`: `hookshell.go`, `firstmate.go`, `implement.go`, `implementwork.go`, `roles.go`, `changereview.go`, `checkturn.go`, and their tests.
- A new ADR 0059, with notes in ADR 0035, 0040, 0042 and 0051; `docs/design.md`, `docs/guide.md`; a pointer in `AGENTS.md`.

## Out of scope

- A setting, and rules for rtk's own commands.
- The Grill, write-plan and Discussion sessions: they run only `bfc`, which rtk does not rewrite.
- Other programs that rewrite commands.
- The developer's own Claude Code session, also when it runs the `plan-check` skill.
- What else rtk cuts for a Task or the First mate; shorter output is what it is for.
- The developer's Claude Code or rtk settings, and the config version.

## Tasks

- T-1: Unwrap rtk in `shellgate`, match the First mate's list behind it, and add the rtk forms to the lists of the Task, the fix session, the First mate and the pull request session. Write ADR 0059, the notes in ADR 0042 and 0051, `docs/design.md`, `docs/guide.md` and `AGENTS.md`. Tests first.
  after: none
- T-2: Give the review and the plan check the whole diff: the prefix in their prompts and lists, the rtk forms of their other commands, and `dontAsk`. Write it in ADR 0059, with notes in ADR 0035 and 0040. Then make the real run of AC-8. Tests first.
  after: T-1

## Acceptance criteria

- AC-1: In a Task's session `bfc hook shell` denies `rtk git push --force`, `rtk proxy git push --force`, `rtk proxy "git push --force"`, `rtk run -c "git push --force"`, `rtk err git push --force`, `rtk -v git push --force`, `rtk rtk git push --force`, `rtk bfc approve x`, `rtk proxy curl x`, `rtk sh -c "curl x"` and `rtk read ../x`, each with the rule of the command behind rtk.
- AC-2: In a Task's session `rtk git status`, `rtk proxy git log`, `rtk go test ./...`, `rtk read a.txt` and `rtk gain` are allowed, and an entry `git push` in `gate.allow` permits `rtk git push origin x` too.
- AC-3: The First mate may run `rtk git log`, `rtk proxy git log`, `rtk read a.txt`, `rtk grep x a.txt` and `rtk` before a prefix that its config adds. It is refused `rtk git push`, `rtk go test`, `rtk gain` and `rtk run -c "git log"`.
- AC-4: The sessions of a Task, the fix session, the First mate and the pull request are started with the rtk form of each Bash entry of their list, and with no other new entry except `Bash(rtk read:*)`.
- AC-5: The sessions of the Change review and the plan check are started with `dontAsk`. Their lists have `RTK_DISABLED=1` forms of `git diff`, `git log` and `git show` and no `rtk git diff`, `rtk git log` or `rtk git show`, and their prompts name the prefix.
- AC-6: The lists of the Grill, write-plan and Discussion sessions do not change, and there is no new config key.
- AC-7: The gate starts no model and no rtk process to judge a command.
- AC-8: A real run with Claude Code and rtk, in a throwaway repository with a local bare remote, once with and once without `bfc setup claude`, is recorded in a comment on the pull request. A Task runs `git status`, `git add` and `git commit`, the First mate runs `git log`, and a Change review of a diff that rtk cuts reads every changed line. The same review also runs without rtk on `PATH`.
