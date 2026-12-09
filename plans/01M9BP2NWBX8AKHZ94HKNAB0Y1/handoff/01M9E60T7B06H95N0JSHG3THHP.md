---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-09T19:55:51Z
agent: claude-code
task: T-2
done: true
---

Turn runner: bfc answer streamed, stop, retry, missing claude, one per plan
## Changed
bfccli.Stream; service turns.go (Answer, StopAnswer, StopAll, Answering, turn events); main.go turn event and OnShutdown StopAll; App stops the turn when leaving the plan; MessageItem running/failed states.
## Acceptance criteria
- AC-3: TestAskClaudeStreamsAndAnswers, TestClaudeAnswersInTwoClones (second clone sees Question and reply), claude.test.ts running turn
- AC-4: TestOneTurnPerPlanAndStop, claude.test.ts Stop
- AC-5: TestFailedTurnAndRetry, claude.test.ts Retry
- AC-6: TestFailedTurnAndRetry (missing claude), claude.test.ts not installed
- AC-8: TestOneTurnPerPlanAndStop (one per plan, StopAll), disabled actions while running
## Tests
desktop: go test ./... (fake bfc; real bfc answer with the fake Claude Code in two clones), go vet, golangci-lint clean, npm run check 0 errors, npm test 43 passed, wails3 build ok. Commits ec48a8d and the lint fix after it.
## Left
none
## Questions
none
