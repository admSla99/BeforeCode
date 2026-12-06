---
title: Required plan check before done, run automatically or by hand
labels: []
---

## Problem

The plan check is advisory. It runs only when a developer asks Claude Code for it (ADR 0015), and `bfc done` only warns about unfinished Tasks and unacknowledged Findings. A plan can therefore be marked `done` although nobody ever compared its pull request with its acceptance criteria, or after the code changed since the last check. Teams that want the check to be a real step of the workflow have no way to require it, and every check has to be started by hand.

## Who it is for

Teams and solo developers who want a plan to be `done` only after its pull request was checked against `plan.md`, and who want that check to start on its own after an agent finishes the work. Teams that like today's behaviour keep it.

## How we know it worked

- `.beforecode/config.yaml` has a `check` section: `required` (true/false) and `run` (`auto` or `manual`). Without it, `bfc` behaves as today.
- With `required: true`, `bfc done` refuses a plan that has a pull request whose newest check is missing, stale (plan.md changed since), or older than the pull request's current head (read with `git ls-remote`, not the GitHub API), or that has Findings nobody acknowledged. A `cannot-verify` criterion then also needs an Acknowledgement: a person confirms they verified it.
- A plan with no pull request is not held back by the requirement.
- `bfc done --skip-check "<reason>"` marks the plan done without a passing check and stores the reason as an Event, visible in `bfc show`.
- With `run: auto`, a non-interactive run (ADR 0021) that opened or found the pull request starts the plan check in a separate, fresh Claude Code turn, not in the context that wrote the code. Its result is recorded and pushed like a manual check.
- With `run: auto`, `bfc done` and the TUI offer to run the missing check locally through Claude Code when no valid check exists, for example after a pull request opened by hand.
- With `run: manual`, the check runs only when a developer asks, as today; `bfc done` says what is missing.
- A new ADR records the change and partly supersedes ADR 0015 ("nothing runs on its own").

## Out of scope

- Running the check in CI or GitHub Actions, or with a shared API key (rejected in ADR 0015).
- Writing anything to the pull request; `bfc` still never calls the GitHub API.
- Making the check run tests, read CI results or judge code quality.
- Blocking merges on GitHub.
