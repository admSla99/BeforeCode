---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T14:50:37Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: intent.md
options: ['Native runners only: Windows amd64, macOS arm64, Linux amd64', 'Same six targets as bfc (amd64 and arm64 on each OS), using arm64 runners', Native runners plus a macOS universal binary (amd64+arm64)]
recommended: 'Native runners only: Windows amd64, macOS arm64, Linux amd64'
---

Wails needs CGO, so each Desktop build runs on its own OS runner instead of cross-compiling like bfc's six targets. Which OS/architecture pairs get a Desktop download?
