---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T19:44:46Z
agent: claude-code
model: sonnet
task: T-1
done: true
checks:
  - command: npm run check
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 check
      > tsc -p tsconfig.node.json && tsc -p tsconfig.web.json && tsc -p tsconfig.e2e.json
  - command: npm run build
    result: passed
    rejects: false
    output: "\n> bfc-desktop-app@0.0.0 build\n> electron-vite build\n\n\e[36mvite v8.4.4 \e[32mbuilding ssr environment for production...\e[36m\e[39m\ntransforming...\n✓ 20 modules transformed.\nrendering chunks...\nout/main/index.js  57.07 kB\n\n\e[32m✓ built in 35ms\e[39m\n\e[36mvite v8.4.4 \e[32mbuilding ssr environment for production...\e[36m\e[39m\ntransforming...\n✓ 4 modules transformed.\nrendering chunks...\nout/preload/index.cjs  2.46 kB\n\n\e[32m✓ built in 11ms\e[39m\n\e[36mvite v8.4.4 \e[32mbuilding client environment for production...\e[36m\e[39m\ntransforming...\n✓ 53 modules transformed.\nrendering chunks...\nout/renderer/index.html                   0.39 kB\nout/renderer/assets/index-DWqcQZrY.css   26.77 kB\nout/renderer/assets/index-Bmfx4nxR.js   917.96 kB\n\n\e[32m✓ built in 105ms\e[39m"
  - command: npx vitest run
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-1/desktop/app


       Test Files  29 passed (29)
            Tests  296 passed | 4 skipped (300)
         Start at  20:42:49
         Duration  21.68s (tests 68%, environment 25%, setup 5%, import 1%, transform 1%)

          Isolate  29 workers spawned · ~882ms startup each (spawn + environment, per file)
                   at least ~1.44s faster with isolate: false — reuses workers across files instead of one per file
  - command: npx playwright test
    result: passed
    rejects: false
    output: |2-

      Running 4 tests using 1 worker

        ok 1 e2e\app.spec.ts:51:1 › the window has the typed calls and nothing of Node or Electron (2.4s)
        ok 2 e2e\app.spec.ts:102:1 › reviews a plan in the repository chosen in the Wails app (9.6s)
        ok 3 e2e\app.spec.ts:196:1 › closing the window ends the turn and leaves the runner alive (9.1s)
        ok 4 e2e\app.spec.ts:250:1 › offers an update and refuses a download with a wrong checksum (444ms)

        4 passed (22.9s)
  - command: npx vitest run src/main/shared.test.ts --reporter=verbose
    result: passed
    rejects: true
    output: |2-
          295| });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[15/17]⎯

       FAIL  |main| src/main/shared.test.ts > addToUserPath > adds the directory once and keeps the value as it was
      AssertionError: expected [ 'REG_EXPAND_SZ', …(1) ] to deeply equal [ 'REG_EXPAND_SZ', …(1) ]

      - Expected
      + Received

        [
          "REG_EXPAND_SZ",
      -   "%USERPROFILE%\\bin;C:\\tools\\bfc",
      +   "%USERPROFILE%\\bin;",
        ]

       ❯ src/main/shared.test.ts:313:30
          311|     await addToUserPath("C:\\tools\\bfc", key);
          312|     await addToUserPath("c:\\Tools\\BFC\\", key);
          313|     expect(await value(key)).toEqual(["REG_EXPAND_SZ", "%USERPROFILE%\…
             |                              ^
          314|   }, 60_000);
          315|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[16/17]⎯

       FAIL  |main| src/main/shared.test.ts > addToUserPath > makes the value where there is none
      Error: Command failed: reg query HKCU\Software\bfc-test-bf11d78f-4465-49df-b80a-43d64377cb0d /v Path
      ERROR: The system was unable to find the specified registry key or value.

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯
      Serialized Error: { code: 1, killed: false, signal: null, cmd: 'reg query HKCU\Software\bfc-test-bf11d78f-4465-49df-b80a-43d64377cb0d /v Path', stdout: '', stderr: 'ERROR: The system was unable to find the specified registry key or value.
      ' }
      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[17/17]⎯


       Test Files  1 failed (1)
            Tests  17 failed | 9 passed | 2 skipped (28)
         Start at  20:43:49
         Duration  11.89s (tests 99%)
  - command: npx vitest run src/main/shared.test.ts --retry=0
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-1/desktop/app


       Test Files  1 passed (1)
            Tests  26 passed | 2 skipped (28)
         Start at  20:44:03
         Duration  3.61s (tests 99%, import 1%, transform 1%)
  - command: npx vitest run src/main/shared.test.ts --retry=0
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-1/desktop/app


       Test Files  1 passed (1)
            Tests  26 passed | 2 skipped (28)
         Start at  20:44:08
         Duration  3.47s (tests 99%, import 1%, transform 1%)
  - command: npx vitest run src/main/shared.test.ts --retry=0
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-1/desktop/app


       Test Files  1 passed (1)
            Tests  26 passed | 2 skipped (28)
         Start at  20:44:12
         Duration  3.42s (tests 99%, import 1%, transform 1%)
  - command: npx vitest run src/main/shared.test.ts --retry=0
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-1/desktop/app


       Test Files  1 passed (1)
            Tests  26 passed | 2 skipped (28)
         Start at  20:44:17
         Duration  3.46s (tests 99%, import 1%, transform 1%)
  - command: npx vitest run src/main/shared.test.ts --retry=0
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-1/desktop/app


       Test Files  1 passed (1)
            Tests  26 passed | 2 skipped (28)
         Start at  20:44:21
         Duration  3.41s (tests 99%, import 1%, transform 1%)
  - command: npx vitest run src/main/shared.test.ts --reporter=verbose
    result: passed
    rejects: true
    output: |2-
          280|   });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[8/9]⎯

       FAIL  |main| src/main/shared.test.ts > AC-11: the Wails app > is not offered by an app that brings no bfc
      AssertionError: expected [ { type: 'question', …(5) } ] to deeply equal []

      - Expected
      + Received

      - []
      + [
      +   {
      +     "buttons": [
      +       "Keep it",
      +       "Remove it",
      +     ],
      +     "cancelId": 0,
      +     "defaultId": 0,
      +     "detail": "This app replaces the old one, which is still at C:\\Users\\Adam\\AppData\\Local\\Temp\\bfc-app-1L7de8\\bfc-desktop.exe. Only that file is removed.",
      +     "message": "Remove the old Desktop app?",
      +     "type": "question",
      +   },
      + ]

       ❯ src/main/shared.test.ts:287:21
          285|     const d = dialogs(1);
          286|     await start(c, d.ask);
          287|     expect(d.boxes).toEqual([]);
             |                     ^
          288|   });
          289|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[9/9]⎯


       Test Files  1 failed (1)
            Tests  9 failed | 17 passed | 2 skipped (28)
         Start at  20:44:32
         Duration  3.58s (tests 98%, transform 1%, import 1%)
