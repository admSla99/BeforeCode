---
title: "Shell gate: a comment, a pattern or a route is no path outside the worktree"
labels: [autonomy]
---

## Problem

The shell gate takes every word that starts with `/` or `~` for a path outside the worktree and refuses the command. A Go comment, a search pattern, a route such as `/api/users` or a commit message that starts with one is enough. Of 12 harmless commands tried on `main`, all 12 were refused. The agent is told not to look for another way, so it loses a turn or releases its Task. Issue #314, follows #303.

## Who it is for

The agents that work without anybody watching, and the developer who otherwise finds a Blocked Task because of a comment.

## How we know it worked

The 12 commands run, and every command that names a real path outside the worktree is refused as before.

## Out of scope

The other fixed denials, the table of refused commands, and the First mate's own list of commands.
