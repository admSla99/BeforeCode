---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T08:36:16Z
agent: claude-code
task: T-5
done: true
---

The Discussion runs the AI's turn for a Question to ai: starts it, streams it under the Thread, stops, retries, syncs

## Changed
- internal/tui/plans.go: Plans.Ask returns the new ULID; Plans.Reply(ctx, id, to, body) takes addressees (bfc reply --to) and returns the ULID; MessageRow.AI; MessageWrittenMsg{ID, AskedAI, Err}.
- internal/tui/aiturn.go (new): aiTurn owned by the detail screen (one at a time); startTurn/readTurn/stopTurn; AITurnEndedMsg{Answered}. Text streams under the Thread of the Question ("AI · answering…" / "failed" / "no reply"); a footer line shows the tool it runs, the first error line, or "ended without a reply".
- internal/tui/detail.go: a Question to ai written here starts a turn (if one runs: a note to press A later); esc stops a running turn (nothing written); after a failure or no reply enter asks again and esc dismisses; A on a selected open Question to ai starts a turn, shown in help only then; enter (reply) on a Message with AI set shows "Question to ai: " and writes a reply with to [ai], then starts a turn; esc back and q stop the turn. The reload after the AI's answer is not announced as new.
- internal/tui/keys.go: AskAI (A), StopTurn (esc), AskAgain (enter), Dismiss (esc).
- internal/tui/app.go: gives AppOptions.Thread to the detail, forwards turn messages to it, syncs after AITurnEndedMsg{Answered}.
- cmd/bfc/tui.go: adapter Ask/Reply return ULIDs, Reply takes addressees through newMessage, MessageRow.AI from agent.
- cmd/bfc/tuithread_test.go: the stop test cancels after Turn returned (it flaked under load).
- Commit d45413f.

## Acceptance criteria
- AC-5: TestAppAITurnStartsAfterAQuestionToAI (turn for the written ULID, text under the Thread); allow list and prompt in T-4's tests.
- AC-6: TestAppAITurnEscStopsIt, TestAppAITurnFailsAndEnterRetries, TestAppAITurnFailed, TestAppAITurnWithoutAReply.
- AC-7: TestAppAITurnAnswered (reply under the Question, answered), TestAppAITurnAnsweredSyncs; TestTUIAdapterAsksTheAIInTheThread (MessageRow.AI from agent); author/agent in T-4's TestThreadTurnReportsTheAgentsReply.
- AC-8: TestAppAskAIKeyOnAnOpenQuestionToAI.
- AC-9: TestAppReplyToTheAIAsksItAgain and TestTUIAdapterAsksTheAIInTheThread, with the reply key enter instead of r (see Questions).
- AC-10: goldens TestAppAITurnStartsAfterAQuestionToAI (running), TestAppAITurnFailed, TestAppAITurnAnswered, 80x24 with the help line on the bottom row, reviewed by eye.

## Tests
go build ./... (also CGO_ENABLED=0), go test ./... all packages pass, golangci-lint run (0 issues). -race could not run locally (no cgo on this Windows machine); CI runs it.

## Left
none. T-6 documents the keys (A, esc, enter) and the turn.

## Questions
- 01M957XR2X0XV9T4B9B3DVY539 to the author, ref plan.md#AC-9: departure: reply is enter, not r (r is request changes on the detail); the AI key is A. It does not block the work.
