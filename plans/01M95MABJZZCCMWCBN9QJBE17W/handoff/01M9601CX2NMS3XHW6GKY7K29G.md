---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T15:37:24Z
agent: claude-code
task: T-3
done: true
---

The Inbox screen is v2: summary box, Ready for you, Your work (stages tree), Ready for an agent, Paused; enter, c, x, Tab, q.

## Changed
- internal/tui/inbox.go rewritten: sections with a rule and a count or "nothing ready" / "nothing claimed" / "nothing paused"; Your work shows plan line (title, Short ID, labels, state) then Done (n) with the first title, ▾ Now (◐, title, claimed, T-n, " you " highlighted or Name (harness)), Next (n) joined with →; parts with no Tasks are left out. Cursor moves over Ready for you items, plan lines, Now Tasks, Ready for an agent and Paused lines. c (only on Ready for an agent/Paused) runs Plans.Claim in a tea.Cmd and returns claimDoneMsg; the app syncs (localChange) and the Inbox reloads; an error shows above the help line. x hides "Working alone" (shown when core.Work.Alone) for the session.
- tui.InboxData gets Me (filled by tuiPlans.Inbox) to tell "you".
- keys.go: Claim, HideHint; styles.go: styleShort, styleYou, styleBox. app.go routes claimDoneMsg.
- Tests and golden files updated for v1 text; new: TestInboxShowsTheWork, TestInboxEverythingEmpty, TestInboxClaimsATask, TestInboxShowsTheErrorOfALostClaim, TestAppSyncsAfterAClaimFromTheInbox.
- Commit 31abd02.

## Acceptance criteria
- AC-1: TestInboxEverythingEmpty, TestInboxNothingWaits, TestInboxListsWhatWaits (golden).
- AC-2: TestInboxListsWhatWaits (kind per line).
- AC-3: TestInboxShowsTheWork (golden).
- AC-4: TestInboxClaimsATask golden (Ready for an agent, Paused with holder and note).
- AC-5: TestInboxClaimsATask, TestInboxShowsTheErrorOfALostClaim, TestAppSyncsAfterAClaimFromTheInbox.
- AC-6: TestInboxEverythingEmpty (x hides the hint and its key).
- AC-7: golden files reviewed by eye, TestInboxFits80x24. -race could not run here (no cgo on this Windows machine); CI runs it.

## Tests
go build ./..., golangci-lint run (no issues), go test ./... all packages ok.

## Left
none. T-4: docs/design.md Inbox v2 section.

## Questions
none
