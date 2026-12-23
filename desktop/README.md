# BeforeCode Desktop app

The Desktop app reviews plans of a BeforeCode repository (ADR 0027). It opens a clone on the Inbox, with Ready for you, Your work (Done, Now and Next), Ready for an agent and Paused, and a Working alone footer when appropriate. Every item comes from `bfc inbox --json`; clicking it or pressing Enter opens its plan. The Inbox offers no claim or acknowledge. The Inbox and Plans tabs switch to the existing plan list and back; a plan returns to the tab it opened from. Both lists reload after a sync that brings changes and after the app writes.

It lists plans, shows a plan's Intent and Plan document with an outline, its Discussion (comments, replies, Questions), asks Claude Code about a part of the plan, lets the author submit a draft for review, and approves a plan with an optional note: submit and approve are the only Gates it offers (ADR 0033); withdraw, close and done stay in the TUI and the CLI. It syncs the plans ref with `bfc sync` every 15 s while the window is focused. It reaches plans only by running `bfc … --json` (ADR 0027).

The Inbox starts with one text box for the First mate (ADR 0044, #264). Enter sends the text with `bfc firstmate -m … --json`; the developer's message shows at once and the reply (the final `reply` event) under it when the turn ends. While it works only a working mark shows, with a Stop button, never its text or tool calls. The Inbox keeps the latest exchange only; the Conversation tab lists `bfc firstmate log --json`, with what the First mate did in a fold. Every call of `bfc firstmate` goes through one queue in the app, one at a time, in order, because `bfc` refuses a second turn in a clone: a message sent during a turn waits and goes next, and Stop ends the running turn only. The app runs `bfc firstmate wake --json` through the same queue when a repository opens, after each sync that brings changes and after its own writes (a reply, a skip, Submit, Approve); at most one wake waits at a time, and `{"woke": false}` shows nothing. A turn has no time limit. Closing the window interrupts a running turn and drops the messages still waiting (they are not in the log); a runner the First mate started keeps going (ADR 0037). What waits on the developer, a Question, a draft to submit or a plan to approve, is an Inbox item, decided there (#265). A Question addressed to the developer shows its options as choices, the recommended one marked and none picked; one click records the option with `bfc reply --verbatim`, and a field takes an answer of their own. Skip (`bfc reply --skip`) shows only on a Grill Question. A draft whose Grill is finished and whose `plan.md` is valid (`submits` of `bfc inbox --json`) shows Submit, or under Self-approval one Approve, which submits it too (`approve` in `submits`, ADR 0049); a draft submitted from its item offers Approve next. One click, with no note. The plan view shows an Approval that an agent carried out with the words that asked for it. Submit and Approve run `bfc submit` and `bfc approve` from the app when the developer presses them; the First mate never does.

The **Tasks pane** at the right edge shows the work of all plans beside every view, also beside an open plan (#294). It reads `bfc work --json`, which decides the Plan phase of each plan: what goes on, whom it waits for and which command takes it on. The groups, empty ones left out, are Waits for you, Working (a session works on a Task, the Change review runs or the pull request is being opened), Queued (the runner takes it up next), Waits for others, Backlog (drafts, plans in review and approved plans nobody has started) and Done of the last 7 days; Backlog and Done are folded at the start. A plan shows its completed Tasks of all, the phase's message and its command with Copy; its Tasks, and the Change review and pull request under them, are unfolded in Working, and a click on the count folds or unfolds them. A click on a plan opens it. The pane runs no command that writes to a plan or starts a run. Hide leaves a narrow rail with the number of plans that wait for you and of those worked on, and a click on it opens the pane; the choice is kept in `settings.json`. In a window narrower than 1400 pixels with a plan open, the pane starts as the rail, opens over the content and closes with Escape, and the kept choice stays. A failure, such as a `bfc` too old for `bfc work`, shows in the pane only.

The pane follows the clone without a click. While the window is focused and a repository is open, a loop beside the sync loop runs `bfc work --json --local` every 5 seconds, which reads only the clone and starts no `gh`. When the answer differs from the last one, a claim, a Handoff or the end of a run for example, the app runs `bfc work --json` and sends the result to the window as the `work` event. It also runs the full command when the repository opens, after a sync that brings changes, after the app's own writes, and once a minute while a plan waits for its merge, because a merge on GitHub changes nothing in the clone. The loop runs while the pane is hidden too: the rail shows numbers.

It is an Electron app with React and TypeScript (ADR 0052), an npm package in this directory. The `bfc` binary does not depend on it.

## Download and install

Download it from the [latest release](https://github.com/admSla99/BeforeCode/releases/latest) (ADR 0053):

| OS | Asset |
| --- | --- |
| Windows (x64) | `BeforeCode-<version>-windows-x64.exe`, an installer for one user that needs no administrator |
| Linux (x64) | `BeforeCode-linux-x86_64.AppImage`, or `BeforeCode-<version>-linux-amd64.deb` |

There is no macOS download, and none for arm64. The app installs the `bfc` of its release where the install scripts put it, so nothing else needs installing; see [The shared `bfc`](#the-shared-bfc). A new release shows a button in the app: one click downloads it and restarts the app. The `.deb` and the installer are not signed, so **Windows** SmartScreen may say it protected your PC: choose **More info**, then **Run anyway**.

`BFC_DESKTOP=1`, `install.sh --desktop` and `bfc update --desktop` install or update `bfc` as without them and name the release page.

## The shared `bfc`

An installed app brings the `bfc` of its release in its resources, and never runs it from there (`src/main/shared.ts`). At its start:

- It looks for `bfc` on `PATH`, then in the directory of the install scripts (`%LOCALAPPDATA%\Programs\bfc`, else `~/.local/bin`).
- With none it installs its own there. On Windows it adds the directory to the user `Path`, and tries again at the next start when that failed; elsewhere it says how, as `install.sh` does.
- An older release is replaced as `bfc update` does it. A newer one and a `dev` build are left alone.
- When the old Desktop app of an earlier release (`bfc-desktop.exe`, or `bfc-desktop` on Linux) lies beside that `bfc`, it offers once to remove that file.

`bfc doctor` warns when a Desktop app you started uses a `bfc` of another version.

Run from the source, the app takes the `bfc` next to its executable (on macOS also the one beside the `.app`), else the one on `PATH`. On Windows only a `bfc.exe` counts on `PATH`, because Node.js cannot start a `.cmd` without a shell.

## Run

Needs Node.js 24.15 or newer with npm, and a `bfc` on `PATH`.

```
cd desktop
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
cd desktop
go build -C .. -ldflags "-X main.version=v0.0.0" -o desktop/build/bfc/bfc ./cmd/bfc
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

- `src/shared`: `types.ts` and `api.ts` have the calls and events between the window and the main process; `update.ts` has those of the update (`window.updates`). `decode.ts` turns what `bfc` prints into these types and fills the fields that an older `bfc` does not print.
- `src/main`: the main process. `bfc.ts` runs, streams and stops `bfc`; every call to `bfc` goes through it. `update.ts` updates an installed app with `electron-updater` on Windows and Linux: it checks at the start and every 4 hours and downloads only on a click. From the source there is no update. `service.ts` has the calls and the sync loop, `work.ts` the work for the Tasks pane, `firstmate.ts` the queue of `bfc firstmate` calls, `turns.ts` the turns of Claude on Questions. `ipc.ts` checks who calls and with what. `window.ts` and `assets.ts` hold the rules of the window.
- `src/preload`: gives the window the typed calls and events, and nothing else.
- `src/renderer/src`: the window. `lib/app.ts` has its state and what changes it, `views/` the React views, `components/ui` the components of shadcn/ui (add one with `npx shadcn add`, then import `cn` from `@/lib/utils`).

## Rules of the window

It shows text that other people wrote, so it is not trusted: `contextIsolation` and `sandbox` are on, `nodeIntegration` is off, and it loads only its own files, through the scheme `bfc-app:` under a content security policy without inline code. It never navigates and opens no window. Links open in the system browser, and only `http`, `https` and `mailto`. A view must not need an inline script, an inline `<style>` or a request; `npm run dev` runs without the policy, so check with the built app.

An error of a call is a value (`{ok: false, error}`), because Electron puts its own words before the text of one that is thrown in a handler.

## Files

In the user config directory (`%AppData%`, `~/Library/Application Support`, `$XDG_CONFIG_HOME` or `~/.config`):

- `BeforeCode/settings.json`: the repository chosen last and whether the Tasks pane is hidden.
- `BeforeCode/chromium/`: what Chromium keeps for itself.
- `BeforeCode/old-app-offered`: written when the app has offered to remove the old Desktop app.
- `bfc/desktop.json`: every `bfc` a Desktop app has used, for `bfc doctor`.

## Closing

Closing the window ends the app on every system. It stops a running turn of Claude and of the First mate and drops the messages that wait; a runner that the First mate started goes on (ADR 0037). The window disappears at once, and the process ends when the calls of `bfc` that still run have ended: on Windows Node.js would end them with itself, in the middle of a write. Elsewhere than on Windows a turn is interrupted and has 10 seconds to end.

## Checklist for a manual run

For Windows and Linux, on a clone with a remote, a draft of yours and a plan of someone else in review. Write the result as a comment on the pull request.

Start and settings

- [ ] Choose a repository, hide the Tasks pane and close the app. Start it again: it opens that repository with the pane hidden.
- [ ] The header shows the version of `bfc`. Without a `bfc` on `PATH` it says where it looked and links the README.
- [ ] **Open repository…** opens the folder dialog of the system. Cancel changes nothing; a folder that is no clone shows `bfc`'s text without "Error:".
- [ ] On Windows no console window flashes, not at the start and not while the app syncs for a minute.

Inbox and First mate

- [ ] The Inbox shows the same items as the TUI.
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
