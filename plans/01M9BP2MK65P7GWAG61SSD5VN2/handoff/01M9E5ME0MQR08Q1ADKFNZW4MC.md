---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-09T19:49:06Z
agent: claude-code
task: T-2
done: true
---

Comment, reply and ask through bfc comment/reply/ask
## Changed
service discussion.go (Comment, Ask, Reply), Composer.svelte with errors kept under the box; fakebfc logs calls.
## Acceptance criteria
- AC-4: TestCommentRunsBfcComment, TestDiscussionInTwoClones (ref plan.md#approach reaches ben), PlanView comment on a heading test
- AC-5: TestReplyAndAskRunBfc, TestDiscussionInTwoClones (reply answers the Question)
- AC-9: TestWriteErrorsCarryBfcsText, Composer test keeps text
## Tests
desktop: go test ./... (fake bfc and real bfc in two clones), go vet, golangci-lint clean, npm run check 0 errors, npm test 34 passed, wails3 build ok. Commit 4fc639a.
## Left
none
## Questions
none
