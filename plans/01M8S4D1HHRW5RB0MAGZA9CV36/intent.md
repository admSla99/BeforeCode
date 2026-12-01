---
title: Warn before a non-interactive run that it sees only the repository's permissions
labels: [tui, agent]
---

## Problem

A non-interactive run (`i` on the tasks tab, ADR 0020) starts `claude -p` with `acceptEdits` and only `Bash(bfc:*)` and `Bash(git:*)` allowed. Every other command, such as the repository's tests, a script or `python`, must be allowed in the repository's `.claude/settings.json`. A headless run cannot ask, so a command that is not allowed is refused, and the agent pauses the Task.

The confirmation does not say this. In the AC-5 test of bfc-k11a, two runs paused because `sh` and `python` were not allowed, and `git add` was refused because a user hook rewrote it to `rtk git add`, which `Bash(git:*)` does not match. The person found out only from the log.

After `i` and before the run starts, the person should see that the run sees only the repository's permissions, and where they are: the path of the repository's `.claude/settings.json`.

## Who it is for

The developer who starts an implementation from the `bfc` TUI. They can add the missing commands before the run instead of reading the log of a paused run.

## How we know it worked

- After `i`, the confirmation says, before Enter, that the run may use only `bfc`, `git` and the commands allowed in the repository's Claude Code settings, and shows the full path of that `.claude/settings.json`.
- When the file does not exist, the confirmation says so, with the path where it would be.
- The warning fits the 80x24 screen together with the command line and the log path.

## Out of scope

- Changing which tools the run allows, or making the list configurable.
- Reading, checking or editing the permissions in `.claude/settings.json`, or detecting hooks that rewrite commands.
- The ready-to-paste prompt (`p`): an interactive session asks for permission itself.
