# BeforeCode Desktop app

In the Desktop app the developer talks to the First mate and decides what waits on them, and a reviewer reviews plans (ADR 0027, 0044, 0054). It reaches plans only by running `bfc … --json`.

**The list of plans** is at the left, each plan once, under the first group that fits:

| Group | When |
| --- | --- |
| Done | it is `done`, for 7 days |
| Waits for you | `bfc inbox --json` has a Question, Finding, review, submit, merge or Blocked Task of it, or its Plan phase waits on you, except at the limit of the Claude subscription, which is one card for all plans |
| Working | a session works on it, only stuck crewmates are left, its Change review runs, the runner takes it up next, or its crewmates wait for room or at the limit ("Queued") |
| Waits for others | its Plan phase waits on somebody else, or it is in review |
| Drafts | it is a draft that waits for nothing of yours |

A row has the title and at most one word: the number of open Questions to you, the completed Tasks of all, or "Queued". "First mate" above them has the number of cards in the conversation. **Find a plan** finds every plan that is not closed by a part of its title or Short ID: Enter opens the first, Escape ends the search. Without `bfc work` (an old `bfc`) the list says so and groups the plans of `bfc list` as well as it can.

**The conversation** is the start screen: the turns of `bfc firstmate log --json`, each with its time and what the First mate did in a fold, then the messages that run or wait, then a card for each thing that is decided there. It opens at its end with the last 50 turns; a click shows earlier ones. The cards:

- A Question addressed to you, the oldest first: one click on an option records it with `bfc reply --verbatim`, the recommended one is marked and none picked, and a field takes an answer of your own, word for word. Skip (`bfc reply --skip`) shows on a Grill Question only. A refusal of `bfc` stays on the card with what you typed. The others are one click away.
- A pull request that waits for your merge opens on GitHub; the address comes from the remote `origin`.
- The limit of the Claude subscription, while work waits at it for your Resume: one card, however many crewmates and plans wait, and none with auto resume.
- A Finding of a plan check leads to its plan. It is accepted in the TUI (`K`).

