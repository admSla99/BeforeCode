---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T22:09:25Z
agent: claude-code
task: T-4
done: true
checks:
  - command: bash 'C:\Users\Adam\AppData\Local\Temp/web.sh'
    result: passed
    rejects: false
    output: |2-

      check 0
            Tests  144 passed (144)
      vitest 1: 0
            Tests  147 passed | 2 skipped (149)
      vitest 2: 0
            Tests  179 passed | 2 skipped (181)
      vitest 3: 0
  - command: python 'C:\Users\Adam\AppData\Local\Temp/mutweb.py'
    result: passed
    rejects: true
    output: |-
      REJECTED no wake for news: looks at last once a minute without the focus, as a runner may have started elsewhere; looks for reports without the focus, less often while nobody works; wakes the First mate once for a plan that the | TestTimeoutError: Test timed out in 5000ms.
      REJECTED wakes again for the same report: wakes the First mate once for a plan that the runner finished; wakes the First mate once for new reports, not for done, and not again when the turn fails | AssertionError: expected 3 to be 2 // Object.is equality
      REJECTED done wakes too: wakes the First mate once for new reports, not for done, and not again when the turn fails | AssertionError: expected 2 to be 1 // Object.is equality
      REJECTED rests without the focus: looks at last once a minute without the focus, as a runner may have started elsewhere; looks for reports without the focus, less often while nobody works | TestTimeoutError: Test timed out in 5000ms.
      REJECTED old reports count: wakes the First mate once for new reports, not for done, and not again when the turn fails | AssertionError: expected 2 to be 1 // Object.is equality
      REJECTED the panel goes: steering > says of a stuck crewmate that it waits for the First mate, and takes words for it | TypeError: Expected container to be an Element, a Document or a DocumentFragment but got null.
      REJECTED the state has no words: says who works, for how long and how it ended; steering > says of a stuck crewmate that it waits for the First mate, and takes words for it | AssertionError: expected 'T-2: Wire the flag. Stuck' to contain 'Waits for the First mate'
      REJECTED the list puts it elsewhere: planGroups > puts a plan with a stuck crewmate where it is worked on | AssertionError: expected { a: 'others' } to deeply equal { a: 'working' }
      REJECTED reports are not decoded: tells a bfc whose crewmates do not report from one whose do | AssertionError: expected { repository: '', �(2) } to match object { crewmates: [ �(2) ], �(1) }
      REJECTED the timers of before: sync > runs at once and on the timer while focused, for the repository opened last | AssertionError: expected { sync: 15000, work: 5000, �(4) } to deeply equal { sync: 15000, work: 5000, �(4) }
      10 of 10 rejected
  - command: bash -c 'cd desktop && npm run build && npx playwright test e2e/app.spec.ts'
    result: passed
    rejects: false
    output: "\n> bfc-desktop-app@0.0.0 build\n> electron-vite build\n\n\e[36mvite v8.4.4 \e[32mbuilding ssr environment for production...\e[36m\e[39m\ntransforming...\n✓ 22 modules transformed.\nrendering chunks...\nout/main/index.js  66.95 kB\n\n\e[32m✓ built in 36ms\e[39m\n\e[36mvite v8.4.4 \e[32mbuilding ssr environment for production...\e[36m\e[39m\ntransforming...\n✓ 4 modules transformed.\nrendering chunks...\nout/preload/index.cjs  2.64 kB\n\n\e[32m✓ built in 11ms\e[39m\n\e[36mvite v8.4.4 \e[32mbuilding client environment for production...\e[36m\e[39m\ntransforming...\n✓ 59 modules transformed.\nrendering chunks...\nout/renderer/index.html                   0.39 kB\nout/renderer/assets/index-BHFyBNUP.css   32.35 kB\nout/renderer/assets/index-C56ZFWuw.js   972.20 kB\n\n\e[32m✓ built in 115ms\e[39m\n\nRunning 6 tests using 1 worker\n\n  ok 1 e2e\\app.spec.ts:51:1 › the window has the typed calls and nothing of Node or Electron (1.9s)\n  ok 2 e2e\\app.spec.ts:102:1 › reviews a plan in the repository chosen in the old app (9.4s)\n  ok 3 e2e\\app.spec.ts:201:1 › reads a long conversation and follows a claim, at 900 pixels and from the keyboard (9.8s)\n  ok 4 e2e\\app.spec.ts:276:1 › shows the crewmates of two plans and follows a session (27.1s)\n  ok 5 e2e\\app.spec.ts:408:1 › closing the window ends the turn and leaves the runner alive (9.1s)\n  ok 6 e2e\\app.spec.ts:462:1 › offers an update and refuses a download with a wrong checksum (629ms)\n\n  6 passed (59.5s)"
not_done:
  - 'AC-16: the manual run with the real Claude Code'
---

The Desktop app wakes the First mate for new reports, also without the focus, and shows a stuck crewmate

## Changed
Commit 5b08c5e. `desktop/src/main/crew.ts` and `service.ts` (the look without the focus, one wake for what is new), `src/shared` (`report`, `finished`), the panel, the sheet and the list of plans, desktop/README.md, ADR 0058.

## Acceptance criteria
- AC-13: src/main/crew.test.ts (five tests), src/renderer/src/crew.test.ts, lib/crew.test.ts, lib/plans.test.ts, src/shared/decode.test.ts.
- AC-5: the opening of a repository wakes once for what was there, in the first of the five tests.
- AC-16: not done yet; it needs the maintainer's approval of the throwaway plan and the final commit.

## Tests
npm run check; vitest: 470 passed, 4 skipped; the 6 Playwright tests of the built app with the real bfc passed; 10 of 10 mutants rejected. An existing test pins the timers of the app (src/main/service.test.ts); the two new ones are added to it.

## Left
AC-16, the manual run.

## Questions
01MAN1HKDBXRXHMY2FDHF3AN66: a departure, the look once a minute without the focus while nobody is at work.
