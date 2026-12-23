---
title: Start the sessions of bfc with only the tools and the effort their role needs
labels: [autonomy]
---

## Problem

Every Claude Code session that `bfc` starts begins with what the developer uses in their own sessions: all their MCP servers, about 80 skills, every built-in tool, and their effort level. Before it does anything, the First mate has about 48,000 tokens and a Task about 43,000, and with `effortLevel: xhigh` in the developer's settings even the First mate thinks at that level. The first short answer of the First mate cost $0.21, as much as a whole small Task. Issue #302, part of #299.

## Who it is for

The developer whose account the sessions use, above all in many short turns of the First mate.

## How we know it worked

In this repository a session of the First mate or of a Task starts with at most 17,000 tokens, and each role runs at its own effort whatever the developer's settings say.

## Out of scope

The models of the roles. How often the First mate wakes (#304). The paths that the shell gate reads wrong.
