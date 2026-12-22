# BeforeCode Desktop app

The Desktop app reviews plans of a BeforeCode repository (ADR 0027). It opens a clone on the Inbox, with Ready for you, Your work (Done, Now and Next), Ready for an agent and Paused, and a Working alone footer when appropriate. Every item comes from `bfc inbox --json`; clicking it or pressing Enter opens its plan. The Inbox offers no claim or acknowledge. The Inbox and Plans tabs switch to the existing plan list and back; a plan returns to the tab it opened from. Both lists reload after a sync that brings changes and after the app writes.

It lists plans, shows a plan's Intent and Plan document with an outline, its Discussion (comments, replies, Questions), asks Claude Code about a part of the plan, lets the author submit a draft for review, and approves a plan with an optional note: submit and approve are the only Gates it offers (ADR 0033); withdraw, close and done stay in the TUI and the CLI. It syncs the plans ref with `bfc sync` every 15 s while the window is focused. It reaches plans only by running `bfc … --json`: it runs the `bfc` next to its executable (on macOS also the one beside `bfc-desktop.app`), else the one on `PATH` (ADR 0029).

The Inbox starts with one text box for the First mate (ADR 0044, #264). Enter sends the text with `bfc firstmate -m … --json`; the developer's message shows at once and the reply (the final `reply` event) under it when the turn ends. While it works only a working mark shows, with a Stop button, never its text or tool calls. The Inbox keeps the latest exchange only; the Conversation tab lists `bfc firstmate log --json`, with what the First mate did in a fold. Every call of `bfc firstmate` goes through one queue in the app, one at a time, in order, because `bfc` refuses a second turn in a clone: a message sent during a turn waits and goes next, and Stop ends the running turn only. The app runs `bfc firstmate wake --json` through the same queue when a repository opens, after each sync that brings changes and after its own writes (a reply, a skip, Submit, Approve); at most one wake waits at a time, and `{"woke": false}` shows nothing. A turn has no time limit. Closing the window interrupts a running turn and drops the messages still waiting (they are not in the log); a runner the First mate started keeps going (ADR 0037). What waits on the developer, a Question, a draft to submit or a plan to approve, is an Inbox item, decided there (#265). A Question addressed to the developer shows its options as choices, the recommended one marked and none picked; one click records the option with `bfc reply --verbatim`, and a field takes an answer of their own. Skip (`bfc reply --skip`) shows only on a Grill Question. A draft whose Grill is finished and whose `plan.md` is valid (`submits` of `bfc inbox --json`) shows Submit, or under Self-approval one Approve, which submits it too (`approve` in `submits`, ADR 0049); a draft submitted from its item offers Approve next. One click, with no note. The plan view shows an Approval that an agent carried out with the words that asked for it. Submit and Approve run `bfc submit` and `bfc approve` from the app when the developer presses them; the First mate never does.

The **Tasks pane** at the right edge shows the work of all plans beside every view, also beside an open plan (#294). It reads `bfc work --json`, which decides the Plan phase of each plan: what goes on, whom it waits for and which command takes it on. The groups, empty ones left out, are Waits for you, Working (a session works on a Task, the Change review runs or the pull request is being opened), Queued (the runner takes it up next), Waits for others, Backlog (drafts, plans in review and approved plans nobody has started) and Done of the last 7 days; Backlog and Done are folded at the start. A plan shows its completed Tasks of all, the phase's message and its command with Copy; its Tasks, and the Change review and pull request under them, are unfolded in Working, and a click on the count folds or unfolds them. A click on a plan opens it. The pane runs no command that writes to a plan or starts a run. Hide leaves a narrow rail with the number of plans that wait for you and of those worked on, and a click on it opens the pane; the choice is kept in `settings.json`. In a window narrower than 1400 pixels with a plan open, the pane starts as the rail, opens over the content and closes with Escape, and the kept choice stays. A failure, such as a `bfc` too old for `bfc work`, shows in the pane only.

The pane follows the clone without a click. While the window is focused and a repository is open, a loop beside the sync loop runs `bfc work --json --local` every 5 seconds, which reads only the clone and starts no `gh`. When the answer differs from the last one, a claim, a Handoff or the end of a run for example, the app runs `bfc work --json` and sends the result to the window as the `work` event. It also runs the full command when the repository opens, after a sync that brings changes, after the app's own writes, and once a minute while a plan waits for its merge, because a merge on GitHub changes nothing in the clone. The loop runs while the pane is hidden too: the rail shows numbers.

It is a Wails v3 app with a Svelte + TypeScript frontend, a Go module of its own, built into its own binary `bfc-desktop`. The `bfc` binary does not depend on it.

## Download and install

Each release has a Desktop download with the `bfc` of the same release beside the app:

| OS | Asset | Contents |
| --- | --- | --- |
| Windows (amd64) | `bfc-desktop_<version>_windows_amd64.zip` | `bfc-desktop.exe`, `bfc.exe` |
| macOS (arm64) | `bfc-desktop_<version>_darwin_arm64.zip` | `bfc-desktop.app`, `bfc` |
| Linux (amd64) | `bfc-desktop_<version>_linux_amd64.tar.gz` | `bfc-desktop`, `bfc` |

each with `LICENSE` and `README.md`, and checked by `checksums-desktop.txt`. Unpack it anywhere and start `bfc-desktop`: it uses the `bfc` beside it, so nothing else needs installing. Other platforms have no download; build the app from `desktop/` as below.

To install it next to the `bfc` in your terminal, so both stay at one version:

- `curl -fsSL https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.sh | BFC_DESKTOP=1 sh` (or `install.sh --desktop`), on Windows `$env:BFC_DESKTOP = '1'` before `irm https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.ps1 | iex`;
- or, with `bfc` installed already, `bfc update --desktop`.

From then on `bfc update` updates `bfc` and the app together; restart the app after an update. `bfc doctor` warns when a Desktop app you started uses a `bfc` of another version.

The app is not signed. The scripts and `bfc update` clear the first-start block for you; for a download from the browser:

- **macOS**: Gatekeeper refuses an app from an unidentified developer. Control-click `bfc-desktop.app`, choose **Open** and confirm, or run `xattr -dr com.apple.quarantine bfc-desktop.app`.
- **Windows**: SmartScreen may say it protected your PC. Choose **More info**, then **Run anyway**.
- **Linux**: the app needs GTK 4 and WebKitGTK 6.0, on Debian and Ubuntu `sudo apt install libgtk-4-1 libwebkitgtk-6.0-4`, on Fedora `sudo dnf install gtk4 webkitgtk6.0`.

## Prerequisites

- Go 1.27 or newer and Node.js 24 with npm.
- The Wails v3 CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`. `wails3 doctor` lists what else your system needs.
- Linux: a C compiler, `pkg-config`, GTK 4 and WebKitGTK 6.0, on Debian and Ubuntu `sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.
- macOS: the Xcode command line tools (`xcode-select --install`).
- Windows: the WebView2 runtime, which Windows 10 and 11 already have.

## Run in development mode

```
cd desktop
wails3 dev
```

The window reloads when the frontend or the Go code changes.

## Build

```
cd desktop
wails3 build
```

The binary is `desktop/bin/bfc-desktop` (`bfc-desktop.exe` on Windows, `bfc-desktop.app` is made by `wails3 package` on macOS). Start it, choose **Open repository…** and pick a clone; the app reopens it on the next start. It keeps that choice, and whether the Tasks pane is hidden, in `settings.json` in the `BeforeCode` folder of the user config directory.

## Test

```
cd desktop
go vet ./...
go test ./...                       # against a fake bfc, no network, no plans ref
golangci-lint run --config ../.golangci.yml ./...
cd frontend
npm ci
npm run check                       # svelte-check
npm test                            # vitest
```

## Layout

- `main.go`: the window and the service.
- `internal/bfccli`: finds `bfc`, runs it in a directory and decodes `--json`; every call to `bfc` goes through it. It also records the `bfc` in use in `bfc/desktop.json` of the user config directory, for `bfc doctor`. `testdata/fakebfc` is the fake `bfc` of the tests.
- `build/release/pack.sh`: packs a release's Desktop download with the `bfc` of the same tag (run by `.github/workflows/release.yml`).
- `internal/service`: the Wails service the frontend calls. `firstmate.go` is the queue of `bfc firstmate` calls and the `firstmate` event the window follows. `work.go` reads the work for the Tasks pane and holds the loop that keeps it current.
- `frontend/`: the Svelte views; `frontend/bindings` is generated by `wails3 generate bindings -ts -i` (the build does it).
