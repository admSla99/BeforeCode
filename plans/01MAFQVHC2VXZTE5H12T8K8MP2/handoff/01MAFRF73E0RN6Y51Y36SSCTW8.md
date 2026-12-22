---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T20:53:14Z
agent: claude-code
task: T-3
done: true
---

Under self-approval one approve submits and approves the author's own draft, in the CLI, the TUI and in words.

## Changed
internal/core/review.go, waiting.go; cmd/bfc/review.go, actions.go, inbox.go, show.go, tui.go and their callers.
## Acceptance criteria
AC-9 without the Desktop app: TestApproveSubmitsOnesOwnDraft, TestApproveLeavesOtherDraftsAlone
## Tests
The core, TUI, approve, submit, show, inbox and prime tests pass.
## Left
none
## Questions
none
