---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T20:37:18Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go test -count=1 ./internal/index -run TestAnIndexFromBeforeGatesInWordsIsRebuilt
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAnIndexFromBeforeGatesInWordsIsRebuilt (0.12s)
          version_test.go:59: Check = {Built:true Problem: RefCommit:1534bf4901074204019af70d18e3ad6d7e34887c}, want an index of another version
          version_test.go:63: plans = [{ID:01MAZ5WERK1QX3SE53J6B0HJ48 ShortID:bfc-1qx3 Status:{State:in-review ShortID:bfc-1qx3 Author:{Name:Ada Lovelace Email:ada@example.com} RequiredApprovals:1 SelfApproval:false Approvers:[] Tasks:map[T-1:{State:claimed Claim:{Event:01MAZ61YJ8Y1X9B68BQZQ2PXHS Holder:{Name:Ada Lovelace Email:ada@example.com} Agent:claude-code} Handoff:}] SkippedCheck: MergedPRs:[]} Title:In words Labels:[search] LastActivity:2026-12-28 20:36:16 +0000 UTC Intent:[] Plan:[]}], want the plan done
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/index	0.137s
      FAIL
  - command: go test -count=1 -overlay /tmp/claude-1001/-home-ubuntu-Projects-BeforeCode/a1f89790-bc3f-4ec8-840c-a0e5f9e50d96/scratchpad/overlay.json ./internal/index -run TestAnotherDerivedStateNeedsAnotherSchemaVersion
    result: passed
    rejects: true
    output: |-
      se,"Approvers":["jana@example.com"],"Tasks":{"T-1":{"state":"claimed","claim":{"event":"01M7HSJP00C9H64RK2C9H64RK2","holder":{"name":"Jana","email":"jana@example.com"},"agent":"claude-code"}}},"SkippedCheck":"","MergedPRs":null}
              claimed twice: {"State":"in-progress","ShortID":"bfc-test","Author":{"name":"Ada Lovelace","email":"ada@example.com"},"RequiredApprovals":1,"SelfApproval":false,"Approvers":["jana@example.com"],"Tasks":{"T-1":{"state":"claimed","claim":{"event":"01M7HSJP00C9H64RK2C9H64RK2","holder":{"name":"Jana","email":"jana@example.com"},"agent":"claude-code"}}},"SkippedCheck":"","MergedPRs":null}
              paused: {"State":"in-progress","ShortID":"bfc-test","Author":{"name":"Ada Lovelace","email":"ada@example.com"},"RequiredApprovals":1,"SelfApproval":false,"Approvers":["jana@example.com"],"Tasks":{"T-1":{"state":"paused","claim":{"event":"01M7HSJP00C9H64RK2C9H64RK2","holder":{"name":"Jana","email":"jana@example.com"},"agent":"claude-code"},"handoff":"01MAM2D1NM4ANX1GSFTES76M7S"}},"SkippedCheck":"","MergedPRs":null}
              completed: {"State":"in-progress","ShortID":"bfc-test","Author":{"name":"Ada Lovelace","email":"ada@example.com"},"RequiredApprovals":1,"SelfApproval":false,"Approvers":["jana@example.com"],"Tasks":{"T-1":{"state":"completed","claim":{"event":"01M7HSJP00C9H64RK2C9H64RK2","holder":{"name":"Jana","email":"jana@example.com"},"agent":"claude-code"},"handoff":"01MAM2D1NM4ANX1GSFTES76M7S"}},"SkippedCheck":"","MergedPRs":null}
              done: {"State":"done","ShortID":"bfc-test","Author":{"name":"Ada Lovelace","email":"ada@example.com"},"RequiredApprovals":0,"SelfApproval":false,"Approvers":null,"Tasks":{"T-1":{"state":"completed","claim":{"event":"01M7HSJP00C9H64RK2C9H64RK2","holder":{"name":"Jana","email":"jana@example.com"},"agent":"claude-code"},"handoff":"01MAM2D1NM4ANX1GSFTES76M7S"}},"SkippedCheck":"","MergedPRs":null}
              done without a claim: {"State":"approved","ShortID":"bfc-test","Author":{"name":"Ada Lovelace","email":"ada@example.com"},"RequiredApprovals":1,"SelfApproval":false,"Approvers":["jana@example.com"],"Tasks":null,"SkippedCheck":"","MergedPRs":null}
              done by an agent: {"State":"in-progress","ShortID":"bfc-test","Author":{"name":"Ada Lovelace","email":"ada@example.com"},"RequiredApprovals":1,"SelfApproval":false,"Approvers":["jana@example.com"],"Tasks":{"T-1":{"state":"completed","claim":{"event":"01M7HSJP00C9H64RK2C9H64RK2","holder":{"name":"Jana","email":"jana@example.com"},"agent":"claude-code"},"handoff":"01MAM2D1NM4ANX1GSFTES76M7S"}},"SkippedCheck":"","MergedPRs":null}
              done by an agent in words: {"State":"done","ShortID":"bfc-test","Author":{"name":"Ada Lovelace","email":"ada@example.com"},"RequiredApprovals":0,"SelfApproval":false,"Approvers":null,"Tasks":{"T-1":{"state":"completed","claim":{"event":"01M7HSJP00C9H64RK2C9H64RK2","holder":{"name":"Jana","email":"jana@example.com"},"agent":"claude-code"},"handoff":"01MAM2D1NM4ANX1GSFTES76M7S"}},"SkippedCheck":"","MergedPRs":null}
              done without a plan check: {"State":"done","ShortID":"bfc-test","Author":{"name":"Ada Lovelace","email":"ada@example.com"},"RequiredApprovals":0,"SelfApproval":false,"Approvers":null,"Tasks":{"T-1":{"state":"claimed","claim":{"event":"01M7HSJP00C9H64RK2C9H64RK2","holder":{"name":"Jana","email":"jana@example.com"},"agent":"claude-code"}}},"SkippedCheck":"01MAM4K8CPW25NRGPC4QZREKVE","MergedPRs":null}
              done for merged pull requests: {"State":"done","ShortID":"bfc-test","Author":{"name":"Ada Lovelace","email":"ada@example.com"},"RequiredApprovals":0,"SelfApproval":false,"Approvers":null,"Tasks":{"T-1":{"state":"claimed","claim":{"event":"01M7HSJP00C9H64RK2C9H64RK2","holder":{"name":"Jana","email":"jana@example.com"},"agent":"claude-code"}}},"SkippedCheck":"","MergedPRs":[12,14]}
              closed: {"State":"closed","ShortID":"bfc-test","Author":{"name":"Ada Lovelace","email":"ada@example.com"},"RequiredApprovals":0,"SelfApproval":false,"Approvers":null,"Tasks":null,"SkippedCheck":"","MergedPRs":null}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/index	0.023s
      FAIL
  - command: go test -count=5 ./internal/index -run 'TestAnIndexFromBeforeGatesInWordsIsRebuilt|TestAnotherDerivedStateNeedsAnotherSchemaVersion'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/index\t0.592s"
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=1 ./internal/index ./internal/doctor
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/index	2.657s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	0.815s
---

An index written by bfc v0.5.0 to v0.9.0 is rebuilt, and a test guards the next change of core.Derive.

## Changed
- internal/index/index.go: schemaVersion 8.
- internal/index/version_test.go, export_test.go, testdata/derived-8.txt: the two tests and the recorded states.
- docs/adr/0005-index-cache.md: the test and its limit.
- Commit 227c20f.

## Acceptance criteria
- AC-1, AC-2: covered by TestAnIndexFromBeforeGatesInWordsIsRebuilt.
- AC-3: covered by TestAnotherDerivedStateNeedsAnotherSchemaVersion.

## Tests
Each new test failed against code it should reject and passed 5 times in a row; go build ./... and the tests of internal/index and internal/doctor pass. The full suite and golangci-lint are left to CI.

## Left
none

## Questions
none
