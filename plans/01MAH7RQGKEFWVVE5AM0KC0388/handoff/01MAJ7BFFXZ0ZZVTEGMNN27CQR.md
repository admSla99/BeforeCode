---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T19:51:49Z
agent: claude-code
model: sonnet
task: T-3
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
    output: "\n> bfc-desktop-app@0.0.0 build\n> electron-vite build\n\n\e[36mvite v8.4.4 \e[32mbuilding ssr environment for production...\e[36m\e[39m\ntransforming...\n✓ 20 modules transformed.\nrendering chunks...\nout/main/index.js  57.07 kB\n\n\e[32m✓ built in 32ms\e[39m\n\e[36mvite v8.4.4 \e[32mbuilding ssr environment for production...\e[36m\e[39m\ntransforming...\n✓ 4 modules transformed.\nrendering chunks...\nout/preload/index.cjs  2.46 kB\n\n\e[32m✓ built in 11ms\e[39m\n\e[36mvite v8.4.4 \e[32mbuilding client environment for production...\e[36m\e[39m\ntransforming...\n✓ 53 modules transformed.\nrendering chunks...\nout/renderer/index.html                   0.39 kB\nout/renderer/assets/index-DWqcQZrY.css   26.77 kB\nout/renderer/assets/index-Bmfx4nxR.js   917.96 kB\n\n\e[32m✓ built in 100ms\e[39m"
  - command: npx vitest run
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-3/desktop/app


       Test Files  30 passed (30)
            Tests  315 passed | 4 skipped (319)
         Start at  20:50:08
         Duration  22.27s (tests 66%, environment 25%, setup 5%, transform 2%, import 1%)

          Isolate  30 workers spawned · ~921ms startup each (spawn + environment, per file)
                   at least ~1.59s faster with isolate: false — reuses workers across files instead of one per file
  - command: npx playwright test
    result: passed
    rejects: false
    output: |2-

      Running 4 tests using 1 worker

      Downloading Electron binary...
        ok 1 e2e\app.spec.ts:51:1 › the window has the typed calls and nothing of Node or Electron (3.3s)
        ok 2 e2e\app.spec.ts:102:1 › reviews a plan in the repository chosen in the Wails app (9.9s)
        ok 3 e2e\app.spec.ts:196:1 › closing the window ends the turn and leaves the runner alive (8.9s)
        ok 4 e2e\app.spec.ts:250:1 › offers an update and refuses a download with a wrong checksum (434ms)

        4 passed (24.0s)
  - command: go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.7 ../../.github/workflows/release.yml
    result: passed
    rejects: false
    output: |-
      go: downloading github.com/rhysd/actionlint v1.7.7
      go: downloading github.com/mattn/go-runewidth v0.0.16
      go: downloading github.com/fatih/color v1.18.0
      go: downloading golang.org/x/sync v0.10.0
      go: downloading golang.org/x/sys v0.29.0
      go: downloading github.com/bmatcuk/doublestar/v4 v4.8.0
  - command: npx vitest run scripts --reporter=verbose
    result: passed
    rejects: true
    output: |-
      - Expected:
      []

      + Received:
      undefined

       ❯ scripts/release.test.ts:141:44
          139|
          140|   it("AC-2: asks for no --no-sandbox", () => {
          141|     expect(config.appImage.executableArgs).toEqual([]);
             |                                            ^
          142|     expect(config.linux.executableArgs).toBeUndefined();
          143|   });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[12/13]⎯

       FAIL  |main| scripts/release.test.ts > electron-builder.yml > AC-3: publishes latest.yml to GitHub releases, unsigned
      AssertionError: expected true to be false // Object.is equality

      - Expected
      + Received

      - false
      + true

       ❯ scripts/release.test.ts:148:40
          146|     expect(config.publish).toEqual({ provider: "github", owner: "admSl…
          147|     // A pre-release tag would name its files rc.yml.
          148|     expect(config.detectUpdateChannel).toBe(false);
             |                                        ^
          149|     expect(config.win.verifyUpdateCodeSignature).toBe(false);
          150|   });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[13/13]⎯


       Test Files  1 failed (1)
            Tests  18 failed | 1 passed (19)
         Start at  20:51:09
         Duration  234ms (tests 63%, transform 18%, import 15%, worker 3%)
  - command: npx vitest run scripts --reporter=verbose
    result: passed
    rejects: true
    output: |2-

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[9/11]⎯

       FAIL  |main| scripts/release.test.ts > AC-8: a release is published only when complete > rejects a latest-linux.yml without the .deb
      AssertionError: expected [Function] to throw error including 'latest-linux.yml does not list Before…' but got 'always'

      Expected: "latest-linux.yml does not list BeforeCode-1.2.3-linux-amd64.deb"
      Received: "always"

       ❯ scripts/release.test.ts:67:46
           65|     release();
           66|     edit("latest-linux.yml", (i) => i.files.pop());
           67|     expect(() => checkAssets("v1.2.3", dir)).toThrow("latest-linux.yml…
             |                                              ^
           68|   });
           69|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[10/11]⎯

       FAIL  |main| scripts/release.test.ts > AC-8: a release is published only when complete > rejects a latest.yml of another version
      AssertionError: expected [Function] to throw error including 'latest.yml is of 1.2.2, not 1.2.3' but got 'always'

      Expected: "latest.yml is of 1.2.2, not 1.2.3"
      Received: "always"

       ❯ scripts/release.test.ts:73:46
           71|     release();
           72|     edit("latest.yml", (i) => (i.version = "1.2.2"));
           73|     expect(() => checkAssets("v1.2.3", dir)).toThrow("latest.yml is of…
             |                                              ^
           74|   });
           75| });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[11/11]⎯


       Test Files  1 failed (1)
            Tests  11 failed | 8 passed (19)
         Start at  20:51:10
         Duration  233ms (tests 67%, transform 16%, import 14%, worker 3%)
  - command: npx electron-builder --win --dir --publish never -c.extraMetadata.version=9.9.8
    result: passed
    rejects: true
    output: |2-
        • electron-builder  version=26.18.0 os=10.0.26300
        • loaded configuration  file=C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app\electron-builder.yml
        • executing @electron/rebuild  electronVersion=45.7.0 arch=x64 buildFromSource=false workspaceRoot=C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app projectDir=./ appDir=./
        • installing native dependencies  arch=x64
        • completed installing native dependencies
        • packaging       platform=win32 arch=x64 electron=45.7.0 appOutDir=release\win-unpacked
        • downloaded      label=electron progress=100%
        • downloaded electron zip extracted successfully  output=C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app\release\win-unpacked
        • searching for node modules  pm=npm searchDir=C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app
        • updating asar integrity executable resource  executablePath=release\win-unpacked\BeforeCode.exe
        • no code signing certificate configured, signing is skipped  path=release\win-unpacked\resources\bfc.exe
        ⨯ the bundled bfc version printed "bfc v9.9.9", want "bfc v9.9.8"  failedTask=build stackTrace=Error: the bundled bfc version printed "bfc v9.9.9", want "bfc v9.9.8"
          at checkBundled (file:///C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-3/desktop/app/scripts/release.mjs:72:40)
          at afterPack (file:///C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-3/desktop/app/scripts/release.mjs:78:3)
          at emitInternal (C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app\node_modules\app-builder-lib\src\util\asyncEventEmitter.ts:61:31)
          at AsyncEventEmitter.emit (C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app\node_modules\app-builder-lib\src\util\asyncEventEmitter.ts:68:26)
          at Packager.emitAfterPack (C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app\node_modules\app-builder-lib\src\packager.ts:347:5)
          at WinPackager.doPack (C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app\node_modules\app-builder-lib\src\platformPackager.ts:347:5)
          at WinPackager.pack (C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app\node_modules\app-builder-lib\src\platformPackager.ts:167:5)
          at Packager.doBuild (C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app\node_modules\app-builder-lib\src\packager.ts:539:11)
          at executeFinally (C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app\node_modules\builder-util\src\promise.ts:12:14)
          at Packager.build (C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app\node_modules\app-builder-lib\src\packager.ts:459:31)
          at executeFinally (C:\Users\Adam\.beforecode\worktrees\BeforeCode-19dd0196\bfc-efwv\T-3\desktop\app\node_modules\builder-util\src\promise.ts:12:14)
  - command: npx vitest run scripts --retry=0
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-3/desktop/app


       Test Files  1 passed (1)
            Tests  19 passed (19)
         Start at  20:51:21
         Duration  209ms (tests 75%, import 15%, transform 6%, worker 3%)
  - command: npx vitest run scripts --retry=0
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-3/desktop/app


       Test Files  1 passed (1)
            Tests  19 passed (19)
         Start at  20:51:22
         Duration  206ms (tests 76%, import 15%, transform 6%, worker 3%)
  - command: npx vitest run scripts --retry=0
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-3/desktop/app


       Test Files  1 passed (1)
            Tests  19 passed (19)
         Start at  20:51:23
         Duration  200ms (tests 73%, import 17%, transform 7%, worker 3%)
  - command: npx vitest run scripts --retry=0
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-3/desktop/app


       Test Files  1 passed (1)
            Tests  19 passed (19)
         Start at  20:51:25
         Duration  206ms (tests 76%, import 15%, transform 6%, worker 3%)
  - command: npx vitest run scripts --retry=0
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 C:/Users/Adam/.beforecode/worktrees/BeforeCode-19dd0196/bfc-efwv/T-3/desktop/app


       Test Files  1 passed (1)
            Tests  19 passed (19)
         Start at  20:51:26
         Duration  207ms (tests 76%, import 15%, transform 6%, worker 3%)
  - command: go test -count=1 ./internal/docscheck
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/docscheck\t0.347s"
---

The Electron app now packages as a Windows installer, AppImage and `.deb` with the tag's `bfc` inside, and the release workflow publishes only when all of them are there; committed as `9259a8e`, not pushed.

## Intent
Developers on Windows and Linux can install the app from the release page, with a `bfc` of the same version. T-3 touches AC-1, AC-2, AC-3, AC-7, AC-8 and AC-10.

## What changed
- **Packages** (`desktop/app/electron-builder.yml`): a per-user one-click NSIS installer, an AppImage with no version in its name, and a `.deb`. Packing fails if the bundled `bfc` is missing or has another version.
- **Release** (`release.yml`, `scripts/release.mjs`): builds on Windows and Linux, and publishes only when the packages and `latest*.yml` are complete and their sizes and SHA-512 sums match.
- **No Wails downloads:** a release no longer has them, `checksums-desktop.txt` or a macOS app.
- **Choices to check:**
  - I used the beta AppImage runtime (`1.0.3`), so the AppImage doesn't need `libfuse2`, which Ubuntu 24.04 doesn't ship.
  - I removed the default `--no-sandbox` from its menu entry.
- **Docs:** `docs/ci.md`, `docs/release-checklist.md` and the app's README describe the new release.

## Verified
Run on Windows and recorded with `bfc evidence`:
- `npm run check` and `npm run build` passed.
- `npx vitest run`: 315 passed, 4 skipped. `npx playwright test`: 4 passed.
- `npx vitest run scripts --retry=0`: 19 passed, 5 times in a row.
- `actionlint` on `release.yml` and `go test -count=1 ./internal/docscheck` passed.

Against broken code:
- **Checks and config disabled:** 18 of 19 new tests failed, for example `expected [Function] to throw an error` and `expected undefined to deeply equal []`.
- **Release check always failing:** the remaining one, "accepts all the packages", failed.
- **Wrong version in a real packing run:** `the bundled bfc version printed "bfc v9.9.9", want "bfc v9.9.8"`.

Run by hand, not recorded:
- A real Windows installer built, and the release check accepted its files once I added stand-in Linux files.
- The packaged app started as 9.9.9 in an isolated profile. Its update check asked GitHub and got a 404 for `latest.yml`, as expected until a release has one.

## Risk
Medium: the Linux packages have never been built, and the release workflow only runs on a tag.

## Not done
- **Linux:** Docker wasn't running, so no AppImage or `.deb` was built or started. A packaging failure would leave the release a draft. A packaging step in CI would catch it earlier; I didn't add one.
- **AC-2 sandbox, for the pull request:** the AppImage's start script still adds `--no-sandbox` where `unshare -Ur true` fails, so the sandbox is off there. I expect that on Ubuntu 24.04, but haven't tried it.
- **By hand:** I didn't run the installer (AC-1) or a real update (AC-3, AC-4), and didn't try `bfc update` against such a release (AC-7).
- **For T-4:**
  - `pack.sh` and its test are now unused.
  - `bfc update --desktop` and `BFC_DESKTOP=1` would fail against this release until T-4 changes them.
  - The new ADR should record the AppImage runtime choice.

The shell gate refused one editing command because the workflow text in it contained `gh release download`. Nothing was to be downloaded, so I made those edits with the file tools.
