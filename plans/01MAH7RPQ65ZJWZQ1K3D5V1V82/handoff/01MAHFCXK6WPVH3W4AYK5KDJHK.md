---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:53:10Z
agent: claude-code
task: T-2
done: true
checks:
  - command: npm run check
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 check
      > tsc -p tsconfig.node.json && tsc -p tsconfig.web.json && tsc -p tsconfig.e2e.json
  - command: npm test
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 test
      > vitest run


       RUN  v5.1.2 C:/Users/Adam/.t3/worktrees/BeforeCode/bfc-5zjw-desktop-app-on-51c882a92458f81e/desktop/app


       Test Files  7 passed (7)
            Tests  59 passed | 2 skipped (61)
         Start at  13:52:52
         Duration  1.18s (tests 85%, import 7%, transform 5%, worker 3%)
  - command: npm test
    result: passed
    rejects: true
    output: |2-

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[19/21]⎯

       FAIL  |main| src/shared/decode.test.ts > keeps what bfc prints and drops fields the app does not know
      Error: options is not a list
       ❯ fail src/shared/decode.ts:39:9
           37|
           38| function fail(at: string, what: string): never {
           39|   throw new Error(`${at || "the answer"} is not ${what}`);
             |         ^
           40| }
           41|
       ❯ Object.<anonymous> src/shared/decode.ts:54:68
       ❯ src/shared/decode.ts:64:70
       ❯ Module.<anonymous> src/shared/decode.ts:64:37
       ❯ src/shared/decode.test.ts:59:20

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[20/21]⎯

       FAIL  |main| src/shared/decode.test.ts > names the field that has another type
      AssertionError: expected [Function] to throw error including '[1].author.name is not a string' but got '[0].labels is not a list'

      Expected: "[1].author.name is not a string"
      Received: "[0].labels is not a list"

       ❯ src/shared/decode.test.ts:65:61
           63|
           64| it("names the field that has another type", () => {
           65|   expect(() => decode.plans([{}, { author: { name: 1 } }])).toThrow("[…
             |                                                             ^
           66|   expect(() => decode.plans({})).toThrow("the answer is not a list");
           67|   expect(() => decode.work({ plans: [{ phase: "x" }] })).toThrow("plan…

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[21/21]⎯


       Test Files  4 failed | 3 passed (7)
            Tests  20 failed | 39 passed | 2 skipped (61)
         Start at  13:52:55
         Duration  1.20s (tests 73%, transform 17%, import 7%, worker 3%)
---

bfc.ts, find.ts, config.ts and decode.ts run, find, record and decode bfc as the Go package bfccli does.

## Changed
- desktop/app/src/main/bfc.ts: run (30 s limit), stream (interrupt, then kill after 10 s), json, and idle, which waits for the calls that still run; T-5 needs it on closing, because Node.js on Windows ends its children with itself.
- find.ts (next to the app, beside the .app, PATH), config.ts (user config directory as in Go, bfc/desktop.json), src/shared/decode.ts (every --json answer the app reads).
- test/fakebfc.mjs and test/fake.ts: the fake bfc and helpers for T-3.
- On Windows PATH is searched for bfc.exe only: Node.js cannot start a .cmd without a shell.

## Acceptance criteria
- AC-1: covered for bfccli: every case of bfccli_test, find_test, record_test and console_windows_test has its test in bfc.test.ts, find.test.ts and config.test.ts.
- AC-3: covered in the decoder, decode.test.ts; the views follow in T-4.
- AC-4: bfc's text without "Error:", bfc.test.ts; the IPC part follows in T-3.
- AC-7: the same user config directory, config.test.ts; the settings follow in T-3.

## Tests
npm run check, npm test (59 passed; 2 skipped on Windows run on Linux in CI: the executable bit and the kill after the interrupt). All new test files failed before the code was there; with broken code 20 of the cases fail.

## Left
none

## Questions
none
