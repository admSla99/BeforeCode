---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T22:39:56Z
agent: claude-code
task: T-6
done: true
checks:
  - command: npx vitest run src/renderer/src/App.test.ts src/renderer/src/plan.test.ts src/renderer/src/lib/work.test.ts src/renderer/src/lib/firstmate.test.ts src/renderer/src/older.test.ts src/main/service.test.ts
    result: passed
    rejects: true
    output: |2-

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[26/28]⎯

       FAIL  |renderer| src/renderer/src/lib/work.test.ts > a Change review > that is blocked with the verdict blocking is Blocked
      AssertionError: expected 'No' to be 'Blocked' // Object.is equality

      Expected: "Blocked"
      Received: "No"

       ❯ src/renderer/src/lib/work.test.ts:24:87
           22|     ["blocked", "failed", "Failed"],
           23|   ])("that is %s with the verdict %s is %s", (state, verdict, want) =>…
           24|     expect(stepWords({ step: "change-review", state, round: 1, verdict…
             |                                                                                       ^
           25|   });
           26| });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[27/28]⎯

       FAIL  |renderer| src/renderer/src/lib/work.test.ts > a Change review > that is blocked with the verdict failed is Failed
      AssertionError: expected 'Passed' to be 'Failed' // Object.is equality

      Expected: "Failed"
      Received: "Passed"

       ❯ src/renderer/src/lib/work.test.ts:24:87
           22|     ["blocked", "failed", "Failed"],
           23|   ])("that is %s with the verdict %s is %s", (state, verdict, want) =>…
           24|     expect(stepWords({ step: "change-review", state, round: 1, verdict…
             |                                                                                       ^
           25|   });
           26| });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[28/28]⎯


       Test Files  6 failed (6)
            Tests  28 failed | 39 passed (67)
         Start at  23:35:23
         Duration  4.94s (tests 52%, environment 35%, setup 8%, transform 3%, import 2%)
  - command: npx playwright test e2e/app.spec.ts -g 'typed calls|reviews a plan|long conversation'
    result: passed
    rejects: true
    output: "      - waiting for getByRole('navigation', { name: 'Plans' }).getByRole('region', { name: 'Waits for others' }).getByRole('button', { name: 'Payments' })\n\n\n      167 |   await page.getByRole(\"button\", { name: \"Submit\" }).click();\n      168 |   await expect(page.getByText(\"0 of 1 approvals\")).toBeVisible();\n    > 169 |   await expect(list.getByRole(\"region\", { name: \"Waits for others\" }).getByRole(\"button\", { name: \"Payments\" })).toBeVisible();\n          |                                                                                                                  ^\n      170 |   await page.getByRole(\"button\", { name: \"Back to the First mate\" }).click();\n      171 |   await expect(list.getByRole(\"button\", { name: \"First mate\" })).toHaveAttribute(\"aria-current\", \"page\");\n      172 |   await expect.poll(() => JSON.parse(readFileSync(settings, \"utf8\")) as unknown).toEqual({ repository: ana, repositories: [ana] });\n        at C:\\Users\\Adam\\.t3\\worktrees\\BeforeCode\\bfc-5gmf-desktop-app-th-6f64ff85a8a6f8cb\\desktop\\e2e\\app.spec.ts:169:114\n\n    Error Context: test-results\\app-reviews-a-plan-in-the-repository-chosen-in-the-old-app\\error-context.md\n\n    Error Context: test-results\\app-reviews-a-plan-in-the-repository-chosen-in-the-old-app\\error-context.md\n\n  3) e2e\\app.spec.ts:201:1 › reads a long conversation and follows a claim, at 900 pixels and from the keyboard \n\n    Error: expect(received).toBeLessThan(expected)\n\n    Expected: < 2\n    Received:   9011.53125\n\n      232 |   await earlier.click();\n      233 |   await expect(turns).toHaveCount(100);\n    > 234 |   expect(Math.abs((await first.boundingBox())!.y - before)).toBeLessThan(2);\n          |                                                             ^\n      235 |\n      236 |   // AC-7, AC-14: the search from the keyboard alone, with a visible focus.\n      237 |   await page.getByRole(\"searchbox\", { name: \"Find a plan\" }).focus();\n        at C:\\Users\\Adam\\.t3\\worktrees\\BeforeCode\\bfc-5gmf-desktop-app-th-6f64ff85a8a6f8cb\\desktop\\e2e\\app.spec.ts:234:61\n\n    Error Context: test-results\\app-reads-a-long-conversat-d5d65-ixels-and-from-the-keyboard\\error-context.md\n\n    Error Context: test-results\\app-reads-a-long-conversat-d5d65-ixels-and-from-the-keyboard\\error-context.md\n\n  3 failed\n    e2e\\app.spec.ts:51:1 › the window has the typed calls and nothing of Node or Electron ──────────\n    e2e\\app.spec.ts:102:1 › reviews a plan in the repository chosen in the old app ─────────────────\n    e2e\\app.spec.ts:201:1 › reads a long conversation and follows a claim, at 900 pixels and from the keyboard "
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

       RUN  v5.1.2 C:/Users/Adam/.t3/worktrees/BeforeCode/bfc-5gmf-desktop-app-th-6f64ff85a8a6f8cb/desktop


       Test Files  17 passed (17)
            Tests  158 passed (158)
         Start at  23:37:50
         Duration  5.19s (environment 60%, tests 24%, setup 12%, import 2%, transform 1%)

      Environment  |renderer| jsdom was created 17 times · 23.85s total, 60% of tracked time
                   create it once per worker with pool: 'vmThreads' (keeps per-file isolation) or isolate: false (shares it across files)
                   learn more: https://vitest.dev/guide/improving-performance#test-environments
  - command: npx vitest run src/main/service.test.ts
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.t3/worktrees/BeforeCode/bfc-5gmf-desktop-app-th-6f64ff85a8a6f8cb/desktop


       Test Files  1 passed (1)
            Tests  21 passed (21)
         Start at  23:37:57
         Duration  2.62s (tests 98%, transform 1%, import 1%)
  - command: npx playwright test e2e/app.spec.ts
    result: passed
    rejects: false
    output: |2-

      Running 5 tests using 1 worker

        ok 1 e2e\app.spec.ts:51:1 › the window has the typed calls and nothing of Node or Electron (910ms)
        ok 2 e2e\app.spec.ts:102:1 › reviews a plan in the repository chosen in the old app (10.4s)
        ok 3 e2e\app.spec.ts:201:1 › reads a long conversation and follows a claim, at 900 pixels and from the keyboard (10.4s)
        ok 4 e2e\app.spec.ts:269:1 › closing the window ends the turn and leaves the runner alive (9.9s)
        ok 5 e2e\app.spec.ts:323:1 › offers an update and refuses a download with a wrong checksum (640ms)

        5 passed (34.2s)
---

The old views and the setting of the Tasks pane are gone, the end-to-end tests use the new window, and the documents say how the app works now.

## Changed
- Removed: OldApp, Inbox, FirstmateBox, PlanList, TasksPane, Conversation, Line, QuestionItem, SubmitItem, lib/decide.ts, the calls TasksPaneOpen and SetTasksPaneOpen and tasks_pane_hidden, with their tests. The maintainer agreed to the list of tests on 2026-12-23.
- Kept from them: the note of a Paused Task and the labels on the plan's page, "Working alone" in the repository menu.
- e2e/app.spec.ts: the old cases in the new window, and one new case.
- ADR 0054, CONTEXT.md, AGENTS.md, docs/design.md, docs/README.md, desktop/README.md with its checklist.

## Acceptance criteria
- AC-1, AC-6, AC-7, AC-10, AC-14, AC-15: also in the built app with the real bfc (e2e/app.spec.ts).
- AC-16: the list goes into the pull request.

## Tests
npm run check, vitest of the renderer (158) and of the main process, Playwright of the built app (5); each new or edited test failed once against broken code and passed several times in a row.

## Left
none

## Questions
none
