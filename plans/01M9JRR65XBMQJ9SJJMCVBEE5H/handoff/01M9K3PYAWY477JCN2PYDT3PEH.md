---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T17:51:43Z
agent: claude-code
task: T-7
done: true
---

bfc doctor checks the Desktop app's bfc recorded in desktop.json

## Changed
internal/doctor/desktop.go: Self{Version, Path, ConfigDir}, DesktopFile(configDir), checkDesktop: skip without config dir, file or (existing) entries; drops entries whose file is gone and rewrites the file silently; runs "<path> version" (10 s timeout) per entry; passes when all equal; else Warn with one Item per entry: 'the Desktop app uses <path> vB, this bfc is vA; run "<path>" update' (or 'bfc update' when the entry is in the running bfc's directory); dev builds named "dev (a local build)"; no fix. doctor.Run gains a Self parameter; the check is last, "Desktop app's bfc". cmd/bfc/doctor.go passes version, executable and the user config dir (place.configDir in tests; inPlace sets a non-existent one so tests never read the real file). Commit 1a76509.

## Acceptance criteria
AC-14: TestDesktopCheckSkips, TestDesktopCheckPasses, TestDesktopCheckWarns. AC-20 (doctor half): TestDesktopCheckDropsMissingEntries.

## Tests
go test ./internal/doctor, go test -run TestDoctor ./cmd/bfc (31 pass), golangci-lint: no issues.

## Left
none

## Questions
none
