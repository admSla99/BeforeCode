---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-09T19:58:06Z
agent: claude-code
task: T-1
done: true
---

Approve box and blocked-reason line driven by actions
## Changed
frontend ApproveBox.svelte under the document; PlanView header shows approvals; service PlanDetail Actions, Approvers.
## Acceptance criteria
- AC-1: ApproveBox.test.ts identity and note; PlanView approvals in the header
- AC-4: ApproveBox.test.ts reason without button; TestApproveInTwoClones (author not allowed with reason)
- AC-5: TestApproveInTwoClones (open Question blocks, reason names it; allowed after the answer); ApproveBox.test.ts
## Tests
desktop: go test ./... (fake bfc and real bfc in two clones), golangci-lint clean, npm run check 0 errors, npm test 49 passed, wails3 build ok. Commit abad023.
## Left
none
## Questions
none
