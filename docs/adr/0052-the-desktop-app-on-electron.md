# ADR 0052: The Desktop app on Electron with React

Date: 2026-12-23. Status: accepted. Decided by the maintainer in plan bfc-5zjw (tracking issue #316). Amends [ADR 0027](0027-desktop-review-app.md): decision 5, Electron with React in place of Wails with Svelte.

## Context

The Desktop app was a Wails v3 app: a Go backend, with a Svelte frontend in the web view of each system (WebView2, WebKit, WebKitGTK). The web views differ, so the same page looks and behaves differently, Linux users install GTK 4 and WebKitGTK first, and few ready-made components fit it. The maintainer wants a richer interface that behaves the same everywhere and is free to design.

ADR 0027 turned Electron down because it ships a browser and moves the backend out of Go. The first is now the reason to take it. The second costs little: the backend holds no rule of BeforeCode. It runs `bfc … --json`, keeps a queue and two timers, and passes on the answers.

## Decision

1. **Electron with React and TypeScript**, with Tailwind CSS and the components of shadcn/ui, built with electron-vite. The backend is TypeScript in Electron's main process.
2. **One npm package in `desktop/app/`.** `src/main` runs `bfc` and holds the services, `src/preload` is the bridge, `src/renderer` has the views, and `src/shared` has the types of the calls and events between them. The names of the calls, their events and their timing are those of the Go service.
3. **What stays of ADR 0027.** The app is for review and for talking to the First mate (ADR 0044), submit and approve are its only Gates (ADR 0033), and it reaches plans only through `bfc … --json` (decision 4). It writes the same `BeforeCode/settings.json` and `bfc/desktop.json` in the user config directory, so it opens the repository chosen last in the Wails app and `bfc doctor` finds its `bfc`.
4. **The window is not trusted.** It shows text that other people wrote. It runs with `contextIsolation` and `sandbox` on and `nodeIntegration` off, loads its files through a scheme of the app under a content security policy without inline code, never navigates and never opens a window. The preload script offers the typed calls and events only, and the main process checks who calls and the type of each argument. Links open in the system browser, and only `http`, `https` and `mailto`.
5. **Every answer of `bfc` passes a decoder.** Go filled a field that an older `bfc` does not print with its zero value, and the views rely on that. The decoder does the same in one place.
6. **An error is a value over IPC.** Electron puts its own words before the text of an error thrown in a handler. A handler returns `{ok, value}` or `{ok, error}`, so the window shows `bfc`'s own text.
7. **Never two Desktop apps for users.** The Wails app in `desktop/` stays the only one in a release, and gets only fixes, until plan `bfc-efwv` releases the Electron app with installers and updates and removes it.

## Considered options

- **Stay with Wails and Svelte.** Rejected: three web views to test against, and few components.
- **Tauri with React.** Rejected: the same system web views, and a backend in Rust.
- **Keep the Go backend as a process beside Electron.** Rejected: a protocol and a second binary, for code that only starts `bfc`.
- **Replace the Wails app in one plan.** Rejected: a release needs an app that can be installed, and the installers are a piece of work of their own.

## Consequences

- The app looks the same on every system and needs no web view of the system. A download grows by a browser, and Electron's security releases have to be followed.
- Until `bfc-efwv` the repository has the code of both apps, and CI builds both.
- `bfc` stays one static Go binary; nothing of this is in its module.
- On Windows Node.js ends the processes it started when it ends itself, which Go does not. The app therefore waits on closing for the calls of `bfc` that still run, so that no write is cut off. A process that `bfc` itself started, such as the runner, is not affected.
