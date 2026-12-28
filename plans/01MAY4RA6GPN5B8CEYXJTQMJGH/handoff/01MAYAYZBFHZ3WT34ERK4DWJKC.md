---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T12:45:47Z
agent: claude-code
model: sonnet
task: T-3
done: true
checks:
  - command: go test -count=1 ./cmd/bfc -run ShowNoPRs
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShowNoPRsStartsNoGh (4.25s)
          merged_test.go:320: bfc [show bfc-7rq4 --json --no-prs]: unknown flag: --no-prs
              Error: unknown flag: --no-prs
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	4.406s
      FAIL
  - command: npm --prefix desktop run test -- src/main/service.test.ts
    result: passed
    rejects: true
    output: |2-

      > bfc-desktop-app@0.0.0 test
      > vitest run src/main/service.test.ts


       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-06797782/bfc-pn5b/T-3/desktop

       ❯ |main| src/main/service.test.ts (21 tests | 1 failed) 2586ms
         ❯ the plans (3)
           × decodes one with bfc show, without its pull requests (bfc-pn5b AC-8) 57ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |main| src/main/service.test.ts > the plans > decodes one with bfc show, without its pull requests (bfc-pn5b AC-8)
      Error: unknown command "show bfc-1aaa --json" for "bfc"
       ❯ ChildProcess.<anonymous> src/main/bfc.ts:211:21
          209|         watched.end();
          210|         if (code === 0) resolve(stdout);
          211|         else reject(new BfcError(args, code ?? -1, watched.stderr()));
             |                     ^
          212|       });
          213|     });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed (1)
            Tests  1 failed | 20 passed (21)
         Start at  13:40:50
         Duration  2.76s (tests 98%, import 1%, transform 1%)
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go vet ./cmd/bfc
    result: passed
    rejects: false
    output: ""
  - command: go test -count=5 ./cmd/bfc -run ShowNoPRs
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t10.005s"
  - command: go test -count=1 ./cmd/bfc -run 'Show|Merged|FewGitProcesses|WithoutGh'
    result: failed
    rejects: false
    output: |-
      --- FAIL: TestPrimeShowsTheTasksAndTheirHandoffs (5.09s)
          handoff_test.go:227: bfc [handoff bfc-6jfs T-1 -m Half done.
              Next: the retries.]: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
              Error: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
      --- FAIL: TestShowTaskLinesHaveTheLatestHandoff (5.10s)
          handoff_test.go:251: bfc [handoff bfc-6jfs T-1 -m Half done.
              More detail.]: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
              Error: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
      --- FAIL: TestShowPrintsTheHandoffs (5.11s)
          handoff_test.go:163: bfc [handoff bfc-6jfs T-1 -m Half done.
              More detail.]: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
              Error: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
      --- FAIL: TestWorkShowsTheStepsAfterTheLastTask (0.12s)
          work_test.go:339: bfc [handoff bfc-6jfs T-1 --done --no-checks none -m Added the client.]: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
              Error: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
      --- FAIL: TestShowListsTheEvidenceOfACompletedTask (5.71s)
          evidence_test.go:269: bfc [handoff bfc-6jfs T-1 --done -m Done. --unchecked Works on macOS. --not-done The EU switch.]: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
              Error: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
      --- FAIL: TestWorkShowsEachTask (0.93s)
          work_test.go:193: bfc [handoff bfc-6jfs T-1 --done --no-checks none -m Added the client.]: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
              Error: a crewmate does not hand its Task off: the runner does, by the report of T-3. End your turn with `bfc crew report done`, `stuck` or `decision`
      --- FAIL: TestConfigShowsEveryRoleWithTheLayerOfEachValue (1.37s)
          config_test.go:205: bfc [config set firstmate.skills release,notes]: bfc config set is for people and refuses to run inside an agent; run it in your own terminal
              Error: bfc config set is for people and refuses to run inside an agent; run it in your own terminal
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	30.899s
      FAIL
  - command: npm --prefix desktop run test
    result: failed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 test
      > vitest run


       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-06797782/bfc-pn5b/T-3/desktop

       ❯ |main| src/main/clones.test.ts (7 tests | 1 failed) 34559ms
         × reads the crewmates of its clone and a session 17253ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |main| src/main/clones.test.ts > reads the crewmates of its clone and a session
      AssertionError: expected [Function] to throw error including 'no cost limit' but got 'bfc crew allow is for people and refu…'

      Expected: "no cost limit"
      Received: "bfc crew allow is for people and refuses to run inside an agent; the developer runs it"

       ❯ src/main/clones.test.ts:112:67


      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed | 38 passed (39)
            Tests  1 failed | 513 passed | 4 skipped (518)
         Start at  13:41:45
         Duration  34.94s (tests 60%, environment 32%, setup 5%, transform 1%, import 1%)

      Environment  |renderer| jsdom was created 21 times · 67.03s total, 68% of tracked time
                   create it once per worker with pool: 'vmThreads' (keeps per-file isolation) or isolate: false (shares it across files)
                   learn more: https://vitest.dev/guide/improving-performance#test-environments
  - command: npm --prefix desktop run check
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 check
      > tsc -p tsconfig.node.json && tsc -p tsconfig.web.json && tsc -p tsconfig.e2e.json
  - command: go test -count=3 ./cmd/bfc -run 'ShowNoPRs|TheDetailAndShowName|ShowSaysAPlanWasFinished|FewGitProcesses'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t18.639s"
  - command: npm --prefix desktop run test -- src/main/service.test.ts
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 test
      > vitest run src/main/service.test.ts


       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-06797782/bfc-pn5b/T-3/desktop


       Test Files  1 passed (1)
            Tests  21 passed (21)
         Start at  13:45:31
         Duration  3.23s (tests 98%, import 1%, transform 1%)
