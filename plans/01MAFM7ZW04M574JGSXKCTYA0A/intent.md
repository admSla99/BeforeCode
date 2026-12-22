---
title: "Shell gate: let the First mate write an Intent with a heredoc"
labels: [autonomy]
---

## Problem

The First mate cannot write the Intent of a new plan (#300). Its skill tells it to pass the Intent on stdin, which an agent does with a heredoc. The shell gate reads each line of that text as a command and refuses the call. The refusal does not say what would pass, so the First mate tries other forms and gives up. The path from a sentence to a plan stops at its first step.

## Who it is for

Developers who tell the First mate what they want in the Desktop app.

## How we know it worked

- From one message the First mate creates a plan whose Intent quotes the message.
- When the First mate runs something it may not, the refusal says what passes.
- What the shell gate always denies stays denied, also when it is hidden in a heredoc.

## Out of scope

- Fewer commands that reach the reviewer model (#303).
- Effort and settings of the sessions `bfc` starts (#302).
- When the First mate wakes (#304).
