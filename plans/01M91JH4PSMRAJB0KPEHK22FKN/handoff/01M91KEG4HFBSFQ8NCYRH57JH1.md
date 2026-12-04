---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-04T22:40:24Z
agent: claude-code
task: T-1
done: true
---

bfc reply --to <email|ai>...: a reply that is also a Question in the same Thread

## Changed
- cmd/bfc/ask.go: bfc reply takes --to (same parsing as bfc ask through newMessage/addressee); --skip refuses --to; writeReply takes the addressees. Help text says what --to does.
- cmd/bfc/tui.go: tuiPlans.Reply passes nil addressees (tui.Plans.Reply with addressees is left for T-5, where the Discussion uses it).
- cmd/bfc/ask_test.go: new tests.
- Commit e11a4a8.

## Acceptance criteria
- AC-1: covered by TestReplyToAsksInTheThread (reply_to and to: [ai] stored, --json shows to and reply_to, open in bfc show --json until a reply with agent set answers it; a person's reply does not) and TestReplyToChecksTheAddressees (invalid addressees fail like bfc ask, nothing written).

## Tests
go build ./..., go test ./... (862 passed), golangci-lint run (no issues).

## Left
none. The docs paragraph for bfc reply --to is T-6.

## Questions
none
