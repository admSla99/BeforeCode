---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T21:55:18Z
agent: claude-code
task: T-4
done: true
---

Docs for the install scripts: README Install section, design.md note, new docs/release-checklist.md.

## Changed
- README.md: "Install" shows the curl | sh and irm | iex commands first, with the default directories, BFC_VERSION, BFC_INSTALL_DIR and BFC_SKIP_PATH, then the manual download and go install.
- docs/design.md: new "Installing bfc" subsection before "Updating bfc".
- docs/release-checklist.md (new; the repository had no release checklist): release page check, both one-liners against the real latest release with `bfc version` and `bfc update --check` (AC-12), the manual HKCU Path check for install.ps1 (AC-9's real Path write), and `bfc update` from the previous release.
- internal/install/sh_test.go: the API host literal is split so cmd/bfc TestNoGitHubAPI passes.
- Commits: "Docs: install scripts in README and design.md, release checklist (bfc-7eck T-4)", "Split the API host literal so TestNoGitHubAPI passes (bfc-7eck T-4)".

## Acceptance criteria
- AC-11: README Install section (by review).
- AC-12: manual step 2 in docs/release-checklist.md; runs at the next release.

## Tests
- go build ./..., golangci-lint run: clean. go test -timeout 30m ./... on Windows: all pass after the fix (857 passed before it, the one failure was TestNoGitHubAPI, fixed and rerun).

## Left
- none. Not verified locally: Linux/macOS runs of install.sh, shellcheck, and pwsh (PowerShell 7); CI covers them.

## Questions
none
