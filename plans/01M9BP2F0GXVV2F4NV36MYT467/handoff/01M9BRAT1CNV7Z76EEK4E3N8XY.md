---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:18:10Z
agent: claude-code
task: T-3
done: true
---

refs in bfc show --json from refChoices
## Changed
cmd/bfc/show.go: refs field (toRefsJSON over refChoices without the whole-plan entry); docs/design.md shape and paragraph.
## Acceptance criteria
- AC-7: TestShowJSONListsRefs (every ref accepted by bfc ask and bfc comment)
- AC-8: covered with T-1 and T-2
## Tests
go test ./... (981 passed), golangci-lint run: clean
## Left
none
## Questions
none
