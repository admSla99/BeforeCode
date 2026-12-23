---
title: "Desktop app on Electron with today's features"
labels: [desktop-app]
---

## Problem

The Desktop app is a Wails app: it shows its interface in the web view of each system, and few ready-made components fit it. The maintainer wants a richer interface that behaves the same everywhere, and chose Electron.

## Who it is for

Developers who work in the Desktop app, and the maintainer, who wants to design its interface freely.

## How we know it worked

- The Electron app does everything the Wails app does, on Windows and Linux, against the same `bfc`.
- It still reaches plans only through `bfc … --json`.
- The rules of the old app (one sync at a time, the First mate's queue, stopping turns on close) have tests in the new one.

## Out of scope

- A new look: this plan keeps the screens and their content.
- Installers, updates and the release; the Wails app stays the released one.
- New features.
