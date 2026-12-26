---
title: Crewmates start when the computer has room, and wait when the subscription's limit is used up
labels: [autonomy]
---

## The ask

> "ano, začni grillom k #323 ako jeden plán"

The decisions behind it, from #312:

> No fixed number of crewmates. As in Infinitary, a crewmate starts when the computer has room for it.

> When the limit of the subscription is used up, a crewmate waits for its reset.

Changed in the Grill (2026-12-26): it goes on after a manual resume, or by itself when the developer turned on auto resume. This departs from AC-6 of #323.

## Problem

The runner starts at most `run.parallel` (2) crewmates at once, whatever the computer can carry: a strong one stands idle, a weak one is overloaded. Crewmates for a question are not counted at all, so any number of them can run.

When the limit of the Claude subscription is used up, a crewmate counts as stuck. It wakes the First mate, whose turn needs the same subscription, and the work stops until a person starts it again, although it would only have to wait.

## Who it is for

The developer who lets approved plans run while nobody watches.

## How we know it worked

Independent Tasks of a plan start as far as the computer has room, and the rest start by themselves later. After the limit of the subscription was used up, each crewmate stands still with its session, worktree and Claim kept, and the developer sees that the limit is the reason. The developer resumes the work with one action, or has turned on auto resume, which looks regularly (such as every 30 minutes) and goes on by itself.

## Out of scope

- One line for the heavy commands of all crewmates.
- Several computers.
