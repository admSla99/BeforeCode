# BeforeCode

**Plan before code.** BeforeCode (`bfc`) is an open source terminal app where a team writes, challenges, approves and shares plans for AI coding agents. Agents then implement only against an approved plan.

Status: early development; phase 2 of [docs/design.md](docs/design.md) is done. Plans can be written, shared, reviewed and approved from the command line and the TUI, and an Intent becomes a plan through a Grill with Claude Code, which implements an approved plan while a hook blocks edits without one (`bfc setup claude`). Of phase 3, team collaboration and the plan check, these parts are implemented: data format v2 (`bfc migrate`), the plan check with `bfc check` and `bfc acknowledge`, the Inbox, and Tasks with Claims, Handoffs and `bfc done` (`bfc ready`, `bfc claim`, `bfc handoff`). The decisions are in ADR 0013 and 0015, the slices in #21.

- Plans live in Git, in a hidden ref (`refs/beforecode/plans`), so they are shared with a plain `git push` and never touch your code branches.
- Claude Code is the first supported agent harness. The design keeps the core independent of any one harness.
- Written in Go with Bubble Tea. Licensed under Apache-2.0.

## Getting started

Linux and macOS:

```
curl -fsSL https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.sh | sh
```

Windows, in PowerShell:

```
irm https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.ps1 | iex
```

The [guide](docs/guide.md) has the other ways to install, and every walk-through: start using BeforeCode in a repository, join one, migrate, work on an approved plan, Tasks, implement from the TUI, check pull requests, with Claude Code, and syncing.

## How we work on this repository

Work is tracked as GitHub issues, one thin vertical slice per issue, one small pull request per issue. See [CONTRIBUTING.md](CONTRIBUTING.md) for the workflow and [CONTEXT.md](CONTEXT.md) for the vocabulary. Agents follow [CLAUDE.md](CLAUDE.md).

## License

BeforeCode is licensed under the [Apache License 2.0](LICENSE).
