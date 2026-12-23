---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:37:20Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=5 ./internal/agent/claude
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/agent/claude\t2.337s"
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/9bf18cad-330d-4a1d-860e-61fd62405517/scratchpad/m301/sum-of-session -count=1 ./internal/agent/claude
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAResumedTurnHasTheUsageOfThatTurnAlone (0.45s)
          usage_test.go:61: usage = &{Models:[{Model:claude-haiku-5-5 Input:4 CacheRead:976 CacheWrite:1155 Output:152 CostUSD:0.00031716}] Duration:587ms}, want {Models:[{Model:claude-haiku-5-5 Input:2 CacheRead:976 CacheWrite:179 Output:4 CostUSD:4.776e-05}] Duration:587ms}
          usage_test.go:75: total_cost_usd = 0.00031716, usage = &{Models:[{Model:claude-haiku-5-5 Input:4 CacheRead:976 CacheWrite:1155 Output:152 CostUSD:0.00031716}] Duration:587ms}; want the turn to cost less than the session
          usage_test.go:90: a resumed turn of an older Claude Code: {Kind:result Text:two. Tool: ToolID: Input:null Session:17d34fb6-0384-4155-9dfe-d9a760a3cbc2 Err:<nil> Usage:0x26fae1d6be0}, usage &{Models:[{Model:claude-haiku-5-5 Input:4 CacheRead:976 CacheWrite:1155 Output:152 CostUSD:0.00031716}] Duration:587ms}; want a Result without usage
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/agent/claude	1.569s
      FAIL
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/9bf18cad-330d-4a1d-860e-61fd62405517/scratchpad/m301/failed-without -count=1 ./internal/agent/claude
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAFailedTurnHasTheUsageOfItsResultLine (0.44s)
          usage_test.go:104: usage = <nil>, want {Models:[{Model:claude-haiku-5-5 Input:1235 CacheRead:0 CacheWrite:0 Output:17 CostUSD:0.00013199999999999998}] Duration:934ms}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/agent/claude	1.872s
      FAIL
---

The Claude adapter reports the usage of each turn per model.

## Changed
internal/agent/agent.go: Usage and ModelUsage on Event. internal/agent/claude/claude.go: read model_usage_since_last_result, or modelUsage of a new session. testdata/usage-*.jsonl: three real recordings.

## Acceptance criteria
AC-1: TestAResultHasTheUsageOfEachModel. AC-2: TestAResumedTurnHasTheUsageOfThatTurnAlone. AC-3: TestAFailedTurnHasTheUsageOfItsResultLine.

## Tests
Each test fails on a broken copy: the sum of the session, a resumed session read as new, a failed turn without usage, zero for none.

## Left
none

## Questions
none
