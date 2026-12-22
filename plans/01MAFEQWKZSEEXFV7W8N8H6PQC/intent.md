---
title: "Shell gate: let the reviewer see the author's answers and know bfc push"
labels: [autonomy]
---

## Problem

The reviewer model of the shell gate denies commands that a Task needs, because it lacks two facts (#295). It does not see that the author answered the Task's Question, so it denied writing and committing code that followed the answer, and a finished Task ended as Blocked. And it takes `bfc push` for a push of code, although agents are told to run it.

## Who it is for

Developers whose plans the runner implements while nobody watches.

## How we know it worked

- A command that follows an answer of the author is judged with that answer in view.
- `bfc push` and other `bfc` commands of a Task are not denied for being a push.
- What the gate always denies stays denied.

## Out of scope

- The default list of `gate.allow`.
- The fixed denial of paths outside the worktree, which also takes a `sed` expression for a path.
