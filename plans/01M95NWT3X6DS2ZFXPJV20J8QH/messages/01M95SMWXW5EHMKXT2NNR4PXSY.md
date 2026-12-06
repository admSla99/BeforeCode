---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T13:45:43Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: intent.md
---

How does bfc know a plan's pull requests? bfc does not call the GitHub API, and a branch is often deleted after the merge. Proposal: bfc may read pull requests through the gh CLI (gh pr list, gh pr view), as a subprocess like git, and never writes to GitHub.
