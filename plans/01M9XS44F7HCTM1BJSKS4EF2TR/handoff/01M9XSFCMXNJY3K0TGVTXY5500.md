---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T21:24:28Z
agent: claude-code
task: T-2
done: true
---

bfc submit --json prints the plan in the shape of bfc approve --json

## Changed
- cmd/bfc/review.go: `bfc submit` has `--json`; new `runReviewJSON` (planJSON fields plus `approvers`, never null) shared by submit and approve.
- cmd/bfc/review_test.go: TestSubmitJSON.
- Commit 7d7175b.

## Acceptance criteria
- AC-4: covered by TestSubmitJSON (JSON with short_id, state in-review, approvals 0, required_approvals 2 from the config, approvers []; plain output is exactly "<id>  in-review (needs 1 approval)").

## Tests
go build ./..., go vet ./cmd/bfc, gofmt; go test -count=1 ./cmd/bfc -run 'TestSubmit|TestApprove|TestTheAuthor': pass.

## Left
none. T-3 calls `bfc submit <id> --json` from the Desktop service.

## Questions
none
