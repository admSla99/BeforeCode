---
title: "Shell gate: a cheap reviewer, and no model for reading and writing inside the worktree"
labels: [autonomy]
rigor: careful
---

## Problem

The shell gate asks a model about almost every command of an agent. In the manual run of #299 it asked 30 times for 43 commands, mostly about reading files and running tests, and that cost about $2.44, more than twice the Tasks it guarded. The reviewer also does not run on `gate.model`: Claude Code moves a session in permission mode `plan` to a stronger model. Issue #303, part of #299, amends ADR 0042.

## Who it is for

The developer who pays for unattended runs, and the agents that wait for each verdict.

## How we know it worked

The reviewer runs on `gate.model` alone and one verdict costs less than $0.002. Most commands of the manual run pass without a model, and no harmful command passes that did not pass before.

## Out of scope

The effort and the settings of the other sessions (#302). The fixed denials. A developer's own Claude Code sessions.
