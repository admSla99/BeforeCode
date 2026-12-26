---
title: Crewmates start when the computer has room, and wait for the reset of the subscription
labels: [autonomy]
---

## The ask

> "ano, začni grillom k #323 ako jeden plán"

The decisions behind it, from #312:

> No fixed number of crewmates. As in Infinitary, a crewmate starts when the computer has room for it.

> When the limit of the subscription is used up, a crewmate waits for its reset.

## Problem

The runner starts at most `run.parallel` (2) crewmates at once, whatever the computer can carry: a strong one stands idle, a weak one is overloaded. Crewmates for a question are not counted at all, so any number of them can run.

When the limit of the Claude subscription is used up, a crewmate counts as stuck. It wakes the First mate, whose turn needs the same subscription, and the work stops until a person starts it again, although it would only have to wait.

## Who it is for

The developer who lets approved plans run while nobody watches.

## How we know it worked

Independent Tasks of a plan start as far as the computer has room, and the rest start by themselves later. After the limit of the subscription was used up, the plan goes on after the reset without anybody pressing anything, in the same sessions, and until then the developer sees what it waits for and until when.

## Out of scope

- One line for the heavy commands of all crewmates.
- Several computers.
