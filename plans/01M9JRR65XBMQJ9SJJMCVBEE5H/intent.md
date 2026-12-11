---
title: Release ships the Desktop app with bfc bundled
labels: [desktop, release]
---

## Problem

The Desktop app (ADR 0026) is not part of any release: v0.5.0 ships only the `bfc` archives, so whoever wants the app has to install Go, Node.js and the Wails CLI and build it from `desktop/`. The app also cannot work alone: it runs `bfc … --json` and looks for `bfc` only on `PATH`, so it needs a second, separate install, and nothing keeps the two at the same version.

Merging both into one binary is not the answer: Wails needs CGO and, on Linux, GTK and WebKitGTK, so `bfc` would stop being one static binary and would not start on servers, in CI or in agent containers without a desktop.

## Who it is for

Developers and reviewers who want to review plans in a window without learning the TUI and without building anything. Agents, CI and servers keep using the plain `bfc` archive, unchanged.

## How we know it worked

- Pushing a `v*` tag publishes, next to the `bfc` archives, a Desktop app download for Windows, macOS and Linux that contains `bfc-desktop` and the `bfc` of the same tag.
- Someone with neither `bfc` nor Go installed downloads it, starts the app, opens a clone and reviews a plan.
- The app uses the `bfc` next to it before the one on `PATH`; with no bundled `bfc` (for example a `wails3 build` from source) it still finds `bfc` on `PATH` as today.
- The `bfc` archives, `checksums.txt`, `bfc update` and the install scripts work as before.

## Out of scope

- One binary that is both `bfc` and the Desktop app.
- Code signing and notarization (Windows SmartScreen, macOS Gatekeeper).
- Installers (MSIX, NSIS, DMG, AppImage, packages), auto-update of the Desktop app, `bfc update` installing the Desktop app.
- New features in the Desktop app.