---

The app now installs or updates the shared `bfc` when it starts, and offers once to remove the Wails app beside it. The `index.ts` conflict with T-2 is resolved in merge commit `fc005da`, which was already there; I checked it and changed nothing more. The worktree is clean and nothing is pushed.

## Changed
- **`bfc` at start:** with none found, the app installs its own. It replaces an older release, and leaves a newer one or a `dev` build alone (`desktop/app/src/main/shared.ts`).
- **Merge with T-2:** `bfc` is found or updated first, then the window opens. The app's update check starts before the start-up dialogs, so an open dialog doesn't delay it (`desktop/app/src/main/index.ts`).

## Acceptance criteria
- **AC-1:** partly covered. The app's side is tested; the installer comes with T-3.
- **AC-5:** covered by `shared.test.ts`.
- **AC-11:** covered by `shared.test.ts`.

## Verified
All run on Windows after the merge and recorded with `bfc evidence`:

| Command | Result |
| --- | --- |
| `npm run check`, `npm run build` | passed |
| `npx vitest run` | 296 passed, 4 skipped |
| `npx playwright test` | 4 passed |
| `npx vitest run src/main/shared.test.ts --retry=0`, 5 times in a row | 26 passed, 2 skipped each time |

I also ran `shared.test.ts` against two deliberately broken versions of `shared.ts`, then restored it. Every test that runs on Windows failed against at least one:
- **Install, update, Path and dialog logic disabled:** 17 tests failed. I didn't capture their assertion messages.
- **Always updating, and offering removal when it shouldn't:** 9 tests failed, for example `expected 'v1.2.0' to be 'dev\nfound'` and `expected [ { type: 'question', …(5) } ] to deeply equal []`.

## Risk
Medium: the app writes to the `bfc` on `PATH` and to the user `Path`, and no packaged app has done either yet.

## Not done
- **Skipped on Windows:** two `shared.test.ts` tests for other systems ("says how to put the directory on PATH" and "replaces the file a link on PATH points to") haven't been run here or seen failing.
- **Real install:** nothing was run from an installer, AppImage or `.deb`; that needs T-3 and a test by hand.
- **Go tests and lint:** not run, as T-1 changes only `desktop/app/`.
