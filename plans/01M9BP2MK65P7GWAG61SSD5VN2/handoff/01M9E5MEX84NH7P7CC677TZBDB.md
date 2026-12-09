---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-09T19:49:07Z
agent: claude-code
task: T-3
done: true
---

Sync loop and status
## Changed
service sync.go: OpenRepository loop (at once, every 15 s while focused), SyncNow, SetFocused, sync event; App reloads on changed, status line, refresh button, focus/blur.
## Acceptance criteria
- AC-6: TestSyncLoop (timer while focused, not while blurred), TestDiscussionInTwoClones (ben sees after sync)
- AC-8: TestSync (offline, conflict), TestDiscussionInTwoClones offline write pushed by the next sync; syncText test
## Tests
desktop: go test ./... (fake bfc and real bfc in two clones), go vet, golangci-lint clean, npm run check 0 errors, npm test 34 passed, wails3 build ok. Commit 4fc639a.
## Left
none
## Questions
none
