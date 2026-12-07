---
author:
  name: sla2mlv
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T12:59:40Z
agent: claude-code
task: T-4
done: true
---

Prime and docs/design.md send the user to the TUI (K) for acknowledge.

## Changed
- cmd/bfc/prime.go: the Gates line adds "for `acknowledge`, they select the Finding in the Inbox, or the check on the plan's `checks` tab, and press `K`"; the Findings text in Waiting on you says "accept it on purpose in `bfc`: they select the Finding in the Inbox, or the check on the plan's `checks` tab, press `K` and give the reason" instead of `bfc acknowledge <check> -m <reason>`.
- cmd/bfc/testdata: five Prime golden files, only the Gates line changes.
- cmd/bfc/inbox_test.go: TestPrimeListsFindingsWaitingOnMe checks the new text and that the CLI command is gone.
- docs/design.md: K in the Inbox, the checks tab of the plan detail (and Tab's order), Prime's instructions and Findings text, plan check step 5 (TUI path for the plan author, the CLI for any person, the same Acknowledgement).
- .beforecode/skills/plan-check/SKILL.md unchanged: step 12 already says the author acknowledges them in the Inbox. CONTEXT.md unchanged: no term changes.
- Commit 98a3f85, pushed.

## Acceptance criteria
- AC-11: TestPrimeListsFindingsWaitingOnMe and the Prime golden files.
- AC-12: every Task's views fit 80x24 (golden files); go build ./..., go test -race ./... and golangci-lint run pass.

## Tests
go build ./... and CGO_ENABLED=0 go build ./... ok; go test -race ./... all pass (e2e also with -count=1); golangci-lint run 0 issues.

## Left
none. Every Task of bfc-1jnh is completed; the person opens the pull request.

## Questions
none
