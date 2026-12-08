---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:38:44Z
agent: claude-code
task: T-1
done: true
---

Review action decision extracted into planActions
## Changed
cmd/bfc/actions.go (new): planActions returns each action with allowed and reason; tuiPlans.Detail builds d.Actions from it.
## Acceptance criteria
- AC-3: TestShowJSONActionsMatchTheTUI; existing TestTUIAdapter* tests unchanged and passing
## Tests
go test ./... (988 passed), golangci-lint run: clean
## Left
none
## Questions
none
