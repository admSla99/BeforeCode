---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T13:03:46Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/3286f671ca09b594/c3c13c0c-f670-4a66-a72f-c1e679ee3720/scratchpad/mut/a test -vet=off -count=1 ./internal/agent/claude -run 'Words|Interrupt|SecondResult'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestACommandLineWithWordsHasNoPrompt (0.00s)
          words_test.go:265: CommandLine = ["claude" "-p" "--input-format" "stream-json" "--replay-user-messages" "--output-format" "stream-json" "--verbose" "--strict-mcp-config" "--model" "opus" "--" "go"], want ["claude" "-p" "--input-format" "stream-json" "--replay-user-messages" "--output-format" "stream-json" "--verbose" "--strict-mcp-config" "--model" "opus"]
      --- FAIL: TestASecondResultHasTheUsageOfItsTurn (0.47s)
          words_test.go:256: without the usage of the turn: [4 21], want 4 and none
      --- FAIL: TestWordsDuringACommandAreReadInTheSameTurn (0.56s)
          words_test.go:133: events = ["text" "result"], want ["words one" "words two" "text" "result"]
      --- FAIL: TestWordsAtTheEndOfATurnGetOneMore (2.47s)
          words_test.go:166: events = ["text" "result" "text" "result"], want ["text" "result" "words late" "text" "result"]
      --- FAIL: TestCancellingATurnWithWordsInterruptsIt (10.49s)
          words_test.go:193: the turn ended after 5.0016573s, want an interrupt and no kill
          words_test.go:195: events = ["text" "error"], want ["text" "error" "error"]
          words_test.go:197: the interrupted turn used <nil>
          words_test.go:203: no interrupt in the input:
              {"message":{"content":[{"type":"text","text":"--go"}],"role":"user"},"type":"user","uuid":"c713572e-691b-49df-b0e9-b0e83601432f"}
          words_test.go:193: the turn ended after 5.0020653s, want an interrupt and no kill
          words_test.go:195: events = ["text" "error"], want ["text" "error" "error"]
          words_test.go:197: the interrupted turn used <nil>
          words_test.go:203: no interrupt in the input:
              {"message":{"content":[{"type":"text","text":"--go"}],"role":"user"},"type":"user","uuid":"7b08ac72-5117-4887-beaf-cd2db0c8a12a"}
              {"message":{"content":[{"type":"text","text":"Wait."}],"role":"user"},"type":"user","uuid":"2268d32e-f2fe-4a8a-b7ab-d998ca98af2a"}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/agent/claude	12.936s
      FAIL
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/3286f671ca09b594/c3c13c0c-f670-4a66-a72f-c1e679ee3720/scratchpad/mut/b test -vet=off -count=1 ./internal/agent/claude -run 'IgnoresTheInterrupt|GetsNoWords'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestASessionThatIgnoresTheInterruptIsKilled (0.45s)
          words_test.go:219: killed after 1.5501ms, want about 5s
      --- FAIL: TestATurnThatGetsNoWordsEnds (20.43s)
          words_test.go:173: the turn did not end; got [{Kind:text Text:hi Tool: ToolID: Input:null Session:af62e7a3-81bf-4feb-8823-550215fc2f29 WordsID: Err:<nil> Usage:<nil>} {Kind:result Text:hi Tool: ToolID: Input:null Session:af62e7a3-81bf-4feb-8823-550215fc2f29 WordsID: Err:<nil> Usage:0xdd0533c2040}]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/agent/claude	21.676s
      FAIL
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=3 ./internal/agent/...
    result: passed
    rejects: false
    output: |-
      ?   	github.com/admSla99/BeforeCode/internal/agent	[no test files]
      ok  	github.com/admSla99/BeforeCode/internal/agent/claude	16.825s
---

The Claude Code adapter takes words during a turn, says when they were read, and interrupts a turn before it kills the process.

## Changed
- `internal/agent`: `Task.Words` (channel of `Words{ID, Text}`), the Event kind `Read` ("words") with `WordsID`.
- `internal/agent/claude/input.go` (new) and `claude.go`: stream-json input when `Words` is set, the input closes after the result of the last turn, a cancelled ctx sends `interrupt` and the process is killed after 5 s. A second result in one process never counts the sum of the session as its turn.
- `testdata/fakeclaude/words.go`: the fake behaves like Claude Code 2.1.356 with that input; the prompt is still recorded as the last argument. `testdata/README.md` has what the real one showed, also that an interrupt with unread words starts another turn: the adapter kills the process then, after the turn and its command ended.
- No role sets `Words` yet; every session starts as before.

## Acceptance criteria
- AC-1, AC-2, AC-3, AC-10: the adapter's part, by `internal/agent/claude/words_test.go`. The runner's part is T-2.

## Tests
`go test -count=3 ./internal/agent/...` passes; every new test failed against two broken copies of the adapter.

## Left
none

## Questions
none
