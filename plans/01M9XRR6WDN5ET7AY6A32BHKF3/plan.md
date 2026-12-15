## Context

The Desktop app reloads its list and the open plan when `bfc sync` pulls something new (`SyncResult.Changed`, `desktop/internal/service/sync.go`) and after its own writes (`reload()` in `App.svelte`). A write by another process to the local Plans ref, such as an agent running `bfc claim`, `bfc handoff`, `bfc ask` or `bfc check record` in a terminal of the same clone, changes nothing a pull reports, so the app stays on the old state.

The TUI notices such writes with a Watcher (`tuiWatcher` in `cmd/bfc/tui.go`, `watchState` in `internal/tui/app.go`): every `tui.DefaultWatchInterval` (2 s) it reads the tip of the local Plans ref with `store.Tip`, one read at a time, and reloads its screens when the tip moved; a missing Plans ref is the tip "".

ADR 0027 decision 4: the Desktop app reads plans only by running `bfc … --json`, never `git` on the ref or `internal/store`; what it needs is added to the CLI first. No command prints the tip today.

Assumed, not yet grilled: the command is `bfc tip`, it reads only the local ref (no network, no SQLite cache), and the app watches only while its window is focused; watching in the background belongs to plan bfc-x2yd.

## Approach

- CLI: a new command `bfc tip [--json]` prints the commit the local Plans ref points to, or an empty line without a Plans ref; with `--json`, `{"tip": "<commit>"}` with `""` without one. It opens the store the way `tuiWatcher` does (`openStore`, `store.Tip`, `store.ErrNotInitialised` as `""`), so it starts no index rebuild and no git process besides the one read. Its help says it is for clients that watch the ref.
- Desktop service: a watch loop next to the sync loop. `OpenRepository` starts it; every `WatchInterval` (2 s, like the TUI) while the window is focused and the repository is the open one, it runs `bfc tip --json`. The first read only records the tip. A read whose tip differs from the recorded one records it and emits a new event `"plans"` to the window, `{repository, tip}`. One read runs at a time; a tick during a read is skipped. A failing read is ignored and tried again on the next tick.
- Frontend: `App.svelte` calls `reload()` on `"plans"` for the open repository, as it does on a sync that brought changes.
- `main.go` registers the event.

## Affected areas

- A new `cmd/bfc/tip.go` registered in `cmd/bfc/root.go`, with tests in `cmd/bfc`; `docs/design.md` lists the command.
- `desktop/internal/service`: a new `watch.go` with tests; `desktop/internal/bfccli/testdata/fakebfc` answers `tip --json`; `desktop/main.go` registers the event.
- `desktop/frontend/src/App.svelte`.
- `desktop/README.md`.

## Out of scope

- Watching while the window is not focused, and notifications (plan bfc-x2yd).
- Any change to the TUI's Watcher or to `bfc sync`.
- Reading the ref from the Desktop app with `git` directly.

## Tasks

- T-1: Add `bfc tip [--json]`, reading only the local Plans ref, with tests for a clone with plans, one without a Plans ref and the JSON shape, and document it in `docs/design.md`.
- T-2: Add the watch loop to the Desktop service (2 s, focused only, one read at a time, `"plans"` event when the tip moved) with tests against the fake bfc and a real clone where a second process writes, and register the event in `main.go`.
- T-3: Reload the Inbox or list and the open plan on `"plans"` in `App.svelte`, and describe the watching in `desktop/README.md`.

## Acceptance criteria

- AC-1: `bfc tip --json` prints `{"tip": "<commit>"}` with the commit the local Plans ref points to, and `{"tip": ""}` in a repository without a Plans ref; it uses no network.
- AC-2: With the Desktop app open and focused on a plan, `bfc comment <id> -m x` run in a terminal of the same clone shows the comment in the app within 5 seconds, without a sync and without a click.
- AC-3: While the tip does not move, the app reloads nothing on the watch timer.
- AC-4: While the window is not focused, the app runs no `bfc tip`.
- AC-5: No code of the Desktop app runs `git` on the Plans ref or imports `internal/store`; the tip comes from `bfc tip --json`.
- AC-6: Opening another repository stops the watch of the one before.
