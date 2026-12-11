---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T17:50:36Z
agent: claude-code
task: T-6
done: true
---

bfc update updates the Desktop app next to bfc and installs it with --desktop

## Changed
cmd/bfc/update.go: --desktop flag; on a platform without a Desktop download --desktop fails before any request (message from update.DesktopAsset), plain update ignores a hand-built app there. With bfc-desktop next to the binary (or --desktop) it downloads and verifies the bfc archive and the Desktop archive first, keeps a copy of the running bfc, replaces bfc, then InstallDesktop; if the app fails, bfc is put back from the copy ("bfc and bfc-desktop vA are unchanged"). --desktop installs the app of the target version also when bfc is current. Prints "updated bfc vA -> vB", "updated bfc-desktop vA -> vB (restart the app if it is open)" or "installed bfc-desktop vB at <path>", then first-run notes (Unquarantine error, missing GTK 4/WebKitGTK 6.0 with update.LinuxLibsCommand). --check text adds a "desktop" line; --check --json and --json add "desktop": {installed, version, updated}. Desktop version = the version of the bfc beside it. cmd/bfc/workdir.go: place.platform ("goos/goarch") and place.installDesktop for tests (and configDir, used by T-7). Commit 023e7ef.

## Acceptance criteria
AC-10: TestUpdateUpdatesTheDesktopApp. AC-11: TestUpdateWithoutTheDesktopApp, TestUpdateDesktopInstallsTheApp. AC-12: TestUpdateDesktopChecksumFailures, TestUpdateRestoresBfcWhenTheAppFails. AC-13: TestUpdateDesktopUnsupportedPlatform, TestUpdateCheckJSONReportsTheDesktopApp. AC-18 (command side): notes printed by firstRunNotes; library logic tested in internal/update.

## Tests
go test ./cmd/bfc (459 pass), golangci-lint on cmd and internal/update: no issues.

## Left
none (README/design.md text is T-4).

## Questions
none
