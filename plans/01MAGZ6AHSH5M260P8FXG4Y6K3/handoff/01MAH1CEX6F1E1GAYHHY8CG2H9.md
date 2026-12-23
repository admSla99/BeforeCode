---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:48:15Z
agent: claude-code
task: T-3
done: true
checks:
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=3 -run 'TestUsage|EverySessionAppends|WithoutAReport|CannotBeWritten' ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t33.668s"
  - command: go test -count=1 ./internal/docscheck ./internal/agent/claude ./internal/doctor
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.365s
      ok  	github.com/admSla99/BeforeCode/internal/agent/claude	1.817s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	1.386s
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/9bf18cad-330d-4a1d-860e-61fd62405517/scratchpad/m301/no-cache-write -count=1 -run TestUsage ./cmd/bfc
    result: passed
    rejects: true
    output: "        firstmate  1         2      2           0            2       $0.0200\n        grill      1         1      1           0            1       $0.0100\n        total      5         19     303         0            52      $0.7810\n        \n        The cost is at API list prices, as Claude Code reports it.\n        1 session reported nothing, so the sums are too low.\n        2 lines of the log could not be read.\n--- FAIL: TestUsageJSON (1.34s)\n    usage_test.go:132: sums of bfc-0f01 = {Name:bfc-0f01 Sessions:3 NotReported:1 Input:16 CacheRead:300 CacheWrite:0 Output:49 CostUSD:0}\n--- FAIL: TestUsageOfOnePlan (1.53s)\n    usage_test.go:81: row task = [\"2\" \"11\" \"200\" \"0\" \"42\" \"$0.2510\"], want [\"2\" \"11\" \"200\" \"30\" \"42\" \"$0.2510\"] in:\n        ROLE    SESSIONS  INPUT  CACHE READ  CACHE WRITE  OUTPUT  COST\n        review  1         5      100         0            7       $0.5000\n        task    2         11     200         0            42      $0.2510\n        total   3         16     300         0            49      $0.7510\n        \n        The cost is at API list prices, as Claude Code reports it.\n        1 session reported nothing, so the sums are too low.\n        2 lines of the log could not be read.\n    usage_test.go:82: row review = [\"1\" \"5\" \"100\" \"0\" \"7\" \"$0.5000\"], want [\"1\" \"5\" \"100\" \"20\" \"7\" \"$0.5000\"] in:\n        ROLE    SESSIONS  INPUT  CACHE READ  CACHE WRITE  OUTPUT  COST\n        review  1         5      100         0            7       $0.5000\n        task    2         11     200         0            42      $0.2510\n        total   3         16     300         0            49      $0.7510\n        \n        The cost is at API list prices, as Claude Code reports it.\n        1 session reported nothing, so the sums are too low.\n        2 lines of the log could not be read.\n    usage_test.go:83: row total = [\"3\" \"16\" \"300\" \"0\" \"49\" \"$0.7510\"], want [\"3\" \"16\" \"300\" \"50\" \"49\" \"$0.7510\"] in:\n        ROLE    SESSIONS  INPUT  CACHE READ  CACHE WRITE  OUTPUT  COST\n        review  1         5      100         0            7       $0.5000\n        task    2         11     200         0            42      $0.2510\n        total   3         16     300         0            49      $0.7510\n        \n        The cost is at API list prices, as Claude Code reports it.\n        1 session reported nothing, so the sums are too low.\n        2 lines of the log could not be read.\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc\t1.661s\nFAIL"
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/9bf18cad-330d-4a1d-860e-61fd62405517/scratchpad/m301/missing2 -count=1 -run TestUsage ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestUsageWithoutAReadableLog (0.78s)
          usage_test.go:148: bfc [usage]: the usage log cannot be read: open C:\Users\Adam\AppData\Local\Temp\TestUsageWithoutAReadableLog3691874203\001\repo\.git\beforecode\usage.jsonl: The system cannot find the path specified.
              Error: the usage log cannot be read: open C:\Users\Adam\AppData\Local\Temp\TestUsageWithoutAReadableLog3691874203\001\repo\.git\beforecode\usage.jsonl: The system cannot find the path specified.
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	1.680s
      FAIL
---

bfc usage sums the usage log per plan and per role.

## Changed
cmd/bfc/usage.go (new), root.go, docs/design.md, docs/guide.md, CONTEXT.md (Usage log).

## Acceptance criteria
AC-7, reading: TestUsageWithoutAReadableLog. AC-8: TestUsageSumsPerPlanAndPerRole, TestUsageOfOnePlan, TestUsageJSON. AC-9: a real run in a throwaway repository, a Task, its review and two First mate turns. Claude Code's own result lines and bfc usage both say 0.563705 USD and 6463/622611/109857/6196 tokens; total_cost_usd added up would say 0.770583.

## Tests
Five broken copies, each caught.

## Left
none

## Questions
none
