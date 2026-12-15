---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T15:22:59Z
agent: claude-code
task: T-6
done: true
---

Repository description, ten topics and private vulnerability reporting set after the maintainer confirmed; release checklist updated.

## Changed
- GitHub admSla99/BeforeCode: description "Plan before code: write, grill, approve and share plans for AI coding agents, stored in Git. A terminal app (TUI and CLI) written in Go."; topics ai-agents, bubbletea, claude-code, cli, developer-tools, git, go, golang, planning, tui; private vulnerability reporting enabled ({"enabled":true}).
- docs/release-checklist.md (earlier commit 8d56344): demo regeneration, social preview upload, reported content setting.

## Acceptance criteria
- AC-9: covered; description set, 10 topics, checklist lists the social preview upload and the demo regeneration.
- AC-7: description and private reporting are in place; the community profile completes once CODE_OF_CONDUCT.md, SECURITY.md and the issue forms reach main.
- AC-10: no Go file changed on the branch.

## Tests
- gh repo view and the private-vulnerability-reporting API confirm the settings.

## Left
- By hand: upload docs/assets/social-preview.png; allow Reported content under Moderation options.

## Questions
- 01M9X038392MEJGSKMX9BJCWZ2: answered yes by the maintainer (reply 01M9X4RWYGSK61F1WEQYQ60KFW).
- 01M9WZSB7A27RWNDCF6QAS4DY3: open, informational (T-2 build in record.sh).
