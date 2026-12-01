---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T21:49:49Z
agent: claude-code
task: T-3
done: true
---

install.ps1 at the repository root: Windows install from a release for PowerShell 5.1 and 7, with SHA-256 check, BFC_VERSION, BFC_INSTALL_DIR and the user Path.

## Changed
- install.ps1: everything in `& { }` so `irm | iex` leaks no variables or preferences, errors are thrown (never `exit`, which would close the caller's window). Arch from PROCESSOR_ARCHITEW6432/PROCESSOR_ARCHITECTURE (AMD64, ARM64); TLS 1.2 enabled for 5.1; latest tag from the /releases/latest redirect via HttpWebRequest with AllowAutoRedirect off; pre-release refused; downloads into a temp dir removed in finally; Get-FileHash check; extracts only bfc.exe with ZipFile; moves an existing (possibly running) bfc.exe aside to bfc.exe.old and back on failure; default %LOCALAPPDATA%\Programs\bfc; adds the dir to HKCU\Environment Path keeping the value kind (REG_EXPAND_SZ entries stay unexpanded), notifies via a temporary user variable, updates $env:Path; BFC_SKIP_PATH=1 prints the command instead. ASCII only.
- internal/install/ps_test.go: tests with powershell and pwsh when present, as -File and through Invoke-Expression; install.ps1 added to TestScriptsDoNotCallGitHubAPI.
- Commit: "install.ps1: one-command install on Windows with checksum check and user Path (bfc-7eck T-3)".

## Acceptance criteria
- AC-7: TestPsInstallsLatestRelease (file and iex), TestPsInstallsPinnedVersion.
- AC-8: TestPsRefusesBadChecksum (mismatch, missing line).
- AC-9: TestPsDefaultDir covers the default dir and BFC_SKIP_PATH. The actual HKCU Path write is not exercised by tests (they must not change the machine's Path); check it by hand in the release checklist (T-4).
- AC-10 (ps part): TestPsRefusesPreReleaseAsLatest, assertOnlyReleaseRequests, TestScriptsDoNotCallGitHubAPI.

## Tests
- go test ./internal/install on Windows with Windows PowerShell 5.1: all pass. pwsh is not installed locally; CI windows-latest has it. golangci-lint: clean.

## Left
- none for T-3. T-4 should put the manual HKCU Path check into the release checklist.

## Questions
none
