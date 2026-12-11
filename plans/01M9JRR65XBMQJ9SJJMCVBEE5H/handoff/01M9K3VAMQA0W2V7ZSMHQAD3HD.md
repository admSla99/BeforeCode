---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T17:54:07Z
agent: claude-code
task: T-8
done: true
---

install.sh and install.ps1 install the Desktop app next to bfc with the Desktop option

## Changed
install.sh: --desktop / BFC_DESKTOP=1; after bfc, for linux/amd64 (tar.gz, bfc-desktop) or darwin/arm64 (zip, bfc-desktop.app via unzip) downloads checksums-desktop.txt and the Desktop archive, checks the SHA-256, extracts only the app, installs it next to bfc with move-aside to .old and restore, removes com.apple.quarantine with xattr -dr on macOS, and on Linux reads ldconfig -p for libgtk-4.so.1 and libwebkitgtk-6.0.so.4 and prints the apt/dnf command when missing. Other platforms: bfc is installed, then it fails naming windows/amd64, darwin/arm64, linux/amd64 and building from desktop/. install.ps1: BFC_DESKTOP=1 does the same for bfc-desktop.exe (windows/amd64 only). The PATH step is now numbered 8. internal/install: desktop_test.go; shRun gained fakes (extra fake commands on PATH). Commit e36cd2a.

## Acceptance criteria
AC-15: TestShInstallsTheDesktopApp (--desktop and BFC_DESKTOP=1, reinstall over it), TestShRefusesABadDesktopChecksum, TestShWithoutTheDesktopOption. AC-16: TestPsInstallsTheDesktopApp, TestPsRefusesABadDesktopChecksum. AC-18 (scripts): TestShNamesMissingLinuxLibraries; quarantine removal not tested (needs macOS).

## Tests
go test ./internal/install (43 pass on Windows with Git Bash and PowerShell 5.1), golangci-lint no issues. shellcheck not available locally; CI runs it.

## Left
none

## Questions
none
