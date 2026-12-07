---
author:
  name: sla2mlv
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T13:08:49Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: intent.md
options: ['As today: bfc start prints the git push -u command, and the run pushes the branch only before the pull request (ADR 0021)', 'The agent pushes a branch that bfc start just created with git push -u right away, so a teammate who runs bfc start joins it', The first Handoff pushes the branch together with bfc push]
recommended: The agent pushes a branch that bfc start just created with git push -u right away, so a teammate who runs bfc start joins it
---

When bfc start creates a new branch for the plan, when does it reach the remote?
