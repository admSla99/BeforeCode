---
title: "Gates in words: an agent carries out a Gate the developer asked for"
labels: [autonomy]
---

## Problem

> Ale nieje to clekom antipattern preco by agent nemohol schvalovat plany ked mu to poviem, ma tato gate zmysel?

A Gate should make sure that a person decided. Today it checks who ran the command, so `bfc` refuses a Gate inside any agent, also when the developer has just asked for it (#306). The developer repeats the decision in a terminal, for their own plan twice: to submit and to approve. That adds work and checks nothing.

## Who it is for

Developers who work through one agent: the First mate, or their own Claude Code session.

## How we know it worked

- "Approve the plan for authentication", said to the agent, approves that plan, and the developer opens no terminal.
- An agent that nobody asked cannot take a Gate, and neither can a session that works unattended.
- The plan's history shows the developer's own words, and that an agent carried them out.
- Approving one's own draft is one step, in words, in the CLI, in the TUI and in the Desktop app.

## Out of scope

- `acknowledge` in words. Look at it again with #305.
- A setting that turns this off for a team.
- Approving a short contract instead of `plan.md` (the next stage of #299).
- Signed identities.
