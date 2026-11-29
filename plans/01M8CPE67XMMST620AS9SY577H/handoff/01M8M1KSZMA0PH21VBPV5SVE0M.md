---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T16:18:36Z
agent: claude-code
task: T-4
done: true
---

Sync notice: a reload that brings new Messages says how many; the tab name follows the open count; docs/design.md describes the discussion tab

## Changed
internal/tui/detail.go: newMessages counts Message IDs the detail did not have; on a reload (not the first load) the status line says "n new Messages in the discussion."; the flag wrote skips the reload after an own write. docs/design.md: the plan detail paragraph lists the discussion tab, the four-tab cycle and the title cut. Commit "TUI: notice new Messages after a reload (bfc-mmst T-4)".

## Acceptance criteria
AC-9: TestAppDiscussionNoticesNewMessages (fake adds two Messages between loads through the Watcher; golden shows the notice and "discussion (2 open)"), TestAppDiscussionOwnMessageIsNoNotice.
AC-10: the notice state is in the golden TestAppDiscussionNoticesNewMessages at 80x24.

## Tests
go build ./..., go test ./... (765 passed), golangci-lint run: no issues. -race not available locally (cgo off); CI runs it.

## Left
none

## Questions
none
