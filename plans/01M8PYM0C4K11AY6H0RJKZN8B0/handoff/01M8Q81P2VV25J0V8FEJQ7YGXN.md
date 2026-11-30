---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-30T22:08:45Z
agent: claude-code
task: T-3
done: true
---

The tasks tab offers p (copy the implementation prompt) and i (implement in the background) on the Current plan; the app owns the run and asks before quitting during it.

## Changed
- internal/tui/plans.go: PlanDetail.CanImplement and ImplementHint. cmd/bfc/tui.go: Detail fills them with core.CheckImplement and currentPlan (after the person check); runTUI sets AppOptions.Implement = &tuiImplement.
- internal/tui/keys.go: CopyPrompt (p), Implement (i), Start (enter).
- internal/tui/detail.go: p returns tea.SetClipboard(prompt) and shows "implementation prompt copied"; i calls Prepare and shows the confirmation (command line and log wrapped, enter start, esc cancel); the ImplementHint on the tasks tab; the run line (running since, ended with the result's first line, failed with the error's first line) on every tab of the plan.
- internal/tui/app.go: AppOptions.Implement; the app starts one run at a time (startImplementMsg), keeps implementStatus, on the end reloads the detail and syncs; guardQuit turns a screen's tea.Quit into quitAskedMsg, so q or ctrl+c during a run asks (enter/y stops the run and quits, esc/n keeps it); the question takes the help line.
- internal/tui/implement.go: implementStatus, implementDoneMsg, quitAskedMsg.
- Tests: internal/tui/implement_test.go with a fake Implementer, goldens TestImplementOfferedOnTheTasksTab, TestImplementNotOffered, TestImplementConfirmation; cmd/bfc TestDetailOffersImplementOnTheCurrentPlan.

## Acceptance criteria
- AC-1: TestImplementOfferedOnTheTasksTab, TestDetailOffersImplementOnTheCurrentPlan.
- AC-2: TestImplementNotOffered, TestImplementNotOfferedWithoutAnImplementer, TestDetailOffersImplementOnTheCurrentPlan (inside an agent), TestImplementPrepareRefuses.
- AC-3: TestImplementCopiesThePrompt.
- AC-6: TestImplementConfirmation (golden shows the whole command line and log, esc starts nothing).
- AC-7: TestImplementRunsInTheBackground, TestImplementRunFailure.
- AC-9: TestImplementQuitDuringARunAsks, TestImplementQuitWithoutARun.
- AC-10: build, CGO_ENABLED=0 build, tests and lint pass; the views fit 80x24 (goldens).
- AC-5 is a manual check, left for the pull request.

## Tests
go build ./..., CGO_ENABLED=0 go build ./..., go test ./... (822 passed), golangci-lint run: no issues; the new TUI tests passed 5 times in a row. go test -race could not run here (no gcc on this Windows machine); CI runs it on Linux and macOS.

## Left
none

## Questions
none
