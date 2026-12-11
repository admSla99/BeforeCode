---
title: Automatic plan check after an implementation from the pasted prompt
labels: [check, implement]
---

## Problem

With `check.run: auto` in `.beforecode/config.yaml`, a plan check starts on its own only when the TUI's non-interactive run (`i` on the tasks tab) ends with every Task completed, when `bfc done` asks on a terminal, or when someone presses `v` in the plan detail (ADR 0023). An implementation started from the copied Implementation prompt (`p`) runs in the developer's own Claude Code session: the TUI does not see it end, and neither the prompt nor `bfc prime implement` ("After the last Task") mention the plan check. So the agent opens the pull request and stops, and the pull request has no plan check although the repository asked for automatic checks. This happened with plan bfc-agh0 and pull request #193.

## Who it is for

Developers who implement a plan by pasting the Implementation prompt into Claude Code in a repository with `check.run: auto`, and plan authors who rely on Findings in their Inbox without starting the check by hand.

## How we know it worked

- In a repository with `check.run: auto`, an implementation started from the pasted prompt ends, after the agent opened or found the pull request, with a stored plan check of that pull request (`bfc check record` and `bfc push`), with no extra request from the developer.
- With `check.run: manual`, or without a `check` section, the pasted prompt and `bfc prime implement` do not start a plan check, as today.
- A Task that ended Paused, and so opened no pull request, starts no plan check.
- The run started with `i` does not check the same pull request twice.

## Out of scope

- What the plan check judges and how its result is stored (ADR 0015, `bfc prime check`).
- `check.required` and `bfc done`.
- Writing anything to GitHub: the check stays in `bfc` (ADR 0015).
- A check started on a schedule or by a daemon (ADR 0008).
