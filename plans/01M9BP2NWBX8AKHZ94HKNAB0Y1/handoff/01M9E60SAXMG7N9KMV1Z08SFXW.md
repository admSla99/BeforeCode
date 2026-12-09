---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-09T19:55:51Z
agent: claude-code
task: T-1
done: true
---

Ask Claude entry points and question box
## Changed
PlanView: Ask Claude on headings/criteria and on a text selection (floating button); Discussion: Ask Claude about the plan and the question box with ref and quote; claude.ts quoteBody, nearestRef; service AskClaude (bfc ask --to ai).
## Acceptance criteria
- AC-1: claude.test.ts asks about a heading; TestAskClaudeStreamsAndAnswers (bfc ask --to ai --ref)
- AC-2: claude.test.ts quotes the selection, finds the heading or criterion above (intent.md in the Intent)
## Tests
desktop: go test ./... (fake bfc; real bfc answer with the fake Claude Code in two clones), go vet, golangci-lint clean, npm run check 0 errors, npm test 43 passed, wails3 build ok. Commits ec48a8d and the lint fix after it.
## Left
none
## Questions
none
