---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T22:21:33Z
agent: claude-code
task: T-5
done: true
checks:
  - command: npx vitest run --project renderer src/renderer/src/plan.test.ts src/renderer/src/views/PlanView.test.ts --reporter=verbose
    result: passed
    rejects: true
    output: |2-

       ❯ src/renderer/src/plan.test.ts:89:126
           87|     bfc.detail = { messages: [message("01A", "ADA@example.com"), messa…
           88|     await open({});
           89|     expect([...document.querySelectorAll(".status-open")].map((b) => […
             |                                                                                                                              ^
           90|   });
           91|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[7/8]⎯

       FAIL  |renderer| src/renderer/src/plan.test.ts > the plan's page > scrolls without motion when the system asks for less of it
      AssertionError: expected last "vi.fn()" call to have been called with [ Array(1) ]

      - Expected
      + Received

        [
          {
      -     "behavior": "auto",
      +     "behavior": "smooth",
            "block": "start",
          },
        ]

       ❯ src/renderer/src/plan.test.ts:101:20
           99|     window.matchMedia = vi.fn(() => ({ matches: true })) as never;
          100|     await fireEvent.click(screen.getByRole("link", { name: "Context" }…
          101|     expect(scroll).toHaveBeenLastCalledWith({ behavior: "auto", block:…
             |                    ^
          102|     delete (window as Partial<Window>).matchMedia;
          103|     await settle();

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[8/8]⎯


       Test Files  1 failed | 1 passed (2)
            Tests  8 failed | 10 passed (18)
         Start at  23:21:03
         Duration  3.35s (tests 48%, environment 38%, setup 7%, transform 4%, import 3%)
  - command: npx vitest run --project renderer src/renderer/src/views/PlanView.test.ts
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.t3/worktrees/BeforeCode/bfc-5gmf-desktop-app-th-6f64ff85a8a6f8cb/desktop

       ❯ |renderer| src/renderer/src/views/PlanView.test.ts (10 tests | 1 failed) 309ms
         ❯ PlanView (7)
           × goes back to the list 22ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |renderer| src/renderer/src/views/PlanView.test.ts > PlanView > goes back to the list
      AssertionError: expected "vi.fn()" to be called at least once
       ❯ src/renderer/src/views/PlanView.test.ts:70:20
           68|     render(PlanView, { plan: detail(), onBack, openURL: noop });
           69|     await fireEvent.click(screen.getByRole("button", { name: "Back to …
           70|     expect(onBack).toHaveBeenCalled();
             |                    ^
           71|   });
           72|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed (1)
            Tests  1 failed | 9 passed (10)
         Start at  23:21:08
         Duration  1.57s (environment 56%, tests 22%, setup 12%, transform 6%, import 3%)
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


       Test Files  20 passed (20)
            Tests  221 passed (221)
         Start at  23:21:23
         Duration  7.86s (environment 62%, tests 22%, setup 13%, import 2%, transform 1%)

      Environment  |renderer| jsdom was created 20 times · 44.41s total, 62% of tracked time
                   create it once per worker with pool: 'vmThreads' (keeps per-file isolation) or isolate: false (shares it across files)
                   learn more: https://vitest.dev/guide/improving-performance#test-environments
---

The plan's page in the new look, with the Plan phase, its command and the Tasks with their steps.

## Changed
- views/PlanWork.tsx (PhaseLine, TaskList, Copy); PlanView.tsx takes the plan of bfc work.
- Below 1400 pixels the outline lies above the Discussion at the right; from 1400 it is a column at the left.
- The sync status and Sync now left the page: they are in the repository menu.
- An open Question to the developer says "waits for you" in the Discussion; one to somebody else has no color.
- PlanView.test.ts: only the name of the back button changed ("Back to the First mate").

## Acceptance criteria
- AC-10: plan.test.ts; T-6 checks the 10 seconds in the built app.
- AC-11: the tests of ApproveBox, Discussion, AskClaude and PlanView pass.
- AC-13, AC-14 (scrolling without motion): plan.test.ts.
- AC-15: nothing wider than its box at 900 pixels, measured in the built app.

## Tests
npm run check, vitest of the renderer; each new or changed test failed once against broken code and passed three times in a row.

## Left
none

## Questions
none
