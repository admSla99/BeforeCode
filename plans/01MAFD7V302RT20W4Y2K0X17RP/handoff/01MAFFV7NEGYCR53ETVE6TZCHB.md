---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:22:31Z
agent: claude-code
task: T-3
done: true
checks:
  - command: bash C:/Users/Adam/AppData/Local/Temp/fmut.sh
    result: passed
    rejects: true
    output: |2-
          "1 h",
      -   "47 h",
      +   "1 days",
          "2 days",
        ]

       ❯ src/lib/TasksPane.test.ts:156:77
          154|   it("tells a duration in one unit", () => {
          155|     const ago = (min: number) => duration(new Date(now.getTime() - min…
          156|     expect([ago(-5), ago(0), ago(59), ago(60), ago(47 * 60), ago(48 * …
             |                                                                             ^
          157|   });
          158|   it("says a Paused Task with its last holder", () => {

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[19/20]⎯

       FAIL  src/lib/TasksPane.test.ts > the words > says a Paused Task with its last holder
      AssertionError: expected 'Open · Ben · 1 h' to be 'Paused · Ben · 1 h' // Object.is equality

      Expected: "Paused · Ben · 1 h"
      Received: "Open · Ben · 1 h"

       ❯ src/lib/TasksPane.test.ts:159:104
          157|   });
          158|   it("says a Paused Task with its last holder", () => {
          159|     expect(taskWords(task("T-1", "paused", { holder: ben, since: "2026…
             |                                                                                                        ^
          160|   });
          161| });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[20/20]⎯


       Test Files  2 failed | 10 passed (12)
            Tests  20 failed | 97 passed (117)
         Start at  19:20:23
         Duration  5.44s (environment 47%, tests 21%, setup 19%, transform 12%, import 1%)

      cp: cannot create regular file 'lib/work.ts': No such file or directory
      cp: cannot create regular file 'lib/TasksPane.svelte': No such file or directory
  - command: bash C:/Users/Adam/AppData/Local/Temp/fmut2.sh
    result: passed
    rejects: true
    output: "        \e[33mclass\e[39m=\e[32m\"groups svelte-195wwj7\"\e[39m\n      \e[36m>\e[39m\n        \e[36m<p\e[39m\n          \e[33mclass\e[39m=\e[32m\"error svelte-195wwj7\"\e[39m\n          \e[33mrole\e[39m=\e[32m\"alert\"\e[39m\n        \e[36m>\e[39m\n          \e[0mgit failed\e[0m\n        \e[36m</p>\e[39m\n        \e[0m \e[0m\n        \e[0m \e[0m\n        \e[36m<p\e[39m\n          \e[33mclass\e[39m=\e[32m\"muted svelte-195wwj7\"\e[39m\n        \e[36m>\e[39m\n          \e[0mNo plans to work on.\e[0m\n        \e[36m</p>\e[39m\n        \e[0m \e[0m\n      \e[36m</div>\e[39m\n    \e[36m</aside>\e[39m\n    \e[0m\e[0m\n  \e[36m</div>\e[39m\n\e[36m</body>\e[39m\n ❯ Object.getElementError node_modules/@testing-library/dom/dist/config.js:37:19\n ❯ node_modules/@testing-library/dom/dist/query-helpers.js:76:38\n ❯ node_modules/@testing-library/dom/dist/query-helpers.js:52:17\n ❯ node_modules/@testing-library/dom/dist/query-helpers.js:95:19\n ❯ src/lib/TasksPane.test.ts:149:19\n    147|     show(work(plan(\"bfc-5\", \"in-progress\", \"working\")), { error: \"git …\n    148|     expect(screen.getByRole(\"alert\").textContent).toBe(\"git failed\");\n    149|     expect(screen.getByText(/Title bfc-5/)).toBeTruthy();\n       |                   ^\n    150|   });\n    151| });\n\n⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[15/15]⎯\n\n\n Test Files  1 failed (1)\n      Tests  36 failed | 2 passed (38)\n   Start at  19:20:43\n   Duration  1.28s (environment 54%, transform 18%, setup 18%, tests 9%, import 1%)"
  - command: bash C:/Users/Adam/AppData/Local/Temp/gmut.sh
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheTasksPaneChoiceIsKept (0.02s)
          work_test.go:91: after another repository: open true, repository "C:/work/shop"
          work_test.go:97: open again: open true, repository ""
      --- FAIL: TestWorkDecodesBfcWork (0.22s)
          work_test.go:36: work {Repository:C:\Users\Adam\AppData\Local\Temp\TestWorkDecodesBfcWork1457568469\001 Seq:0 Viewer:{Name: Email:} Plans:[{ShortID:bfc-1aaa Title:Pay State:in-progress Phase:0x17e74ce960f0 Tasks:[{ID:T-1 Text:Add the client. State:paused Holder:0x17e74cd82320 Agent:claude-code Since:0x17e74cd94100 WaitsFor:[]} {ID:T-2 Text:Wire it. State:open Holder:<nil> Agent: Since:<nil> WaitsFor:[T-1]}] Steps:[{Step:change-review State:blocked Round:4 Verdict:blocking Number:0} {Step:pull-request State:open Round:0 Verdict: Number:7}]} {ShortID:bfc-2bbb Title:Idea State:draft Phase:<nil> Tasks:[] Steps:[]}]}
      --- FAIL: TestWorkOfARealClone (8.43s)
          work_test.go:66: work {Repository:C:\Users\Adam\AppData\Local\Temp\TestWorkOfARealClone1854774715\002\Ana Seq:0 Viewer:{Name: Email:} Plans:[{ShortID:bfc-0s8m Title:Payments State:draft Phase:<nil> Tasks:[{ID:T-1 Text:Add the client. State:open Holder:<nil> Agent: Since:<nil> WaitsFor:[]}] Steps:[]}]}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/desktop/internal/service	12.312s
      FAIL
  - command: go vet -C . ./...
    result: passed
    rejects: false
    output: ""
  - command: npm run check
    result: passed
    rejects: false
    output: |-
      npm warn Unknown project config "minimum-release-age". This will stop working in the next major version of npm. See `npm help npmrc` for supported config options.

      > bfc-desktop-frontend@0.0.0 check
      > svelte-check --tsconfig ./tsconfig.json

      1797963730491 START "c:\\Users\\Adam\\Projects\\BeforeCode\\desktop\\frontend"
      1797963730493 COMPLETED 233 FILES 0 ERRORS 0 WARNINGS 0 FILES_WITH_PROBLEMS
  - command: npx vitest run
    result: passed
    rejects: false
    output: |-
      npm warn Unknown project config "minimum-release-age". This will stop working in the next major version of npm. See `npm help npmrc` for supported config options.

       RUN  v5.1.2 C:/Users/Adam/Projects/BeforeCode/desktop/frontend


       Test Files  12 passed (12)
            Tests  117 passed (117)
         Start at  19:22:07
         Duration  4.19s (environment 68%, setup 15%, transform 8%, tests 8%, import 1%)
  - command: go test -count=2 -run 'TestWork|TestTheTasks|TestTheLast' ./internal/service
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/desktop/internal/service\t14.996s"
---

Added the Tasks pane beside every view, with its rail and the kept choice.

## Changed
- desktop/frontend/src/lib/work.ts: `groupOf`, the one rule for the group, and the words. TasksPane.svelte: the pane and the rail. App.svelte places it and reloads it with the app.
- desktop/internal/service/work.go: `Work`, numbered answers so that an older one never replaces a newer one. service.go: `TasksPaneOpen`, `SetTasksPaneOpen`; choosing a repository keeps the other settings.
- CONTEXT.md (Tasks pane), desktop/README.md, docs/design.md. Generated bindings.

## Acceptance criteria
- AC-8: App.test "shows the Tasks pane beside every view", TasksPane.test groupOf and "opens a plan, copies its command", TestWorkDecodesBfcWork.
- AC-9: App.test (hide, kept choice, narrow window), TestTheTasksPaneChoiceIsKept.
- AC-12: "offers nothing that writes". AC-13: "folds Backlog and Done with their counts", groupOf. AC-14 and AC-15, the pane part: "shows the Tasks and steps of a plan in Working", "without a review row when none ran".

## Tests
vitest, svelte-check, go vet and the service tests: passed. Every new test fails on broken code. Looked at in a server build with the fake bfc at 1100 and 1600 pixels.

## Left
none; the loop is T-4.

## Questions
none
