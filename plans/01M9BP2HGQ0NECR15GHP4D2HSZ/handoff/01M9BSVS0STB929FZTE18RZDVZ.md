---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:44:55Z
agent: claude-code
task: T-1
done: true
---

Wails v3.1.0 Svelte+TS app scaffolded in desktop/ as its own module
## Changed
desktop/ from the official svelte template (mobile targets dropped), product BeforeCode, binary bfc-desktop; desktop/README.md; .gitignore; CLAUDE.md commands. Commit b9d593c.
## Acceptance criteria
- AC-1: wails3 build succeeds and the window opens on Windows locally; Linux/macOS via CI (PR #187)
- AC-7: partly, root go.mod has no Wails dependency
## Tests
desktop: go vet, go test ./... (bfccli, service), golangci-lint (0 issues), npm run check (0 errors), npm test (6 passed), wails3 build on Windows; root go build ./... unaffected (no desktop package in the root module)
## Left
none
## Questions
none
