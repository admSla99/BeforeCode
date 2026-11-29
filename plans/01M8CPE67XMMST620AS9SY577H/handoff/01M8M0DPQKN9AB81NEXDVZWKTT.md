---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T15:57:47Z
agent: claude-code
task: T-2
done: true
---

The discussion tab in the plan detail: Threads, indented replies, open/answered, ref and stale, up/down selection

## Changed
internal/tui/plans.go: MessageRow, RefChoice, PlanDetail.Messages/OpenQuestions/Refs, DocDiscussion (docTabs order). internal/tui/detail.go: renderDiscussion/messageHead, pressDiscussion, followMessage, keepMessage (selection kept by ID across reloads), header cuts the title so the four tabs fit, "discussion (n open)". internal/tui/keys.go: TaskUp/TaskDown renamed Up/Down, shared by tasks and discussion. cmd/bfc/tui.go: Detail always reads the Messages; tuiMessages (core.Discussion, throughAgent, core.StaleRef), refChoices (whole plan, intent.md, headings with their level, ACs). core.Heading gets Level. Goldens of the detail change only in the header line. Commit "TUI: the discussion tab in the plan detail (bfc-mmst T-2)".

## Acceptance criteria
AC-2: TestAppDiscussionTab, TestAppDiscussionTabNameWithoutOpenQuestions, TestAppDiscussionTabIsAfterTasks.
AC-3: TestAppDiscussionTab (golden at 80x24: two Threads, replies, open Question to a person, answered Question to ai, stale ref), TestAppDiscussionSelection, TestAppDiscussionScrollsToTheSelection, TestTUIAdapterDetailCarriesTheDiscussion (cmd/bfc).
AC-4: TestAppDiscussionEmpty (the text; n itself comes in T-3).
AC-10: partly; the list state fits 80x24 with keys from detailKeys. Reply/new help entries come in T-3.

## Tests
go build ./..., go test ./... (748 passed), golangci-lint run: no issues. -race not available locally (cgo off on Windows); CI runs it.

## Left
none. T-3 adds n/enter, Ask/Reply on Plans; RefChoice data is already filled for the picker.

## Questions
none
