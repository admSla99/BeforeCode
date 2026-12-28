---
title: "Auto resume: interrupted work keeps waiting at the limit"
labels: [autonomy]
---

## Problem

With `crewmate.auto_resume on`, one crewmate tries again after the limit of the Claude subscription. When its process is interrupted with Ctrl-C during that try, the work is taken out of the list of what waits at the limit. If it was the only one, `bfc crew resume` says that nothing waits, and the Inbox shows nothing. When the same process is killed instead, the work stays in the list. No work is lost, but the developer is not told that it stands still.

Issue: #345, found by the Change review of #344.

## Who it is for

The developer who turned on auto resume and interrupts `bfc run`, or whose process gets an interrupt.

## How we know it worked

After Ctrl-C during a try, the work shows as waiting in `bfc crew status` and `bfc inbox`, and `bfc crew resume` starts it, whatever the try was doing. A stop on purpose still takes it out.

## Out of scope

- Auto resume after a restart of the computer.
- Any change to when a try starts.
