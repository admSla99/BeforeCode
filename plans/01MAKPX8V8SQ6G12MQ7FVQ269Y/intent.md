---
title: 'First mate: wake only when nobody else goes on'
labels: [autonomy]
---

## The ask

> "Naplánuj #304."

## Problem

Each answer on a plan wakes the First mate, also when someone else already goes on with it: the runner takes a Blocked Task up again by itself, and a Grill round needs all its answers first. In a manual run it woke 4 times in about 3 minutes and twice asked what a Task had already asked (#299). Each wake costs a turn, and the developer reads the same Question twice.

## Who it is for

The developer who works with the First mate in the Desktop app while the runner builds.

## How we know it worked

An answer that the runner or the Grill waits for starts no turn of the First mate. An answer nobody else acts on still does. The First mate does not ask what an agent already asks the same person.

## Out of scope

- Starting the runner from code at an Approval, without a turn.
- Reports of crewmates that wake the First mate (#325).
