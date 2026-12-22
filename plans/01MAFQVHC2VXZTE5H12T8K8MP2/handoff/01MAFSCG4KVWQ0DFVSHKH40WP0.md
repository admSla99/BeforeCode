---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T21:09:14Z
agent: claude-code
task: T-6
done: true
---

The design describes Gates in words, and real Claude Code turns showed the four cases of AC-12.

## Changed
docs/design.md, README.md, desktop/README.md; bfc prime says that an Approval submits one's own draft. docs/tui.md lists no Gate keys, so it did not change.
## Acceptance criteria
AC-12: the runs are in the pull request.
## Tests
14 copies of the code with one guard broken each made a test fail; the new tests passed 3 times in a row. The full suite and golangci-lint are left to CI.
## Left
none
## Questions
none
