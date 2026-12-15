---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:35:28Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: intent.md
---

How does the agent in the pasted session start the plan check after it opened the pull request? ADR 0023 rejected a check in the session that did the work. Options: a new command bfc check run <id> [--pr n] that starts the same new headless check turn as v in the TUI for each pull request that needs a check; or a Claude Code subagent that follows bfc prime check.
