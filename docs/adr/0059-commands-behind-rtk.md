# ADR 0059: Commands behind rtk

Date: 2026-12-25. Status: accepted. Decided by the maintainer with plan bfc-zb1v (#341). Amends [ADR 0035](0035-required-and-automatic-plan-check.md) (decision 5), [ADR 0040](0040-a-change-review-before-the-pull-request.md), [ADR 0042](0042-a-gate-on-shell-commands.md) and decision 6 of [ADR 0051](0051-what-a-session-starts-with.md).

## Context

`rtk` runs a command and shortens its output before an agent reads it. A developer who uses it has a PreToolUse hook that rewrites `git status` to `rtk git status`, also in the sessions that `bfc` starts, which keep the developer's hooks (ADR 0051). Seen on 2026-12-25 with Claude Code 2.1.356 and rtk 0.43.0:

- Claude Code matches the rewritten command against the tools of the session. Where only that list permits a command, a Task and the First mate were refused all but `bfc`, and a Task got stuck. That is every repository without `bfc setup claude`. With it the gate allows what passes, but only to a Task, the fix session and the First mate.
- The gate sees the command as the agent wrote it. An agent that writes `rtk git push --force` itself passed, because no rule names `rtk`.
- rtk cuts a long diff: of d09e8dd `rtk git diff` shows 398 of 3,607 changed lines. The Change review and the plan check named no permission mode, so they had the developer's own. With `auto` the rewritten command ran and they judged a cut diff; with `default` it was refused.

## Decision

1. **`rtk <command>` is `<command>`** for the gate: for the fixed denials, the table, `gate.allow` and the paths. The options of rtk and `rtk proxy` are removed too. What stands behind `rtk run`, `err`, `test` and `summary` is read as a line for a shell, as that of `sh -c` is. `rtk read` counts as `head`. This is a comparison of words, as before: no model and no process of rtk.
2. **The First mate's list** is matched against the command behind `rtk` and `rtk proxy`, also for what the config adds. The forms that take a line for a shell stay refused to it, as `sh -c` is.
3. **The lists of tools** of a Task, the fix session, the First mate and the session that opens the pull request have `Bash(rtk <command>:*)` beside each `Bash(<command>:*)`, and `Bash(rtk read:*)`, which rtk makes of `cat`, `head` and `tail`. This works without the hook of `bfc setup claude`. The Grill, write-plan and the answers in a Discussion run only `bfc`, which rtk does not rewrite.
4. **Always on.** There is no setting: nothing is permitted that was not, and without rtk the entries match nothing.
5. **rtk's own commands**, such as `rtk gain` or `rtk init`, have no rules. A Task may run them as any command that the table does not name; the First mate may not.
6. **The Change review and the plan check read the whole diff.** Their prompts write `RTK_DISABLED=1` before `git diff`, `git log`, `git show` and `git range-diff`, which rtk then leaves alone and which has no effect without rtk. Their lists permit that form beside the plain one, but not `rtk git diff`. Both run with permission mode `dontAsk`, so a plain `git diff` that rtk rewrites is refused, never cut, and the prompt says to run it again with the prefix. Their other commands get the rtk form as in decision 3.

## Considered options

- **An outright allow by the gate for more sessions.** Rejected: it overrides their own list of tools (ADR 0042), and it does not exist without `bfc setup claude`.
- **Leaving out the developer's hooks.** Rejected in ADR 0051, decision 2; and the developer wants the shorter output.
- **`Bash(rtk:*)`.** Rejected: rtk runs any program.
- **A setting.** Rejected by the maintainer: there is nothing to choose.

- **`RTK_DISABLED=1` in the environment of the session.** It has no effect on the hook of rtk 0.43.0, nor on `rtk git diff`.
- **`rtk proxy git diff` in the prompts.** It fails where rtk is not installed.

## Consequences

- Claude Code permits some commands that only read, such as `ls`, `wc` and `head`, on its own, but not behind rtk. In a repository without `bfc setup claude` a Task is refused these when rtk rewrites them, and uses Read, Grep and Glob. With the hook they run.
- A developer whose own mode is `auto` sees the reviewer and the plan check run only what their lists permit, as ADR 0035 and ADR 0040 say. A command beside the list is refused where a classifier could have let it run.
- A developer whose own settings permit `Bash(rtk:*)` still lets the reviewer read a cut diff when it forgets the prefix.
- Another program that rewrites commands has the same problem, and the same two places would have to know it.
- What rtk leaves out of an output, a Task and the First mate do not see. rtk says so in the output, and `rtk proxy <command>` gives all of it.
