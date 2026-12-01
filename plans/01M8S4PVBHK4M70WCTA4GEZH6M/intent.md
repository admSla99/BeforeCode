---
title: Let a non-interactive run open the pull request when the person chooses it
labels: [tui, agent]
---

## Problem

A non-interactive run (`i` on the tasks tab, ADR 0020) works every open or Paused Task, but its prompt forbids opening a pull request: the `implement-task` skill opens one only after the person says yes, and a headless run cannot ask. So when the run has done every Task, the person has to push the branch and open the pull request by hand, or start another agent only for that. That makes no sense right after they asked an agent to implement the whole plan.

The person already confirms the run before it starts, and asking an agent to implement the plan includes ending with a pull request. So the confirmation is the yes: it says that a pull request will be opened, without a separate choice.

## Who it is for

The developer who starts an implementation from the `bfc` TUI and wants it to end with a pull request ready for review, without a second step.

## How we know it worked

- The confirmation after `i` says that the run opens a pull request when every Task is done. It offers no choice: Enter starts the run with it, Esc cancels as today.
- A run that completes every Task pushes the branch and opens one pull request with `gh pr create`, its description carrying `Plan: <Short ID>`, so `bfc check find` finds the plan; the run's result names the pull request.
- When a Task ends Paused, no pull request is opened.
- The run never merges the pull request and never takes a Gate.

## Out of scope

- Merging, reviewing or commenting on the pull request, and the plan check.
- `bfc` calling the GitHub API itself (ADR 0015): the agent opens the pull request with `gh`.
- The ready-to-paste prompt (`p`): an interactive session can ask the person.
- Forges other than GitHub.
