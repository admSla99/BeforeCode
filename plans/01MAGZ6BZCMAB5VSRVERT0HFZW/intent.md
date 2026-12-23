---
title: "Shell gate: a short list of refusals and no model"
labels: [autonomy]
---

## Problem

The shell gate asks a model about almost every command of an agent. In the manual run of #299 it asked 30 times for 43 commands. That cost about $2.44, more than twice the Tasks it guarded, and it stopped nothing dangerous: of its 4 refusals, 2 were mistakes about `bfc push` and 2 were about code written before the author had answered. The maintainer finds the gate too long and too expensive. Issue #303, part of #299, amends ADR 0042.

## Who it is for

The developer who pays for unattended runs and wants to know in one glance what they cannot do, and the agents that wait for each verdict.

## How we know it worked

The gate uses no tokens. What it refuses fits in one short table, and everything else runs at once.

## Out of scope

The effort and the settings of the sessions (#302). A developer's own Claude Code sessions. A sandbox.
