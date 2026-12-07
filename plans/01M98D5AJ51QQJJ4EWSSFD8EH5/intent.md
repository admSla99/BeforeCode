---
title: Notice merged pull requests and finish their plans
labels: [github]
---

## Problem

After a plan's pull request is merged on GitHub, the plan stays `in-progress` in `bfc` until a person opens `bfc` and takes `done` by hand. `bfc` already reads a plan's pull requests through `gh` (ADR 0023), but it uses them only for the required plan check, not to show that the work is merged. The list and the plan detail therefore show finished work as still in progress, and every merge needs a second, manual step.

## Who it is for

Developers who merge a plan's pull request on GitHub and expect `bfc` to reflect that without extra work, and teammates who read the plan list to see what is really finished.

## How we know it worked

- `bfc` shows, for an `in-progress` plan, when its pull requests are merged: in the plan list, in the plan detail and in `bfc show`. The merge is read through `gh` like the plan's other pull request data; `bfc` still writes nothing to GitHub.
- When every counted pull request of a plan is merged, `bfc` offers to mark the plan `done`; the person confirms it in the TUI with one key.
- A setting in `.beforecode/config.yaml` lets `bfc` take `done` on its own when every counted pull request is merged, without asking. The `done` Event names the merged pull requests, and `bfc show` says the plan was finished because they were merged.
- The required plan check (ADR 0023) still applies: a plan that breaks the rule is not finished on its own; `bfc` says what is missing.
- An agent never takes `done`, also not through this path (ADR 0011). Without `gh`, or with `gh` logged out, `bfc` behaves as today.

## Out of scope

- Webhooks, GitHub Actions, a server or a daemon that watches GitHub; `bfc` notices merges only while it runs (TUI, sync or a command).
- Writing to GitHub: no comments, labels or merges.
- Closing a plan whose pull request was closed without merging.
- GitLab or other hosts.
