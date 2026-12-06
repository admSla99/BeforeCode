---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T14:45:43Z
agent: claude-code
task: T-8
done: true
---

Docs for the required and automatic plan check; pull request #157

## Changed
docs/adr/0023-required-and-automatic-plan-check.md (partly supersedes ADR 0015), docs/design.md (Confirmed decisions, lifecycle, bfc done, TUI detail, Plan check step 7), CONTEXT.md (Plan check, Required check, Skipped check), CLAUDE.md (settled line: bfc writes nothing to GitHub and reads pull requests through gh). ADR 0003 version 5 came with T-1. Commit c2d8382. Pull request https://github.com/admSla99/BeforeCode/pull/157.

## Acceptance criteria
AC-16: covered by the documents above.

## Tests
go build ./..., go test ./... (all ok, e2e again with -count=1: ok), golangci-lint run: 0 issues, go test -race ./internal/tui ok.

## Left
none. Every Task is completed; bfc done is for the author once the pull request is merged.

## Questions
01M95VYN6R5QXR45J155GKBHN0 (v instead of k), for the author.
