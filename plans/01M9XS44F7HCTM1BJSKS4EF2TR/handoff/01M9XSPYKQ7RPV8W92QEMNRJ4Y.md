---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T21:28:36Z
agent: claude-code
task: T-3
done: true
---

Desktop app submits drafts: Service.Submit and the submit part of the Gate box

## Changed
- desktop/internal/service/submit.go: Submit(dir, id) runs `bfc submit <id> --json`, returns GateResult and starts a sync. approve.go: Approved renamed GateResult (both Gates return it).
- desktop/frontend/src/lib/ApproveBox.svelte: for a draft, "Submit for review" with the config line and a Submit button when the `submit` action is allowed; bfc's reason to the plan author when not; nothing to other viewers. Errors stay in the box. Kept the file name (bfc-x7dq may rename it ReviewBox).
- PlanView.svelte and App.svelte pass onsubmit; App reloads the plan after a submit, so the approve part follows under self-approval. api.ts exports GateResult; bindings regenerated.
- desktop/internal/bfccli/testdata/fakebfc unchanged: its `<command>.json` fallback already serves submit.
- Commit 94a0c87.

## Acceptance criteria
- AC-1: TestSubmitRunsBfcSubmit, TestSubmitInTwoClones (real bfc, self-approval from config, author may approve next), vitest "submits a draft".
- AC-2: TestSubmitRefusal, vitest "shows the author why a draft cannot be submitted".
- AC-3: TestSubmitInTwoClones (ben refused), vitest "shows nothing to a viewer who is not the author of a draft".
- AC-6: vitest "offers no withdraw, close or done".

## Tests
desktop: go build, go test -count=1 ./... (45 pass), golangci-lint (no issues); frontend: npm run check (0 errors), npm test (54 pass).

## Left
none

## Questions
none
