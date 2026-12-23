---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:49:53Z
agent: claude-code
task: T-1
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


       Test Files  3 passed (3)
            Tests  24 passed (24)
         Start at  13:49:02
         Duration  382ms (tests 35%, import 32%, transform 17%, worker 16%, environment 1%)
  - command: npm run test:e2e
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 test:e2e
      > playwright test


      Running 1 test using 1 worker

        ok 1 e2e\app.spec.ts:9:1 › the window has the typed calls and nothing of Node or Electron (1.2s)

        1 passed (1.9s)
  - command: npm run test:e2e
    result: passed
    rejects: true
    output: |2-

      > bfc-desktop-app@0.0.0 test:e2e
      > playwright test


      Running 1 test using 1 worker

        x  1 e2e\app.spec.ts:9:1 › the window has the typed calls and nothing of Node or Electron (1.5s)


        1) e2e\app.spec.ts:9:1 › the window has the typed calls and nothing of Node or Electron ──────────

          Error: expect(received).toEqual(expected) // deep equality

          - Expected  - 1
          + Received  + 1

            Object {
              "contextIsolation": true,
              "nodeIntegration": false,
          -   "sandbox": true,
          +   "sandbox": false,
            }

            17 |       return { contextIsolation, sandbox, nodeIntegration };
            18 |     });
          > 19 |     expect(prefs).toEqual({ contextIsolation: true, sandbox: true, nodeIntegration: false });
               |                   ^
            20 |
            21 |     const seen = await page.evaluate(() => {
            22 |       const w = window as unknown as Record<string, unknown> & { bfc: { calls: object } };
              at C:\Users\Adam\.t3\worktrees\BeforeCode\bfc-5zjw-desktop-app-on-51c882a92458f81e\desktop\app\e2e\app.spec.ts:19:19

          Error Context: test-results\app-the-window-has-the-typ-056c2-nothing-of-Node-or-Electron\error-context.md

        1 failed
          e2e\app.spec.ts:9:1 › the window has the typed calls and nothing of Node or Electron ───────────
  - command: npm test
    result: passed
    rejects: true
    output: |2-
       ❯ src/main/links.test.ts:12:29
           10|   "does not open %j",
           11|   (url) => {
           12|     expect(isExternal(url)).toBe(false);
             |                             ^
           13|   },
           14| );

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[3/4]⎯

       FAIL  |main| src/shared/api.test.ts > offers every call of the Wails service
      AssertionError: expected [ 'Answer', 'AnswerQuestion', …(26) ] to deeply equal [ 'Answer', 'AnswerQuestion', …(27) ]

      - Expected
      + Received

      @@ -25,7 +25,6 @@
          "StopAnswer",
          "StopFirstmate",
          "Submit",
          "SyncNow",
          "TasksPaneOpen",
      -   "Work",
        ]

       ❯ src/shared/api.test.ts:17:33
           15|   const go = [...wails("service.ts").matchAll(/^export function (\w+)\…
           16|   expect(go.length).toBeGreaterThan(20);
           17|   expect([...callNames].sort()).toEqual([...go.filter((n) => n !== "St…
             |                                 ^
           18| });
           19|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[4/4]⎯


       Test Files  3 failed (3)
            Tests  6 failed | 18 passed (24)
         Start at  13:49:18
         Duration  402ms (transform 33%, tests 32%, import 20%, worker 15%)
---

desktop/app builds, starts a secured window and has the types of every call and event; CI jobs and ADR 0052 are in place.

## Changed
- desktop/app: electron-vite, React 19, Tailwind CSS 4, shadcn/ui Button; src/shared (types.ts, api.ts), src/main (window, assets, links), src/preload, an empty App; vitest and Playwright set up.
- ci.yml job desktop-app (Linux, Windows), macos.yml job desktop-app (build only), ADR 0052, status of ADR 0027, docs/design.md, docs/ci.md, AGENTS.md.
- The window loads its files through the scheme bfc-app:// instead of file://, with the policy as a header.

## Acceptance criteria
- AC-1: partly, src/shared/api.test.ts compares calls, events and fields with the Wails bindings. The behaviour follows in T-2 and T-3.
- AC-6: partly, e2e/app.spec.ts, assets.test.ts, links.test.ts. The Markdown rules follow in T-4 and T-5.
- AC-8: the jobs are written; the pull request runs them.

## Tests
npm run check, npm test (24), npm run test:e2e (1), go test ./internal/docscheck: passed. Rejects: sandbox off fails the e2e test; a loose policy, path check and link list, and a missing call fail 6 vitest cases.

## Left
none

## Questions
none
