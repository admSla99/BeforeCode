---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T13:09:04Z
agent: claude-code
task: T-4
done: true
checks:
  - command: npm run check
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 check
      > tsc -p tsconfig.node.json && tsc -p tsconfig.web.json && tsc -p tsconfig.e2e.json
  - command: npm test -- --project renderer
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 test
      > vitest run --project renderer


       RUN  v5.1.2 C:/Users/Adam/.t3/worktrees/BeforeCode/bfc-5zjw-desktop-app-on-51c882a92458f81e/desktop/app


       Test Files  14 passed (14)
            Tests  132 passed (132)
         Start at  14:08:29
         Duration  2.97s (environment 64%, tests 18%, setup 14%, import 2%, transform 1%)

      Environment  |renderer| jsdom was created 14 times · 14.67s total, 64% of tracked time
                   create it once per worker with pool: 'vmThreads' (keeps per-file isolation) or isolate: false (shares it across files)
                   learn more: https://vitest.dev/guide/improving-performance#test-environments
  - command: npm test -- --project renderer
    result: passed
    rejects: true
    output: |2-
          "under 1 min",
          "59 min",
      -   "1 h",
      -   "47 h",
      +   "0 days",
      +   "1 days",
          "2 days",
        ]

       ❯ src/renderer/src/views/TasksPane.test.ts:156:77
          154|   it("tells a duration in one unit", () => {
          155|     const ago = (min: number) => duration(new Date(now.getTime() - min…
          156|     expect([ago(-5), ago(0), ago(59), ago(60), ago(47 * 60), ago(48 * …
             |                                                                             ^
          157|   });
          158|   it("says a Paused Task with its last holder", () => {

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[99/100]⎯

       FAIL  |renderer| src/renderer/src/views/TasksPane.test.ts > the words > says a Paused Task with its last holder
      AssertionError: expected 'Paused · 0 days' to be 'Paused · Ben · 1 h' // Object.is equality

      Expected: "Paused · Ben · 1 h"
      Received: "Paused · 0 days"

       ❯ src/renderer/src/views/TasksPane.test.ts:159:104
          157|   });
          158|   it("says a Paused Task with its last holder", () => {
          159|     expect(taskWords(task("T-1", "paused", { holder: ben, since: "2026…
             |                                                                                                        ^
          160|   });
          161| });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[100/100]⎯


       Test Files  14 failed (14)
            Tests  104 failed | 28 passed (132)
         Start at  14:08:34
         Duration  15.88s (tests 51%, environment 37%, setup 8%, transform 3%, import 1%)
---

Every view of the Wails app is written in React with Tailwind CSS and shadcn/ui, and every Svelte test case passes against it.

## Changed
- desktop/app/src/renderer/src/lib: threads, work, firstmate, claude, sync, slug, markdown and decide are unchanged copies; app.ts is the state and logic of App.svelte; api.ts unwraps the {ok, value} answers.
- src/renderer/src/views: one file per Svelte component; components/ui: Button, Input, Textarea and Badge of shadcn/ui.
- markdown.test.ts reads anchors.fixture.json of the Wails app, because the Go test in internal/core reads that file. bfc-efwv has to move it.
- Props are named as React names them (onOpen, not onopen).
- Differs from Svelte: a reload that ends after another repository was opened is dropped.

## Acceptance criteria
- AC-2: covered, all 97 cases of the Svelte tests under the same names.
- AC-3: covered, older.test.ts with decode.test.ts.
- AC-4: covered in the window, App.test.ts; T-5 shows it in the real app.
- AC-6: the Markdown rules, markdown.test.ts; T-5 shows them in the real app.

## Tests
npm run check, npm test -- --project renderer (132). With broken modules and views 104 of them fail.

## Left
none

## Questions
none
