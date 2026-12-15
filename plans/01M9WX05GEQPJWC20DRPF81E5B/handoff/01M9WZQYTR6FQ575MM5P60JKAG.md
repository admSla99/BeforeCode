---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:54:46Z
agent: claude-code
task: T-3
done: true
---

ADR 0005 describes the batched read; bfc submit with 500 plans takes 1.3-3.8 s (was 48-78 s); the two slow tests are under 60 s

## Changed
docs/adr/0005-index-cache.md: all changed plans are read with one `git ls-tree -r -t` of plans/ and one `git cat-file --batch` (blob IDs on stdin), then parsed without git. Commit 4504faa. No change to cmd/bfc/hook_test.go or ask_test.go: no comment there explains their slowness by per-plan reads (the 32K command-line comment in TestReplyFindsTheMessageAmongManyPlans stays true).

## Acceptance criteria
AC-6: covered. bfc submit in the many-plans fixture (500 plans, 499 of them not in the index), timed in-process with a throwaway test that is not committed, 3 rounds on this machine: after 1.28 s, 3.78 s, 1.27 s; before (main 65db947): 53.2 s, 47.6 s, 77.6 s.
AC-7: covered on this machine. Full `go test -count=1 ./cmd/bfc`: package passed, 423 tests, wall 254 s; TestHookAnswersWithin200msWith500Plans 2.1 s (its fixture was already built by another test), TestReplyFindsTheMessageAmongManyPlans 41.9 s (d9kh baseline 178.0 and 133.5 s). The two tests alone with -run: after 18.5 s and 19.2 s; before 63.5 s and 71.7 s. The Windows CI shards still need checking on the pull request.
AC-8: covered by the ADR change.

## Tests
go build ./... ok; go test -count=1 ./cmd/bfc ok (423 tests, 254 s); ./internal/index and ./internal/store passed in T-1/T-2.

## Left
Check the Windows CI shard times of the two tests on the pull request (AC-7).

## Questions
none
