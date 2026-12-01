---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T19:44:41Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: intent.md
---

A non-interactive run (ADR 0020) has only --allowedTools 'Bash(bfc:*)' 'Bash(git:*)', so `gh pr create` would fail on permissions. How should the run get the right to open the pull request: bfc adds 'Bash(gh pr create:*)' and 'Bash(gh pr view:*)' to implementTools; only 'Bash(gh pr create:*)'; or leave it to the repository's .claude/settings.json?
