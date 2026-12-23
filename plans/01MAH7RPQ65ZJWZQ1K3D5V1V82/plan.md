## Context

The app today is a Go module in `desktop/` (Wails v3): `internal/bfccli` runs `bfc`, `internal/service` holds the sync loop, the work loop, the First mate's queue and Claude turns, and `frontend/` is Svelte. About 1,700 lines of Go with 2,250 lines of tests, and about 2,000 lines of Svelte and TypeScript without tests. `desktop/README.md` describes the behaviour.

Kept: ADR 0027 decision 4 (only through `bfc … --json`), the Gates submit and approve (ADR 0033), the First mate (ADR 0044). Changed: ADR 0027 decision 5 (Wails with Svelte). The tracking issue is #316.

Decided by the maintainer: Electron replaces the Wails app; there are never two Desktop apps for users. The code of both is in the repository only from this plan until `bfc-efwv`, because the release needs an app it can install; until then every release has the Wails app alone.

Assumed, not yet grilled: React with Tailwind CSS and shadcn/ui; the bridge is TypeScript in Electron's main process; the new app is built in `desktop/app/`. The Wails app gets only fixes meanwhile.

Where a plain translation goes wrong:

- Go fills a field that an older `bfc` does not print with its zero value, and the views rely on it. In TypeScript it is `undefined`.
- Electron puts "Error invoking remote method" before the text of an error thrown in an IPC handler; the views show `bfc`'s own text.
- On Windows there is no interrupt to send, so stopping a turn kills `bfc`; elsewhere it is interrupted first and killed after 10 s.
- `bfc` needs `windowsHide`, or each call opens a console window.

## Approach

- `desktop/app/` is one npm package built with electron-vite: `src/main`, `src/preload`, `src/renderer`, and `src/shared` with the types of the calls and events.
- Security: `contextIsolation` and `sandbox` on, `nodeIntegration` off, a content security policy, no navigation and no new windows. Links open in the system browser, only `http`, `https` and `mailto`. The preload offers the typed calls and nothing else. The Markdown rules of `markdown.ts` (DOMPurify, raw HTML as text) move over with their tests.
- Main process: `bfc.ts` finds, runs and streams `bfc` with the rules of `bfccli.go` and records it in `bfc/desktop.json`. Each answer passes a decoder that fills missing fields. The services for sync, work, the First mate, turns, the Inbox, Gates and settings keep the names, events and timing of the Go ones. IPC handlers return `{ok, value}` or `{ok, error}`.
- Settings stay in `BeforeCode/settings.json` of the user config directory with the same keys, so the last repository is kept. Chromium's own files go in a folder of their own beside it.
- Renderer: the pure modules (`threads.ts`, `work.ts`, `firstmate.ts`, `claude.ts`, `sync.ts`, `slug.ts`, `markdown.ts`) move with their tests; the views are written in React with the same texts, roles and keys.
- Tests: vitest for main and renderer, with a fake `bfc` that is a Node script; the tests of `clones_test.go` against the real `bfc`; one Playwright test that starts the built app.
- A new ADR records Electron, React and what stays of ADR 0027.

## Affected areas

- New `desktop/app/`; `.github/workflows/ci.yml` and `macos.yml` (build only) get its jobs.
- A new ADR, the status line of ADR 0027, `docs/design.md`, `docs/ci.md`, the settled decision in `AGENTS.md`.
- Nothing in `cmd/` or `internal/`.

## Out of scope

- A new design, new features, installers, updates, signing, the release workflow.
- Changing or removing the Wails app.

## Tasks

- T-1: Set up `desktop/app/` with electron-vite, React, Tailwind CSS and shadcn/ui, the secured window, the shared types of every call and event, the CI jobs, and the ADR.
- T-2: Write `bfc.ts` with finding, running, streaming, stopping, decoding and `desktop.json`, with the fake `bfc`. Tests first, from the cases of the `bfccli` tests.
  after: T-1
- T-3: Write the services and their IPC handlers. Tests first, from the cases of the `service` tests, including those against the real `bfc`.
  after: T-2
- T-4: Move the pure modules with their tests and write the views in React against the shared types. Tests first, from the cases of the Svelte tests.
  after: T-1
- T-5: Connect the views to the services, add the Playwright test, and write `desktop/app/README.md` with a checklist for a manual run.
  after: T-3, T-4

## Acceptance criteria

- AC-1: Every call and event of the Wails service has its counterpart, and the cases of the Go tests in `desktop/internal` pass in vitest, or the pull request names the case and why it does not apply.
- AC-2: The cases of the Svelte tests pass against the React views, with the same texts and roles.
- AC-3: An answer of `bfc` without an optional field shows the same view as in the Wails app and throws nothing.
- AC-4: When `bfc` refuses, the window shows `bfc`'s text without a prefix from Electron or "Error:".
- AC-5: Closing the window ends a running turn of Claude and of the First mate, drops waiting messages, and leaves a runner alive.
- AC-6: The window runs with `contextIsolation` and `sandbox` on and `nodeIntegration` off; a `javascript:` link and raw HTML in a plan run nothing, shown by a test.
- AC-7: The app opens the repository chosen last in the Wails app and keeps the choice of the Tasks pane.
- AC-8: CI builds and tests the app on Linux and Windows for each pull request, and builds it on macOS after the merge.
- AC-9: The maintainer went through the checklist of the README on Windows and Linux, and the result is a comment on the pull request.
- AC-10: The Wails app still builds and its tests pass.
