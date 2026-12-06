---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T14:13:24Z
agent: claude-code
task: T-1
done: true
---

Config: optional check section (required, run), config version 5

## Changed
internal/config: Config.CheckRequired, Config.CheckRun (CheckManual, CheckAuto), AutoCheck(); Parse validates the section (version 5 only, run manual|auto, required a boolean); Render writes it only when set. Version is 5. ADR 0003 has a Version 5 section. Commit 41143f1.

## Acceptance criteria
AC-2: covered by TestParseRejectsInvalidFilesNamingTheProblem (check.run unknown, check.required not a boolean, check in version 4).
AC-1: config part only (defaults: TestTheCheckSectionDefaultsToNotRequiredAndManual); bfc done is T-4.

## Tests
go build ./..., go test ./... (all ok), golangci-lint on internal/config: 0 issues.

## Left
none

## Questions
none
