---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T11:56:05Z
agent: claude-code
model: sonnet
task: T-1
done: true
checks:
  - command: npm --prefix desktop run test -- scripts/measure-open.test.ts
    result: passed
    rejects: true
    output: |-
      - Expected:
      null

      + Received:
      undefined

       ❯ scripts/measure-open.test.ts:37:54
           35|
           36|   it("does not go on without a plan in-progress", () => {
           37|     expect(() => largest([big], planSizes(listing))).toThrow("no plan …
             |                                                      ^
           38|   });
           39| });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[3/4]⎯

       FAIL  |main| scripts/measure-open.test.ts > takes the median of the runs
      AssertionError: expected 3 to be 2.5 // Object.is equality

      - Expected
      + Received

      - 2.5
      + 3

       ❯ scripts/measure-open.test.ts:43:32
           41| it("takes the median of the runs", () => {
           42|   expect(median([5, 1, 3])).toBe(3);
           43|   expect(median([4, 1, 3, 2])).toBe(2.5);
             |                                ^
           44| });
           45|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[4/4]⎯


       Test Files  1 failed (1)
            Tests  4 failed | 1 passed (5)
         Start at  12:52:25
         Duration  157ms (transform 51%, import 22%, tests 19%, worker 8%)
  - command: npm --prefix desktop run test -- scripts/measure-open.test.ts -t 'in-progress once'
    result: passed
    rejects: true
    output: |2-
       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-06797782/bfc-pn5b/T-1/desktop

       ❯ |main| scripts/measure-open.test.ts (5 tests | 1 failed | 4 skipped) 5ms
         ❯ the plans that are measured (4)
           × takes a largest plan that is in-progress once 5ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |main| scripts/measure-open.test.ts > the plans that are measured > takes a largest plan that is in-progress once
      AssertionError: expected [ { id: 'RUNNING', …(1) }, …(1) ] to deeply equal [ { id: 'RUNNING', …(1) } ]

      - Expected
      + Received

        [
          {
            "id": "RUNNING",
            "state": "in-progress",
          },
      +   {
      +     "id": "RUNNING",
      +     "state": "in-progress",
      +   },
        ]

       ❯ scripts/measure-open.test.ts:33:59
           31|
           32|   it("takes a largest plan that is in-progress once", () => {
           33|     expect(largest([small, running], planSizes(listing))).toEqual([run…
             |                                                           ^
           34|   });
           35|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed (1)
            Tests  1 failed | 4 skipped (5)
         Start at  12:52:31
         Duration  145ms (transform 54%, import 24%, tests 13%, worker 8%)
  - command: npm --prefix desktop run test -- scripts
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 test
      > vitest run scripts


       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-06797782/bfc-pn5b/T-1/desktop


       Test Files  2 passed (2)
            Tests  26 passed (26)
         Start at  12:52:34
         Duration  267ms (tests 58%, transform 23%, import 15%, worker 4%)
  - command: npm --prefix desktop run check
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 check
      > tsc -p tsconfig.node.json && tsc -p tsconfig.web.json && tsc -p tsconfig.e2e.json
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go vet ./scripts/measure-tui
    result: passed
    rejects: false
    output: ""
  - command: node desktop/scripts/measure-open.mjs
    result: passed
    rejects: false
    output: |-
      Code at a4ca3aab (with uncommitted changes), Plans ref at 0ce6f52ab8360925562f02944f7debcec295631e, 5 first opens each, in seconds.

      | Plan | Open | Median | Fastest | Slowest | All runs |
      | --- | --- | --- | --- | --- | --- |
      | bfc-8dfc (done, 145 KiB) | Desktop app, click | 0.76 | 0.75 | 0.77 | 0.76, 0.75, 0.77, 0.77, 0.76 |
      | bfc-8dfc (done, 145 KiB) | TUI, Enter | 0.54 | 0.54 | 0.57 | 0.54, 0.57, 0.54, 0.54, 0.54 |
      | bfc-pn5b (in-progress, 17 KiB) | Desktop app, click | 2.30 | 2.24 | 2.48 | 2.30, 2.48, 2.24, 2.30, 2.24 |
      | bfc-pn5b (in-progress, 17 KiB) | TUI, Enter | 2.49 | 2.42 | 2.52 | 2.46, 2.49, 2.52, 2.42, 2.52 |
---

T-1 is done: the measuring script is committed (`36e8e659`) and the times before any change are recorded.

## Intent
Record how long a plan takes to open before anything is changed, so the pull request can compare before and after (AC-4, the "before" half).

## What changed
- `desktop/scripts/measure-open.mjs` times the app from the click until the plan text shows. It also starts the TUI measurement.
- `scripts/measure-tui/main.go` times the TUI from Enter until the text shows. It is Windows only.
- `desktop/scripts/measure-open.test.ts` tests how the plans are picked and how the median is computed.
- `desktop/README.md` says how to run the script. In `go.mod`, `golang.org/x/sys` is now a direct dependency.

**Times before any change** (seconds, 5 first opens each, code at `a4ca3aab` plus this script, Plans ref `0ce6f52ab8360925562f02944f7debcec295631e`):

| Plan | Open | Median | Fastest | Slowest |
| --- | --- | --- | --- | --- |
| bfc-8dfc (largest, done, 145 KiB) | App, click | 0.76 | 0.75 | 0.77 |
| bfc-8dfc | TUI, Enter | 0.54 | 0.54 | 0.57 |
| bfc-pn5b (in-progress, 17 KiB) | App, click | 2.30 | 2.24 | 2.48 |
| bfc-pn5b | TUI, Enter | 2.49 | 2.42 | 2.52 |

To compare on the same data, T-5 should run `node desktop/scripts/measure-open.mjs --tip 0ce6f52ab8360925562f02944f7debcec295631e`.

## Verified
These were recorded with `bfc evidence run`, and all passed:
- `npm --prefix desktop run test -- scripts`
- `npm --prefix desktop run check`
- `go build ./...`
- `go vet ./scripts/measure-tui`
- `node desktop/scripts/measure-open.mjs`, which produced the table above

The five new tests passed three times in a row. They were also run against deliberately broken code:
- **Broken sizes, selection and median:** 4 tests failed, for example `expected Map{ 'BIG' => 300, …} to deeply equal Map{ 'BIG' => 600, …}` and `expected 3 to be 2.5`.
- **Broken duplicate removal:** the fifth test, "takes a largest plan that is in-progress once", failed with two entries where one was expected.

The timing code itself has no automated test; its check is the real runs.

## Risk
Low: no product code changed.

## Not done
- **How it measures differs from daily use:** it runs in a throwaway clone with syncing off, under a git author who wrote no plan, so the First mate does not wake.
- **No open pull request:** bfc-pn5b has none yet. `gh` is still asked, but a plan with an open pull request was not measured.
- **Test-clone fallback:** I did not build the plan's setup for when no plan is `in-progress`, because one exists. `--tip` covers later runs.
- **Old done plans:** the app's left bar lists a done plan for only 7 days, and its search did not find the done plan I tried. After that, the script cannot open bfc-8dfc in the app, so T-5 should run before then.
- **For T-2 to T-5:** the largest plan is already close to the target (0.76 s app, 0.54 s TUI), well under the reported 3 s. The `in-progress` plan is the slow one.
- **Outside the worktree:** the script makes its throwaway clone in the system temp folder and removes it afterwards. I also made and removed one temp folder to check that `gh` works there.
