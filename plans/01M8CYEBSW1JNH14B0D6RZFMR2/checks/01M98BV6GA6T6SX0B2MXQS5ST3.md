---
author:
  name: sla2mlv
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T13:42:12Z
agent: claude-code
plan: 01M8CYEBSW1JNH14B0D6RZFMR2
pr: 159
head_sha: 98a3f85e908a15982bf18586437be7a95ade3d6c
base_sha: 4f890ac8acce897dfcc5a811ebcd83653ef0f99e
plan_blob: 99542f08f39af62582b01245f2547009d516d7aa
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: met
  AC-10: met
  AC-11: met
  AC-12: met
out_of_scope: []
---

12 met, 0 not met, 0 cannot verify; no out-of-scope changes.

| AC | Status | Reason |
|---|---|---|
| AC-1 | met | `inbox.go` enables `K acknowledge` only when the selected item has a check; TestInboxOffersAcknowledgeOnAFinding and TestInboxAcknowledgeOnlyOnFindings. |
| AC-2 | met | `tuiPlans.Acknowledge` writes through `writeAcknowledgement` (findCheck, writeMessage with `ref: checks/<ULID>`, commit `bfc acknowledge <id>`); TestTUIAcknowledgeWritesWhatBfcAcknowledgeWrites checks ref, body, author, no agent and the commit message. |
| AC-3 | met | `ackDoneMsg` reloads the Inbox and the app syncs; TestInboxAcknowledgesTheCheckOfAFinding (4 -> 2 things, no Finding listed) and TestAppSyncsAfterAnAcknowledgement. |
| AC-4 | met | TestTUIAcknowledgementLeavesTheInboxOfAnotherClone: acknowledge, `bfc push`, `bfc pull` in a second clone of the author, `bfc inbox` there lists no Findings. |
| AC-5 | met | `typeReason` writes nothing on esc or an empty reason; TestInboxCancelsAnAcknowledgement. |
| AC-6 | met | `ackPrompt` adds `(covers <m> Findings)` when the check has more than one; golden TestInboxOffersAcknowledgeOnAFinding, and no count for one Finding in TestInboxAcknowledgeOnlyOnFindings. |
| AC-7 | met | `DocChecks` after `DocDiscussion` in `docTabs`; `renderChecks` shows PR, ULID, stale marker, time, Acknowledgement, Findings, unverified criteria or "No plan checks yet."; TestAppChecksTab (golden), TestAppChecksTabWithoutChecks, TestTheDetailCarriesThePlanChecks. |
| AC-8 | met | `CanAcknowledge` = outside an agent and `core.CheckAcknowledge` (author, writable, something unacknowledged); K writes through `Plans.Acknowledge`; TestAppChecksTabOffersAcknowledgeOnlyWhenAllowed, TestAppChecksTabAcknowledgesACheck, TestCheckAcknowledge. |
| AC-9 | met | `tuiPlans.Acknowledge` calls `checkPerson` and `core.CheckAcknowledge` before writing; TestTUIAcknowledgeWritesWhatBfcAcknowledgeWrites checks the Gate error, the non-author and the second Acknowledgement, with no commit written. |
| AC-10 | met | The command calls `writeAcknowledgement` with the same steps; the existing tests in `cmd/bfc/acknowledge_test.go` are unchanged and pass. |
| AC-11 | met | `prime.go` Gates line and Findings text point to `K` in the Inbox or the `checks` tab; TestPrimeListsFindingsWaitingOnMe asserts `bfc acknowledge <check>` is gone; Prime golden files. |
| AC-12 | met | New views covered by 80x24 golden files; CI on PR #159 passed build, `go test -race` (Linux, macOS), `go test` (Windows) and golangci-lint. |

No out-of-scope changes. Note: `tuiPlans.Acknowledge` also refuses a check that is not the newest of its pull request, a stricter guard named in the pull request; `findingLine` (cmd/bfc/check.go) and the shared `follow` helper serve the checks tab.
