---
title: 'Change review: the fix session runs and commits like a Task'
labels: [autonomy]
---

## The ask

> "Naplánuj #327."

## Problem

When the Change review finds a blocking problem, `bfc` starts a session that fixes it. That session may edit files but not run a test, install packages or commit, because each command waits for an approval nobody can give. The run stops, and the developer has to test and commit by hand (seen in the run of `bfc-efwv`, #327).

## Who it is for

The developer who lets the runner finish a plan while they do something else.

## How we know it worked

A blocking finding is fixed, committed, merged and reviewed again without a person, and the shell gate judges the fix session's commands as it does those of a Task.

## Out of scope

- The other sessions with a tool list of their own: the reviewer, the plan check, the answers and the pull request.
