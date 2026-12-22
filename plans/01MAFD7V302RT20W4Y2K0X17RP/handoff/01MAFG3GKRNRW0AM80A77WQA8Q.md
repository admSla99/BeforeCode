---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:27:02Z
agent: claude-code
task: T-4
done: true
checks:
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/6b18af18-67d5-4380-b320-6291a995fe00/scratchpad/m1/desktop -count=1 -run TestTheLoop ./internal/service
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheLoopRestsWithoutTheFocusOrTheRepository (1.43s)
          work_test.go:223: unfocused: bfc work ran 5 times with --local and 1 in full
          work_test.go:236: the loop still reads the repository that was closed: 10, then 12
      --- FAIL: TestTheLoopTriesAgainAfterAFailure (20.62s)
          work_test.go:292: no work was reported
      --- FAIL: TestTheLoopAsksForTheMerge (20.65s)
          work_test.go:264: no work was reported
      FAIL
      FAIL	github.com/admSla99/BeforeCode/desktop/internal/service	27.626s
      FAIL
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/6b18af18-67d5-4380-b320-6291a995fe00/scratchpad/m2/desktop -count=1 -run TestTheLoop ./internal/service
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheLoopReportsTheWorkOnlyWhenItChanged (1.30s)
          work_test.go:200: nothing changed, but bfc work ran 4 times in full and 3 results were reported
          work_test.go:206: reported {Repository:C:\Users\Adam\AppData\Local\Temp\TestTheLoopReportsTheWorkOnlyWhenItChanged2973432850\001 Seq:2 Viewer:{Name:Ada Email:ada@example.com} Plans:[{ShortID:bfc-1aaa Title:Pay State:in-progress Phase:0x35e94ca22d0 Tasks:[{ID:T-1 Text:Add the client. State:paused Holder:0x35e951200a0 Agent:claude-code Since:0x35e94e94020 WaitsFor:[]} {ID:T-2 Text:Wire it. State:open Holder:<nil> Agent: Since:<nil> WaitsFor:[T-1]}] Steps:[{Step:change-review State:blocked Round:4 Verdict:blocking Number:0} {Step:pull-request State:open Round:0 Verdict: Number:7}]} {ShortID:bfc-2bbb Title:Idea State:draft Phase:<nil> Tasks:[] Steps:[]}]}
          work_test.go:210: after one change bfc work ran 8 times in full, and 6 more results were reported
      --- FAIL: TestTheLoopAsksForTheMerge (1.37s)
          work_test.go:256: before the interval bfc work ran 4 times in full
          work_test.go:265: reported &{Name:merge Message:T-1 failed. WaitsOn:[{Name:Ada Email:ada@example.com}] Command:bfc run bfc-1aaa --background}
          work_test.go:272: merged, but bfc work ran 9 times in full
      --- FAIL: TestTheLoopSeesAnotherProcessWrite (36.73s)
          work_test.go:313: no work was reported
      FAIL
      FAIL	github.com/admSla99/BeforeCode/desktop/internal/service	43.610s
      FAIL
  - command: go test -count=3 -run 'TestWork|TestTheLoop|TestTheTasks' ./internal/service
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/desktop/internal/service\t32.492s"
  - command: npx vitest run src/App.test.ts
    result: passed
    rejects: true
    output: "                  \e[36m<span\e[39m\n                    \e[33mclass\e[39m=\e[32m\"mono svelte-195wwj7\"\e[39m\n                  \e[36m>\e[39m\n                    \e[0mbfc-bbbb\e[0m\n                  \e[36m</span>\e[39m\n                  \e[0m Imports\e[0m\n                \e[36m</button>\e[39m\n                \e[0m \e[0m\n              \e[36m</div>\e[39m\n              \e[0m \e[0m\n              \e[0m \e[0m\n              \e[0m \e[0m\n              \e[36m<p\e[39m\n                \e[33mclass\e[39m=\e[32m\"svelte-195wwj7\"\e[39m\n              \e[36m>\e[39m\n                \e[0mIn progress.\e[0m\n              \e[36m</p>\e[39m\n              \e[0m \e[0m\n              \e[0m \e[0m\n              \e[36m<ul\e[39m\n                \e[33maria-label\e[39m=\e[32m\"Tasks of bfc-bbbb\"\e[39m\n                \e[33mclass\e[39m=\e[32m\"svelte-195wwj7\"\e[39m\n              \e[36m>\e[39m\n                \e[0m \e[0m\n              \e[36m</ul>\e[39m\n            \e[36m</article>\e[39m\n            \e[0m\e[0m\n          \e[36m</section>\e[39m\n        \e[36m</div>\e[39m\n      \e[36m</aside>\e[39m\n    \e[36m</div>\e[39m\n    \e[0m\e[0m\n  \e[36m</div>\e[39m\n\e[36m</body>\e[39m\n ❯ waitForWrapper node_modules/@testing-library/dom/dist/wait-for.js:163:27\n ❯ node_modules/@testing-library/dom/dist/query-helpers.js:86:33\n ❯ src/App.test.ts:194:16\n\n\n⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯"
  - command: npx vitest run
    result: passed
    rejects: false
    output: |-
      npm warn Unknown project config "minimum-release-age". This will stop working in the next major version of npm. See `npm help npmrc` for supported config options.

       RUN  v5.1.2 C:/Users/Adam/Projects/BeforeCode/desktop/frontend


       Test Files  12 passed (12)
            Tests  118 passed (118)
         Start at  19:26:20
         Duration  3.92s (environment 58%, setup 21%, tests 12%, transform 7%, import 1%)
  - command: npm run check
    result: passed
    rejects: false
    output: |-
      npm warn Unknown project config "minimum-release-age". This will stop working in the next major version of npm. See `npm help npmrc` for supported config options.

      > bfc-desktop-frontend@0.0.0 check
      > svelte-check --tsconfig ./tsconfig.json

      1797963986708 START "c:\\Users\\Adam\\Projects\\BeforeCode\\desktop\\frontend"
      1797963986709 COMPLETED 233 FILES 0 ERRORS 0 WARNINGS 0 FILES_WITH_PROBLEMS
  - command: go vet ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=1 ./...
    result: passed
    rejects: false
    output: |-
      ?   	github.com/admSla99/BeforeCode/desktop	[no test files]
      ok  	github.com/admSla99/BeforeCode/desktop/build/release	3.494s
      ok  	github.com/admSla99/BeforeCode/desktop/internal/bfccli	2.308s
      ok  	github.com/admSla99/BeforeCode/desktop/internal/service	33.361s
---

Added the loop that keeps the Tasks pane current without a click.

## Changed
- desktop/internal/service/work.go: `watchWork` asks `bfc work --json --local` every 5 s while the window is focused, and `bfc work --json` when the answer changed or, once a minute, while a plan waits for its merge; the result goes to the window as the `work` event. `Work` reads the clone first, so that the loop misses no change after it.
- sync.go starts it with the repository, main.go registers the event, App.svelte shows it. desktop/README.md.

## Acceptance criteria
- AC-10: TestTheLoopSeesAnotherProcessWrite (the real bfc at the real interval), TestTheLoopReportsTheWorkOnlyWhenItChanged, App.test "follows the work event".
- AC-11: TestTheLoopRestsWithoutTheFocusOrTheRepository, TestTheLoopReportsTheWorkOnlyWhenItChanged, TestTheLoopAsksForTheMerge.

## Tests
All desktop Go tests, vitest, svelte-check and go vet: passed. The new Go tests three times. Every new test fails on broken code.

## Left
none; the Change review and the pull request follow.

## Questions
none
