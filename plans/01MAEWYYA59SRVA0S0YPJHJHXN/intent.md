---
title: "Runner: finish the plan after a stopped Task is completed"
labels: [autonomy]
---

## Problem

> T1 az T3 sa dokoncili plan ale je stale in progress a ja nikde nevidim co sa stalo

The runner keeps the outcome of a Task that stopped, even after the same run completes that Task. It then ends without the Change review and without the pull request (#292).

## Who it is for

Developers whose plans the runner implements.

## How we know it worked

A plan whose Tasks are all completed goes on to the Change review and the pull request, also when a Task stopped on the way.

## Out of scope

Showing the phase of a plan in the Desktop app, and what the reviewer of the shell gate sees.
