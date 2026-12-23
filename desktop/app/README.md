# BeforeCode Desktop app on Electron

This app replaces the Wails app in `desktop/` (ADR 0052, tracking issue #316). It does what `desktop/README.md` describes, with the same screens, against the same `bfc`. A release has it as an installer for Windows x64 and as an AppImage and a `.deb` for Linux x64; there is no macOS download.

It reaches plans only by running `bfc … --json` (ADR 0027). Run from the source, it takes the `bfc` next to its executable (on macOS also the one beside the `.app`), else the one on `PATH`. On Windows only a `bfc.exe` counts on `PATH`, because Node.js cannot start a `.cmd` without a shell.

## The shared `bfc`

An installed app brings the `bfc` of its release in its resources, and never runs it from there (`src/main/shared.ts`). At its start:

- It looks for `bfc` on `PATH`, then in the directory of the install scripts (`%LOCALAPPDATA%\Programs\bfc`, else `~/.local/bin`).
- With none it installs its own there. On Windows it adds the directory to the user `Path`; elsewhere it says how, as `install.sh` does.
- An older release is replaced as `bfc update` does it. A newer one and a `dev` build are left alone.
- When the Wails app (`bfc-desktop.exe`, or `bfc-desktop` on Linux) lies beside that `bfc`, it offers once to remove that file.

## Run

Needs Node.js 24.15 or newer with npm, and a `bfc` on `PATH`.

```
cd desktop/app
npm ci
npm run dev                         # the window reloads when the code changes
npm run build && npm start          # the built app
```

`npm ci` installs no Electron binary. `npm run dev`, `npm start` and `npm run test:e2e` download it first when it is missing (`install-electron`). On Linux, Chromium's sandbox needs user namespaces or its helper owned by root; when the app says so (Ubuntu 24.04 does):

```
sudo chown root:root node_modules/electron/dist/chrome-sandbox
sudo chmod 4755 node_modules/electron/dist/chrome-sandbox
```

## Package

`electron-builder.yml` has the packages of a release, and `scripts/release.mjs` what the release workflow does around them. The packed app must bring a `bfc` of its own version, so build one first (`bfc.exe` on Windows):

```
cd desktop/app
go build -C ../.. -ldflags "-X main.version=v0.0.0" -o desktop/app/build/bfc/bfc ./cmd/bfc
npm run build && npx electron-builder --publish never    # into release/
```

- The Windows installer is for one user, needs no administrator and is not signed.
- The AppImage needs no `libfuse2`. Where `unshare -Ur true` fails, its start script adds `--no-sandbox` itself, so Chromium's sandbox is off there. The `.deb` sets the sandbox up when it is installed.

## Test

```
npm run check                       # TypeScript
npm test                            # vitest: main process and views
npm test -- --project renderer      # only the views
npm run build && npm run test:e2e   # Playwright starts the built app
```

The tests use a fake `bfc` in Node.js (`test/fakebfc.mjs`). `src/main/clones.test.ts` and `e2e/` build the real `bfc` and a fake Claude Code of this repository, so they need Go and git. No test uses the network, your home directory or your Claude Code.

## Layout

- `src/shared`: `types.ts` and `api.ts` have the calls and events between the window and the main process, under the names of the Go service; `update.ts` has those of the update, which the Wails app has not (`window.updates`). `decode.ts` turns what `bfc` prints into these types and fills the fields that an older `bfc` does not print.
- `src/main`: the main process. `bfc.ts` runs, streams and stops `bfc`; every call to `bfc` goes through it. `update.ts` updates an installed app with `electron-updater` on Windows and Linux: it checks at the start and every 4 hours and downloads only on a click. From the source there is no update. `service.ts` has the calls and the sync loop, `work.ts` the work for the Tasks pane, `firstmate.ts` the queue of `bfc firstmate` calls, `turns.ts` the turns of Claude on Questions. `ipc.ts` checks who calls and with what. `window.ts` and `assets.ts` hold the rules of the window.
- `src/preload`: gives the window the typed calls and events, and nothing else.
- `src/renderer/src`: the window. `lib/app.ts` has its state and what changes it, `views/` the React views, `components/ui` the components of shadcn/ui (add one with `npx shadcn add`, then import `cn` from `@/lib/utils`).

## Rules of the window

It shows text that other people wrote, so it is not trusted: `contextIsolation` and `sandbox` are on, `nodeIntegration` is off, and it loads only its own files, through the scheme `bfc-app:` under a content security policy without inline code. It never navigates and opens no window. Links open in the system browser, and only `http`, `https` and `mailto`. A view must not need an inline script, an inline `<style>` or a request; `npm run dev` runs without the policy, so check with the built app.

An error of a call is a value (`{ok: false, error}`), because Electron puts its own words before the text of one that is thrown in a handler.

## Files

In the user config directory (`%AppData%`, `~/Library/Application Support`, `$XDG_CONFIG_HOME` or `~/.config`):

- `BeforeCode/settings.json`: the repository chosen last and whether the Tasks pane is hidden. The Wails app uses the same file.
- `BeforeCode/chromium/`: what Chromium keeps for itself.
- `BeforeCode/old-app-offered`: written when the app has offered to remove the Wails app.
- `bfc/desktop.json`: every `bfc` a Desktop app has used, for `bfc doctor`.

## Closing

Closing the window ends the app on every system. It stops a running turn of Claude and of the First mate and drops the messages that wait; a runner that the First mate started goes on (ADR 0037). The window disappears at once, and the process ends when the calls of `bfc` that still run have ended: on Windows Node.js would end them with itself, in the middle of a write. Elsewhere than on Windows a turn is interrupted and has 10 seconds to end.

## Checklist for a manual run

For Windows and Linux, on a clone with a remote, a draft of yours and a plan of someone else in review. Write the result as a comment on the pull request.

Start and settings

- [ ] Choose a repository in the Wails app, hide its Tasks pane and close it. Start this app with `npm run build && npm start`: it opens that repository with the pane hidden.
- [ ] The header shows the version of `bfc`. Without a `bfc` on `PATH` it says where it looked and links the README.
- [ ] **Open repository…** opens the folder dialog of the system. Cancel changes nothing; a folder that is no clone shows `bfc`'s text without "Error:".
- [ ] On Windows no console window flashes, not at the start and not while the app syncs for a minute.

Inbox and First mate

- [ ] The Inbox shows the same items as the Wails app and the TUI.
- [ ] A message to the First mate shows at once, then "First mate is working…", then the reply. Shift+Enter breaks the line.
- [ ] A second message sent during a turn waits and goes next. **Stop** ends the running turn only.
- [ ] The Conversation tab lists the turns, with what the First mate did in a fold.
- [ ] A Question with options is answered with one click, a Grill Question can be skipped, and the next Grill round starts by itself.

Plan

- [ ] A plan opens with a click and with Enter, and Back returns to the tab it came from.
- [ ] The outline follows the scrolling and scrolls on a click. Plan document and Intent switch.
- [ ] A link in the plan opens in the system browser.
- [ ] "Comment on this" on a heading or criterion, a reply and an "Ask" to a colleague show in the TUI, and in the colleague's clone after a sync.
- [ ] Select text in the document, press **Ask Claude** and ask: the lines stream, Stop stops, and the reply shows in the Thread.
- [ ] Submit your draft and approve the other plan with a note. A refusal shows `bfc`'s text in the box.

Tasks pane

- [ ] It shows the groups of `bfc work`, follows a claim made in a terminal within 10 seconds, and Copy puts the command on the clipboard.
- [ ] In a window narrower than 1400 pixels with a plan open it is a rail, opens over the plan and closes with Escape.

Closing and looks

- [ ] Let the First mate start a runner, send another message and close the window during the turn. `bfc run status` still shows the runner, and `bfc firstmate log` has no turn for a message that waited.
- [ ] Turn the network off: the sync fails with its reason, and reading and commenting still work. Turned on again, the next sync sends the comment.
- [ ] Light and dark follow the system, and nothing is cut off at 100 % and 150 % scaling.