---

T-3 adds `bfc show --no-prs`, which the Desktop app now passes, so opening a plan no longer waits for `gh` (commit `310656b7`, not pushed).

## Intent
Opening an `in-progress` plan in the Desktop app should not wait for `gh`, whose results the app doesn't use (AC-8).

## What changed
- **`bfc show --no-prs`:** for an `in-progress` plan it starts no `gh` and leaves out `merged_prs`, `counted_prs` and the `Merged` line. A `done` plan still names its pull requests.
- **Desktop app:** `Plan` in `desktop/src/main/service.ts` now passes the flag.
- **Docs:** `docs/design.md` describes the flag.
- **Tests:** I added `TestShowNoPRsStartsNoGh`. I also updated the existing app test for reading a plan to expect the new arguments and renamed it to cite AC-8.

## Verified
- **Against the old code:** the Go test failed with `unknown flag: --no-prs`. The app test failed with `unknown command "show bfc-1aaa --json"`.
- **Passing:**
  - `go build ./...` and `go vet ./cmd/bfc`
  - the new Go test five times in a row
  - the new Go test with the related merge and process-count tests, three times
  - `service.test.ts` three times in a row (21 of 21)
  - `npm --prefix desktop run check`
- **Real command on this plan:** it took about 2.8–2.9 s without the flag and 0.26 s with it, with identical JSON output. This times the command alone, not a click in the app.
- **Failed, Go:** a wider `cmd/bfc` run (`-run "Show|Merged|FewGitProcesses|WithoutGh"`) had 7 failures. The same test names fail without my change.
- **Failed, app:** the full app suite had 513 passed, 4 skipped and 1 failed. The failure is in `clones.test.ts` ("reads the crewmates of its clone and a session"), where `bfc crew allow` refuses to run inside an agent. I didn't run that test without my change.

## Risk
Low: without the flag, `bfc show` runs as before, and only the app passes it.

## Not done
- CI still has to confirm the tests that fail inside an agent session. The Handoff's recorded readings include the two failed wider runs.
- The time from click to text in the app (AC-1, AC-3) is left for T-5 to measure.
