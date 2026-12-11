---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T17:15:28Z
agent: claude-code
task: T-3
done: true
---

Release workflow: GoReleaser draft, desktop matrix job (test, build, pack, upload), publish job with checksums-desktop.txt

## Changed
.goreleaser.yaml: release.draft: true (only change). .github/workflows/release.yml: release job uploads dist/bfc_*.{tar.gz,zip} as artifact "dist"; desktop job (needs release) on windows-latest, macos-latest, ubuntu-latest with CI's desktop setup runs go test ./..., npm ci, wails3 build (wails3 package on macOS for bin/bfc-desktop.app), downloads dist, runs build/release/pack.sh (which checks the bundled bfc version prints the tag) and gh release upload --clobber; publish job (needs desktop) downloads the bfc-desktop_* assets, fails unless there are 3, writes checksums-desktop.txt with sha256sum, uploads it and runs gh release edit --draft=false. Commit 24e858d.

## Acceptance criteria
AC-5, AC-19: implemented; can only be verified by pushing a v* tag (no local GoReleaser/actionlint run; actionlint via go run was not allowed here). YAML parses.
AC-6: the pack step runs on each runner and fails unless bfc version prints the tag.

## Tests
YAML of both files parses; no workflow run. release-config.yml runs goreleaser check on the PR because .goreleaser.yaml changed.

## Left
Verify on the first v* tag (or a test tag on a fork) that the draft is published with the 3 Desktop archives and checksums-desktop.txt.

## Questions
none
