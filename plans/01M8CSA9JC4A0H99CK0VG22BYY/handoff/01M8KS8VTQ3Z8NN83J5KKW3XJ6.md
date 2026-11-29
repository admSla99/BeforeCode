---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T13:52:48Z
agent: claude-code
task: T-7
done: true
---

Documented bfc update: README, docs/design.md, CLAUDE.md package layout, ADR 0018

## Changed
README.md: bfc --version, an Update paragraph (bfc update, --check exit codes, <version>; go install builds and agents). docs/design.md: new "Updating bfc" section after the plan check, internal/update in the package layout. CLAUDE.md: internal/update in the package layout. docs/adr/0018-self-update.md (new): redirect lookup without the GitHub API, BFC_RELEASES_URL, checksum, in-place replacement through .old, versions and pre-releases, dev builds and agents, only when asked; --force for dev builds recorded as left out of the approved plan. Commit 79d1d07.

## Acceptance criteria
none directly (documentation Task). AC-15: go test ./... and golangci-lint pass (run at T-6; T-7 changed only Markdown, go build ./... passes).

## Tests
go build ./...; full suite and lint from T-6 (737 passed, 0 issues).

## Left
none. All Tasks of bfc-4a0h are completed; next is one pull request for the plan.

## Questions
none
