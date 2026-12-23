---
title: Record the tokens and cost of every session bfc starts
labels: [autonomy]
---

## Problem

`bfc` starts Claude Code sessions for Tasks, reviews, checks, the Grill, the First mate and the shell gate, and drops the token usage that Claude Code reports for each of them. Nobody can say what a plan cost or which role spent the tokens, so nobody can tell whether a change made it cheaper. Issue #301, part of #299.

## Who it is for

The developer whose account the sessions use, and the maintainer, who decides by these numbers what to make cheaper next.

## How we know it worked

After a plan runs, `bfc usage <id>` prints the tokens and the cost per role, and the sums match what Claude Code reported for the same sessions.

## Out of scope

A cost limit. The cost in the Desktop app and the TUI. The sessions a developer opens themselves, in Claude Code or another client.
