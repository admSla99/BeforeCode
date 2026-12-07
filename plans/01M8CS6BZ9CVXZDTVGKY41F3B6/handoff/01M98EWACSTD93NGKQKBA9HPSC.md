---
author:
  name: sla2mlv
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T14:35:15Z
agent: claude-code
task: T-3
done: true
---

Tasks tab: p and i on another plan name the branch the agent switches to

## Changed
- internal/tui/detail.go: p's notice appends "; the agent switches to <branch> (<kind>)" when PlanDetail.ImplementBranch is set; the confirmation of i adds "Switches to <branch> (<kind>) first." under its title when ImplementRun.Branch is set; ImplementHint (now only the several-branches error) is shown line by line, each truncated to the width.
- internal/tui/implement_test.go: fakeImplementer gets branch/kind; TestImplementNotOffered uses the several-branches hint; new TestImplementOfferedOnAnotherPlan, TestImplementCopiesThePromptOfAnotherPlan, TestImplementConfirmationOnAnotherPlan; the Current-plan tests assert no branch text.
- Golden files: TestImplementNotOffered.golden updated, TestImplementConfirmationOnAnotherPlan.golden new (both reviewed, 80x24).
- Commit d642044.

## Acceptance criteria
- AC-1: covered by TestImplementOfferedOnAnotherPlan (p and i offered, no "bfc start"); adapter side in T-2.
- AC-2: covered by TestImplementCopiesThePromptOfAnotherPlan and TestImplementCopiesThePrompt (Current plan: no branch).
- AC-3: covered by TestImplementConfirmationOnAnotherPlan (+ golden) and TestImplementConfirmation (Current plan: no "Switches to"); no fetch is T-2's TestDetailNamesTheRemotesBranchWithoutFetching / TestImplementPrepareNamesTheBranchOfAnotherPlan.
- AC-9: covered by TestImplementNotOffered (+ golden).

## Tests
go build ./..., CGO_ENABLED=0 go build ./..., go test ./... (974 passed), go test -race ./internal/tui (203 passed), golangci-lint run (no issues).

## Left
none. Note: at 80 columns a long branch name cuts p's notice with "…", like any status line.

## Questions
none
