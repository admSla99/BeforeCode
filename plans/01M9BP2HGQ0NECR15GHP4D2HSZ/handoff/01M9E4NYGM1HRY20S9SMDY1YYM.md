---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-09T19:32:27Z
agent: claude-code
task: T-4
done: true
---

desktop CI job on Linux, macOS and Windows, lint of desktop/
## Changed
.github/workflows/ci.yml: job desktop (vet, test, npm ci/check/test, wails3 build; golangci-lint on Linux). Existing jobs unchanged.
## Acceptance criteria
- AC-1: wails3 build passes on ubuntu, macos, windows in CI (PR #187)
- AC-7: CI green on all three; root go.mod has no Wails dependency and the CGO_ENABLED=0 build job passes
## Tests
PR #187 CI: 7 checks passed
## Left
none
## Questions
none
