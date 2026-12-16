---
title: Edit chosen paths without a plan
labels: [cli, adr]
---

## Problem

The PreToolUse hook (ADR 0011) blocks every `Edit`, `Write`, `MultiEdit` and `NotebookEdit` in the repository unless the Current plan is `approved` or `in-progress`. Only `.beforecode/` and `.claude/` are exempt, and that list is fixed in the code. So a small change that needs no plan, such as fixing a paragraph in `docs/guide.md` or the README, still needs an Intent, a `plan.md`, an Approval and `bfc start`, or the person turns the hook off for the whole repository with `claude.enforce: false`. Both are out of proportion to the change, and the second removes the control everywhere.

## Who it is for

Developers who work with Claude Code in a repository that uses `bfc` and want to make small changes to documentation or other low-risk files without a plan, while code stays protected.

## How we know it worked

- A team lists, in `.beforecode/config.yaml`, the paths (directories, files or glob patterns, relative to the repository root) that are outside the hook's rule, and changes the list through a pull request like any other setting.
- Claude Code edits a file that matches the list with no Current plan, or with a Current plan in any state, and the hook allows it; a file outside the list is blocked as today.
- `.beforecode/` and `.claude/` stay exempt without being listed.
- Without the setting, the hook behaves exactly as today.
- An invalid entry is refused with an error naming the key, and an older `bfc` stops on the new config version with "update bfc".
- `bfc prime` tells the agent which paths it may edit without a plan, so it does not ask for a plan for them.
- `bfc doctor` shows the exempt paths.

## Out of scope

- A per-branch or per-change permission granted by a person (a "quick change").
- Blocking Bash; it stays allowed as in ADR 0011.
- Changing the plan check: pull requests without a plan are handled as today.
- Exempting paths per person or per clone; the list is shared by the team.
