---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T10:17:32Z
agent: claude-code
task: T-4
done: true
checks:
  - command: go test -count=1 ./internal/docscheck
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/docscheck\t0.400s"
  - command: npm run check
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 check
      > tsc -p tsconfig.node.json && tsc -p tsconfig.web.json && tsc -p tsconfig.e2e.json
  - command: npx vitest run --project renderer
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.t3/worktrees/BeforeCode/bfc-hpc6-crewmates-the--ae6957af79a42229/desktop


       Test Files  21 passed (21)
            Tests  238 passed (238)
         Start at  11:15:03
         Duration  4.78s (environment 54%, tests 30%, setup 12%, import 2%, transform 2%)

      Environment  |renderer| jsdom was created 21 times · 20.19s total, 54% of tracked time
                   create it once per worker with pool: 'vmThreads' (keeps per-file isolation) or isolate: false (shares it across files)
                   learn more: https://vitest.dev/guide/improving-performance#test-environments
  - command: npx playwright test
    result: passed
    rejects: false
    output: |2-

      Running 7 tests using 1 worker

        ok 1 e2e\app.spec.ts:51:1 › the window has the typed calls and nothing of Node or Electron (2.5s)
        ok 2 e2e\app.spec.ts:102:1 › reviews a plan in the repository chosen in the old app (9.2s)
        ok 3 e2e\app.spec.ts:201:1 › reads a long conversation and follows a claim, at 900 pixels and from the keyboard (9.2s)
        ok 4 e2e\app.spec.ts:276:1 › shows the crewmates of two plans and follows a session (21.5s)
        ok 5 e2e\app.spec.ts:371:1 › closing the window ends the turn and leaves the runner alive (8.8s)
        ok 6 e2e\app.spec.ts:425:1 › offers an update and refuses a download with a wrong checksum (477ms)
        -  7 e2e\packaged.spec.ts:44:1 › the packaged app opens its window

        1 skipped
        6 passed (53.4s)
  - command: npx vitest run --project renderer src/renderer/src/crew.test.ts src/renderer/src/lib/crew.test.ts src/renderer/src/lib/crewline.test.ts src/renderer/src/lib/steps.test.ts
    result: passed
    rejects: true
    output: |-
      AssertionError: expected [ [ 'text', 'Done.' ], …(4) ] to deeply equal [ [ 'text', 'Done.' ], …(2) ]

      - Expected
      + Received

      @@ -2,10 +2,18 @@
          [
            "text",
            "Done.",
          ],
          [
      +     "result",
      +     "Done.",
      +   ],
      +   [
      +     "text",
      +     " ",
      +   ],
      +   [
            "bfc",
            "merged",
          ],
          [
            "result",

       ❯ src/renderer/src/lib/steps.test.ts:37:61
           35| it("leaves out a result that repeats the last text, and blank entries"…
           36|   const list = [entry("text", { text: "Done." }), entry("result", { te…
           37|   expect(sessionEntries(list).map((e) => [e.kind, e.text])).toEqual([[…
             |                                                             ^
           38| });
           39|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[48/48]⎯


       Test Files  4 failed (4)
            Tests  65 failed | 8 passed (73)
         Start at  11:16:19
         Duration  2.32s (environment 56%, tests 23%, setup 13%, transform 6%, import 2%)
  - command: npx vitest run --project renderer src/renderer/src/crew.test.ts
    result: passed
    rejects: true
    output: |2-
                fill="none"
                height="12"
                stroke="currentColor"
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="1.6"
                viewBox="0 0 12 12"
                width="12"
              >
                <path
                  d="M2 8l4-4 4 4"
                />
              </svg>
            </button>
            <div
              class="mx-4 mb-3 max-h-65 overflow-auto pt-1"
            >
              <div
                class="flex flex-col gap-4"
              />
            </div>
          </div>
        </div>
      </section>

       ❯ src/renderer/src/crew.test.ts:292:19
          290|   await showApp();
          291|   await settle();
          292|   expect(panel()).toBeNull();
             |                   ^
          293|   expect(screen.queryByRole("alert")).toBeNull();
          294|   expect(screen.getByRole("button", { name: /^Exports/ })).toBeTruthy(…

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[13/13]⎯


       Test Files  1 failed (1)
            Tests  13 failed | 2 passed (15)
         Start at  11:16:23
         Duration  2.38s (tests 60%, environment 27%, setup 6%, transform 5%, import 2%)
  - command: npx vitest run --project renderer src/renderer/src/lib/crewline.test.ts
    result: passed
    rejects: true
    output: |2-
          ],
          "T-4": [
            3,
            0,
          ],

       ❯ src/renderer/src/lib/crewline.test.ts:88:14
           86| it("puts each Task after those it waits for, and the first one on the …
           87|   const at = Object.fromEntries(lanes(plans["a fork and a join"]).node…
           88|   expect(at).toEqual({ "T-1": [1, 0], "T-2": [2, 0], "T-3": [2, 1], "T…
             |              ^
           89| });
           90|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[4/5]⎯

       FAIL  |renderer| src/renderer/src/lib/crewline.test.ts > keeps eight lanes for eight Tasks that wait for nothing
      AssertionError: expected +0 to be 7 // Object.is equality

      - Expected
      + Received

      - 7
      + 0

       ❯ src/renderer/src/lib/crewline.test.ts:93:49
           91| it("keeps eight lanes for eight Tasks that wait for nothing", () => {
           92|   const { nodes } = lanes(plans["eight lanes"]);
           93|   expect(Math.max(...nodes.map((n) => n.lane))).toBe(7);
             |                                                 ^
           94| });
           95|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[5/5]⎯


       Test Files  1 failed (1)
            Tests  30 failed | 3 passed (33)
         Start at  11:16:35
         Duration  1.12s (environment 77%, setup 16%, transform 3%, tests 2%, import 1%)
  - command: npx playwright test -g 'crewmates of two'
    result: passed
    rejects: true
    output: |2-
          +   "Build the part 8 with a longer text, so that it needs two lines and is cut after them. / Join two.",
          +   "Build the part 8 with a longer text, so that it needs two lines and is cut after them. / Join more with a longer text, so that it needs two lines and is cut after them.",
          +   "Build the part 8 with a longer text, so that it needs two lines and is cut after them. / Go on.",
          +   "Build the part 8 with a longer text, so that it needs two lines and is cut after them. / Finish.",
          +   "Comes next / Waits for T-2",
          +   "Comes next / Waits for T-3, T-8",
          +   "Comes next / Waits for T-5",
          +   "Comes next / Waits for T-9, T-10, T-11",
          +   " / ",
          +   " / ",
          +   "Join two. / Join more with a longer text, so that it needs two lines and is cut after them.",
          +   "Join two. / Go on.",
          +   "Join two. / Finish.",
          +   "Waits for T-2 / Waits for T-3, T-8",
          +   "Waits for T-2 / Waits for T-5",
          +   "Waits for T-2 / Waits for T-9, T-10, T-11",
          +   " / ",
          +   "Join more with a longer text, so that it needs two lines and is cut after them. / Go on.",
          +   "Join more with a longer text, so that it needs two lines and is cut after them. / Finish.",
          +   "Waits for T-3, T-8 / Waits for T-5",
          +   "Waits for T-3, T-8 / Waits for T-9, T-10, T-11",
          +   "Go on. / Finish.",
          +   "Waits for T-5 / Waits for T-9, T-10, T-11",
          + ]

            319 |     await expect(panel.getByRole("list", { name: "Tasks of Payments" }).getByRole("listitem")).toHaveCount(12);
            320 |     await expect(panel.getByRole("list", { name: "Tasks of Refunds" }).getByRole("listitem")).toHaveCount(3);
          > 321 |     expect(await over(page)).toEqual([]);
                |                              ^
            322 |     expect((await panel.boundingBox())!.height).toBeLessThan(330);
            323 |     expect(await page.evaluate(() => document.getAnimations().length)).toBe(0);
            324 |
              at C:\Users\Adam\.t3\worktrees\BeforeCode\bfc-hpc6-crewmates-the--ae6957af79a42229\desktop\e2e\app.spec.ts:321:30

          Error Context: test-results\app-shows-the-crewmates-of-two-plans-and-follows-a-session\error-context.md

          Error Context: test-results\app-shows-the-crewmates-of-two-plans-and-follows-a-session\error-context.md

        1 failed
          e2e\app.spec.ts:276:1 › shows the crewmates of two plans and follows a session ─────────────────
  - command: The manual checklist of desktop/README.md was not run on Windows or Linux with a real runner
    result: unchecked
    rejects: false
    output: ""
---

The Desktop app shows the crewmates as a branching line above the text box, and a crewmate's live session in a sheet.

## Changed
`desktop/src/renderer/src`: `views/CrewPanel.tsx`, `views/CrewSheet.tsx`, and three modules without React: `lib/crewline.ts` (layout), `lib/steps.ts` (plain words, for #321 too), `lib/crew.ts` (states and words). `App.tsx`, `lib/app.ts` and `style.css` connect them. `desktop/README.md` with its checklist.

## Acceptance criteria
AC-6 to AC-11, AC-13: `crew.test.ts`. AC-7, AC-9, AC-14 also in the built app by `e2e/app.spec.ts`; AC-14 by `crewline.test.ts` with 500 random plans. AC-12: the app says crewmate.

## Tests
`npm run check`, all renderer tests and all Playwright tests pass; the new ones failed with the behaviour broken.

## Left
none

## Questions
none