**The crewmates** (#322, ADR 0055) show above the text box while one works in this clone: how many, and for each plan a line that starts at the First mate and branches along the `after:` lines of the Tasks. Each Task has its text and state once, and one at work its last step in plain words ("Runs git log", "Edits run.go"). A crewmate that said nothing for 20 minutes is marked with since when; nothing stops it. Only one that waits for you has the color: for your answer, or stopped. The panel folds to one line, is folded beside an open plan, and scrolls when it is higher than 260 pixels. When a crewmate ends, a mark goes back along the line. A click or Enter opens its **session** at the right: the Task, the state, the model, how long it runs, the last report, and below them the texts and tool calls, each call in one line with its whole input on a click. While it is open the app asks `bfc crew log` every 2 seconds for what is new; the view stays at the end unless you scrolled up. Escape closes it. The session of a Task that ended opens the same way. A `bfc` that does not know `crew` shows no panel and no error.

At the foot of a session you **say something to the crewmate** (#324, ADR 0057): Enter sends the text exactly as typed, Shift+Enter breaks the line. The words show at once as "not read yet" and change when the crewmate read them, with "You" or "First mate" above them; it reads them when the command it runs ends. Words that `bfc` refuses come back into the box with the reason. They say how to do the Task and never change what was approved. A crewmate that is done or waits for the answer to its question has a sentence instead of the box. **Stop** at the top ends its turn and the command it runs and keeps its Task, session and work; it goes on when you say something to it. The panel stays while one is stopped, and a plan that has nothing else left is under "Waits for you". A crewmate that cannot go on "Waits for the First mate" (#325, ADR 0058), in the panel and in its session: its Task, session and work are kept, the panel stays, and the box takes your words for it, which start it again. It has no color, because it does not wait for you; when the First mate does not help, its Task is Blocked and waits for you like every other. With a `bfc` that does not know `crew steer` a session has neither the box nor Stop.

**A question** (#326, ADR 0060) has a line of its own under the plans, without the branching line: what the crewmate finds out, and its state or last step. The panel stays while one is open. Its session begins with your words and its newest report whole, for an answer with how sure it is, the evidence and what was not checked; links open in the browser. The text box asks it further, also after an answer. While it works there is Stop; afterwards **Close crewmate** removes its worktree and keeps its reports, which `bfc crew show` prints. An answered one without activity for 7 days closes with a sync. The First mate starts one when you ask for something that needs a longer look, and tells you the answer; the app itself starts none.

**The cost limit** of a crewmate, of a Task or a question, is `crewmate.max_cost` (`bfc config set crewmate.max_cost 5`; the field in Settings is #313). Its session shows what it cost. One that used it up has the color of what waits for you, says what it cost, and has one button that names the amount and allows the limit once more. It takes no words before that. A `bfc` that knows neither shows nothing of it and no error.

**Queued** (#323, ADR 0061) is a crewmate that waits, for room on this computer or at the limit of the Claude subscription. It has its reason in the panel and in its session, and no color: the first starts by itself, and the second is one item for all. While work waits at the limit, a line at the foot of the panel, also when it is folded, says so, with the reset in the time of this computer when it is known and what comes next. **Resume** beside it, and on the card in the conversation, runs `bfc crew resume` and starts everything that waited. The switch **Auto resume** sets the personal key `crewmate.auto_resume` of this clone; with it the work goes on by itself and the card is gone. The switch shows only while work waits at the limit; elsewhere it is `bfc config set crewmate.auto_resume on` (Settings is #313). When the credits are used up or a spending cap is reached, a crewmate is stopped instead and has the color; your words start it again. The limit and a spending cap wake nobody. A `bfc` that knows none of this shows nothing of it and no error.

**The text box** to the First mate is at the bottom of every page. Enter sends the text with `bfc firstmate -m … --json`, exactly as typed, because `bfc` keeps it as your words (ADR 0049); Shift+Enter breaks the line. The message shows at once in the conversation and the reply when the turn ends. While a turn runs, a line says so and Stop takes the place of Send. Every call of `bfc firstmate` goes through one queue in the app, one at a time, in order, because `bfc` refuses a second turn in a clone: a message sent during a turn waits and goes next, and Stop ends the running turn only. The app runs `bfc firstmate wake --json` through the same queue when a repository opens, after each sync that brings changes and after its own writes (a reply, an answer, a skip, Submit, Approve); at most one wake waits at a time, and `{"woke": false}` shows nothing. It also wakes the First mate when a crewmate got stuck or needs a decision, or when the runner finished a plan, or when a question was answered or its crewmate got stuck, once for each: a turn that fails is not tried again for the same report. What was there when the repository opened is in the wake of the opening, except a report whose session still ran then: it gets a wake of its own once the crewmate came to rest. A crewmate that is done wakes nobody. A turn has no time limit.

**The page of a plan** shows its state, author, approvals, labels and Short ID to copy; the Plan phase in one line with its command and Copy; its Tasks, the Change review and the pull request with their state, holder and since when, and what the last Handoff of a Paused Task says; the Plan document or the Intent with an outline; and the Discussion (comments, replies, Questions). Claude Code answers a question about a part of the plan or the selected text; in the document Shift and the arrow keys select, and Enter asks. Submit and approve, with an optional note, are the only Gates the app offers (ADR 0033); under Self-approval Approve submits your draft too. Withdraw, close and done stay in the TUI and the CLI, and the app offers no claim and no acknowledge.

**The menu under the repository's name** opens one of the last 5 repositories or another folder, and has the version of `bfc`, the last sync with Sync now, and "Working alone" when nobody else has an active plan. When a sync fails, "Not synced" shows beside the name, with the reason in the menu; reading, answering and commenting go on. The offer of an update of the app is under the list.

The app syncs the plans ref with `bfc sync` every 15 s while the window is focused, and follows the clone without a click: a loop beside the sync loop runs `bfc work --json --local` every 5 seconds, which reads only the clone and starts no `gh`. When the answer differs from the last one, a claim, a Handoff or the end of a run for example, the app runs `bfc work --json` and sends the result to the window as the `work` event. It also runs the full command when the repository opens, after a sync that brings changes, after the app's own writes, and once a minute while a plan waits for its merge, because a merge on GitHub changes nothing in the clone. Beside it, every 5 seconds, `bfc crew status --json` runs, and the `crew` event tells the window when its answer changed. This look alone goes on without the focus, so that a report wakes the First mate while you work elsewhere: every 15 seconds while a crewmate works, is stuck or is Queued and starts by itself, or the runner is at the steps after the last Task of a plan, and else once a minute, because a runner may have started elsewhere.

**The look** (#330) is ink, greys and hairlines, in light and dark after the system. One color, `--warning` in `style.css`, means that something waits for the developer or failed, always with words. A view names the tokens of `style.css` and no color of its own; `look.test.ts` checks that and a contrast of 4.5:1. With reduced motion nothing moves. The window works from 900 pixels of width.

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

The `overrides` in `package.json` give `electron-builder` and `electron-updater` the fixed versions of `tar`, `minimatch` and `semver`, which the ranges they declare do not reach (#346). Each names the range it replaces, so packages that need `minimatch` 3 or 5 keep it. Remove an override when `npm audit` stays clean without it.

## Test

```
npm run check                       # TypeScript
npm test                            # vitest: main process and views
npm test -- --project renderer      # only the views
npm run build && npm run test:e2e   # Playwright starts the built app
```

The tests use a fake `bfc` in Node.js (`test/fakebfc.mjs`). `src/main/clones.test.ts` and `e2e/` build the real `bfc` and a fake Claude Code of this repository, so they need Go and git. No test uses the network, your home directory or your Claude Code.

### How long a plan takes to open

On Windows, after `npm ci`:

```
node scripts/measure-open.mjs       # --runs 5 --settle 5000 --tip <commit> --plan <Short ID>
```

It builds the `bfc` and the app of this checkout and times the click in the left bar and, with `scripts/measure-tui`, Enter in the TUI's plan list, until the text of the plan shows. Each run is a first open in a new process. It measures the largest plan and the largest one `in-progress`, by the bytes of their files; `--plan` names others, and `--tip` sets the Plans ref of an earlier measurement, to compare the same data. It works in a throwaway clone that syncs nothing, under a git author that wrote no plan, with a `claude` that does nothing. Unlike the tests it uses the network: `gh` reads the pull requests of a plan `in-progress`. The left bar lists a done plan for 7 days, so the app cannot open an older one this way.

## Layout

- `src/shared`: `types.ts` and `api.ts` have the calls and events between the window and the main process; `update.ts` has those of the update (`window.updates`). `decode.ts` turns what `bfc` prints into these types and fills the fields that an older `bfc` does not print.
- `src/main`: the main process. `bfc.ts` runs, streams and stops `bfc`; every call to `bfc` goes through it. `update.ts` updates an installed app with `electron-updater` on Windows and Linux: it checks at the start and every 4 hours and downloads only on a click. From the source there is no update. `service.ts` has the calls and the sync loop, `work.ts` the work of all plans, `crew.ts` the crewmates, `remote.ts` the address of the repository on GitHub, `firstmate.ts` the queue of `bfc firstmate` calls, `turns.ts` the turns of Claude on Questions. `ipc.ts` checks who calls and with what. `window.ts` and `assets.ts` hold the rules of the window.
- `src/preload`: gives the window the typed calls and events, and nothing else.
- `src/renderer/src`: the window. `lib/app.ts` has its state and what changes it, `lib/plans.ts` the groups and the search of the list, `lib/conversation.ts` the conversation, `lib/crew.ts` what the panel of the crewmates says, `lib/crewline.ts` where each Task and each piece of the line goes, `lib/steps.ts` the plain words of a tool call (these three without React), `views/` the React views, `components/ui` the components of shadcn/ui (add one with `npx shadcn add`, then import `cn` from `@/lib/utils`).

## Rules of the window

It shows text that other people wrote, so it is not trusted: `contextIsolation` and `sandbox` are on, `nodeIntegration` is off, and it loads only its own files, through the scheme `bfc-app:` under a content security policy without inline code. It never navigates and opens no window. Links open in the system browser, and only `http`, `https` and `mailto`. A view must not need an inline script, an inline `<style>` or a request; `npm run dev` runs without the policy, so check with the built app.

An error of a call is a value (`{ok: false, error}`), because Electron puts its own words before the text of one that is thrown in a handler.

## Files

In the user config directory (`%AppData%`, `~/Library/Application Support`, `$XDG_CONFIG_HOME` or `~/.config`):

- `BeforeCode/settings.json`: the repository opened last and the last 5.
- `BeforeCode/chromium/`: what Chromium keeps for itself.
- `BeforeCode/old-app-offered`: written when the app has offered to remove the old Desktop app.
- `bfc/desktop.json`: every `bfc` a Desktop app has used, for `bfc doctor`.

## Closing

Closing the window ends the app on every system. It stops a running turn of Claude and of the First mate and drops the messages that wait; a runner that the First mate started goes on (ADR 0037). The window disappears at once, and the process ends when the calls of `bfc` that still run have ended: on Windows Node.js would end them with itself, in the middle of a write. Elsewhere than on Windows a turn is interrupted and has 10 seconds to end.

## Checklist for a manual run

For Windows and Linux, on a clone with a remote, a draft of yours and a plan of someone else in review. Write the result as a comment on the pull request.

Start and repositories

- [ ] Without a repository, and without a `bfc` on `PATH`, the window says what to do and offers that one action.
- [ ] **Open repository…** opens the folder dialog of the system. Cancel changes nothing; a folder that is no clone shows `bfc`'s text without "Error:".
- [ ] Close the app and start it again: it opens the last repository. The menu under its name opens another of the last 5 with one click. Rename the folder of one: its row says that it is gone, and the open one stays.
- [ ] On Windows no console window flashes, not at the start and not while the app syncs for a minute.

The list and the conversation

- [ ] Each plan is in one group, and what the TUI's Inbox has under "Ready for you" is a card or a plan under "Waits for you".
- [ ] The search finds a plan done long ago by a part of its title and by its Short ID, with the keyboard alone.
- [ ] A message to the First mate shows at once, then "First mate is working…", then the reply, with what it did in a fold. Shift+Enter breaks the line. From a plan's page it leads to the conversation.
- [ ] A second message sent during a turn waits and goes next. **Stop** ends the running turn only.
- [ ] A Question with options is answered with one click, a Grill Question can be skipped, and the next Grill round starts by itself.
- [ ] The card of a pull request to merge opens it in the browser.

Crewmates, with an approved plan whose Tasks can run beside each other

- [ ] Start the runner: within 10 seconds the panel shows each crewmate on its Task with its last step, and its line grows from the First mate. When one ends, a mark goes back along the line, and the Tasks that waited for it start.
- [ ] A click and Enter open a session, which grows by itself. Scroll up: it stays there. A tool call opens to its whole input. Escape closes it and the focus is back on the Task.
- [ ] The session of a completed Task says when it ended and what it reported. After `T-<n>.log` is renamed, it says that the log is gone.
- [ ] Ask the First mate something that needs a command: a crewmate for the question shows under the plans, and when it answers, the First mate tells you the answer and how sure it is. Close it: its line goes, and `bfc crew show` still has the report.
- [ ] Set `crewmate.max_cost` to a small amount: a crewmate stops with the color and what it cost, and one press on the button lets it go on.
- [ ] With more independent Tasks than the computer has room for, some show "Queued for room" and start by themselves when one ends.
- [ ] Say something to a crewmate while it runs a command: the words show at once, are read when the command ends, and the crewmate follows them.
- [ ] Stop one while it runs a command: the command ends within 10 seconds, the panel says who stopped it, and its next words start it again where it was.
- [ ] Stop the runner's process: its crewmates are gone from the panel within 30 seconds, and nothing in the app fails.
- [ ] With an older `bfc` on `PATH`, plans and Tasks show as before, without the panel.

Plan

- [ ] A plan opens with a click and with Enter, and "First mate" or the arrow leads back to the conversation.
- [ ] The Plan phase and the Tasks follow a claim made in a terminal within 10 seconds, and Copy puts the command on the clipboard.
- [ ] The outline follows the scrolling and scrolls on a click. Plan document and Intent switch.
- [ ] A link in the plan opens in the system browser.
- [ ] "Comment on this" on a heading or criterion, a reply and an "Ask" to a colleague show in the TUI, and in the colleague's clone after a sync.
- [ ] Select text in the document, press **Ask Claude** and ask: the lines stream, Stop stops, and the reply shows in the Thread.
- [ ] Submit your draft and approve the other plan with a note. A refusal shows `bfc`'s text in the box.

Closing and looks

- [ ] Let the First mate start a runner, send another message and close the window during the turn. `bfc run status` still shows the runner, and `bfc firstmate log` has no turn for a message that waited.
- [ ] Turn the network off: "Not synced" shows beside the name, the menu has the reason, and reading, answering and commenting still work. Turned on again, the next sync sends the comment.
- [ ] Light and dark follow the system, and nothing is cut off at 100 % and 150 % scaling and in a window 900 pixels wide.
- [ ] Every action works with the keyboard alone, with a visible focus. With reduced motion set in the system nothing moves.
