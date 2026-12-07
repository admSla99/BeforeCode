---
author:
  name: sla2mlv
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T12:48:20Z
agent: claude-code
task: T-2
done: true
---

Added Plans.Acknowledge, tuiPlans.Acknowledge and K on Finding lines of the Inbox.

## Changed
- internal/tui/plans.go: Plans.Acknowledge(ctx, checkID, reason).
- cmd/bfc/tui.go: tuiPlans.Acknowledge: checkPerson, findCheck, loadPlan, readMessages, planChecks; refuses a check that is not the newest of its pull request; core.CheckAcknowledge with currentUser; then writeAcknowledgement.
- internal/tui/inbox.go: inboxItem keeps check, pr and findings (Findings of that check in the Inbox); K opens the reason line "Acknowledge the check of PR #n on bfc-… (covers m Findings)? Reason: …▌" above the help line, which then shows "enter acknowledge • esc cancel"; a line wider than the screen is cut at its start so the typed text stays in view. ackDoneMsg reloads the Inbox; an error shows in the footer.
- internal/tui/keys.go: inboxKeys Acknowledge (K), Confirm (enter), Cancel (esc).
- internal/tui/app.go: ackDoneMsg is a local change (sync) and goes to the Inbox.
- Fakes: fakePlans.Acknowledge records "checkID reason" in acks, ackErr fails it, and success drops the check's Findings from waiting; fakeTeam delegates. waitingOnAda's Findings now carry checkOf42.
- Commit 3effbc0, pushed.

## Acceptance criteria
- AC-1: TestInboxOfferAcknowledgeOnAFinding, TestInboxAcknowledgeOnlyOnFindings.
- AC-2: TestTUIAcknowledgeWritesWhatBfcAcknowledgeWrites (cmd/bfc: Message ref, body, author, no agent, commit "bfc acknowledge <id>"); TestInboxAcknowledgesTheCheckOfAFinding (the screen calls Acknowledge with the check ULID and reason).
- AC-3: TestInboxAcknowledgesTheCheckOfAFinding (summary 4 -> 2, no Finding listed), TestAppSyncsAfterAnAcknowledgement.
- AC-4: TestTUIAcknowledgementLeavesTheInboxOfAnotherClone.
- AC-5: TestInboxCancelsAnAcknowledgement.
- AC-6: TestInboxOffersAcknowledgeOnAFinding (golden with "(covers 2 Findings)"), TestInboxAcknowledgeOnlyOnFindings (no count for one Finding).
- AC-9: TestTUIAcknowledgeWritesWhatBfcAcknowledgeWrites (agent, not the author, already acknowledged; nothing written).
- AC-12 (Inbox part): the new golden fits 80x24.

## Tests
go build ./... and CGO_ENABLED=0 go build ./... ok; go test -race ./... all pass; golangci-lint run 0 issues.

## Left
none for T-2. T-3 (checks tab) can reuse Plans.Acknowledge and the fakes' acks/ackErr; fakeTeam's details need their Checks marked acknowledged in its Acknowledge.

## Questions
none
