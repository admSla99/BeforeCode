---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-30T22:09:36Z
agent: claude-code
task: T-4
done: true
---

ADR 0020 records the prompt and the background run; design.md and CONTEXT.md describe them.

## Changed
- docs/adr/0020-implement-from-the-tui.md (new): the two actions, the prompt pointing to bfc prime implement, the permissions (acceptEdits plus Bash(bfc:*) and Bash(git:*), the rest from .claude/settings.json), the Current plan rule (core.CheckImplement), the background run with its log and the quit confirmation; the options considered and the consequences.
- docs/design.md: the tasks tab of the plan detail (p, i, the bfc start hint, the run line, the log, q during a run); the Build screen notes the run as a first step; Agents and the Current plan gets item 5 on the Implementation prompt (setup claude is now 6).
- CONTEXT.md: Implementation prompt and non-interactive run.

## Acceptance criteria
- AC-11: covered by the ADR and the two documents.

## Tests
Docs only; go build ./... and the earlier test run are unchanged.

## Left
none

## Questions
none
