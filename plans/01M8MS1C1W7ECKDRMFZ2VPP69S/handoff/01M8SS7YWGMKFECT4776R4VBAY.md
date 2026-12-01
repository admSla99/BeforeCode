---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T21:47:45Z
agent: claude-code
task: T-2
done: true
---

install.sh at the repository root: POSIX sh install from a release with SHA-256 check, BFC_VERSION/--version, BFC_INSTALL_DIR/--dir, PATH hint.

## Changed
- install.sh: detects OS/arch via uname (linux/darwin, amd64/arm64), resolves the tag from BFC_VERSION or the /releases/latest redirect (curl -w redirect_url, or wget --max-redirect=0), refuses a pre-release as latest, downloads checksums.txt and the archive into a mktemp dir (removed by trap), checks SHA-256 (sha256sum or shasum -a 256), extracts only bfc, installs atomically (.bfc.new.$$ then mv) into $HOME/.local/bin or BFC_INSTALL_DIR, prints `bfc version` and an `export PATH=...` line when the directory is not on PATH. Also BFC_BASE_URL for tests.
- internal/install/sh_test.go: tests against the fake release. On a Windows host they run under Git Bash with a fake uname reporting Linux x86_64; on Linux/macOS the real uname.
- .gitattributes: install.sh and install.ps1 LF. .github/workflows/ci.yml: `shellcheck --shell=sh install.sh` in the Lint job.
- Commit: "install.sh: one-command install on Linux and macOS with checksum check (bfc-7eck T-2)".

## Acceptance criteria
- AC-1: TestShInstallsLatestRelease.
- AC-2: TestShInstallsPinnedVersion (BFC_VERSION, --version, --version=), TestShDirFlag.
- AC-3: TestShRefusesBadChecksum (mismatch, missing line).
- AC-4: TestShMissingArchiveOrUnsupportedArch.
- AC-5: TestShDefaultDirAndPathHint, TestShNoPathHintWhenDirOnPath (skipped on Windows).
- AC-6: TestShRunsUnderDash; shellcheck runs in CI only (not run locally: no shellcheck on this machine).
- AC-10 (sh part): TestShRefusesPreReleaseAsLatest, assertOnlyReleaseRequests, TestScriptsDoNotCallGitHubAPI (add install.ps1 to it in T-3).

## Tests
- go test ./internal/install on Windows (Git Bash sh and dash): all pass. go build ./..., golangci-lint: clean. Linux/macOS and shellcheck verified only by CI.

## Left
- none for T-2. T-3: add installPs1 to TestScriptsDoNotCallGitHubAPI.

## Questions
none
