---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T12:32:37Z
agent: claude-code
task: T-2
done: true
---

Desktop service tests wait, through SetSyncEmitter, for the background syncs their writes and Approvals start

## Changed
Commit 3684b9a. desktop/internal/service/discussion_test.go: countSyncs(s) sets a sync emitter that counts finished syncs; wait(t, n) waits up to 10 s until n have finished. TestCommentRunsBfcComment waits for 2, TestReplyAndAskRunBfc for 4, TestApproveRunsBfcApprove (approve_test.go) for 2, before their checks. clones_test.go: TestDiscussionInTwoClones waits for 7 syncs of Ana and 4 of Ben, and TestApproveInTwoClones (matched by -run TestApprove) for 5 of Ben, explicit ones included, as their comments count. No product code changed; no test or check removed.

## Acceptance criteria
AC-3: covered. go test -count=30 -run 'TestReplyAndAskRunBfc|TestApprove' ./internal/service passed without -race; -race could not run locally (no C compiler, CGO off) and is left to CI on Linux and macOS.

## Tests
go vet ./internal/service ok; go build ./... ok; go test -count=30 -run 'TestReplyAndAskRunBfc|TestApprove' ./internal/service ok (372 s); go test -count=1 ./internal/service ok (25 s).

## Left
none

## Questions
none
