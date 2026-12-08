---
title: Desktop app skeleton that opens a repository and lists its plans
labels: [desktop-app]
---

## Problem

There is no desktop app yet (GitHub #165). Before anyone can review a plan in it, there must be a Wails app that runs on Windows, macOS and Linux, finds `bfc`, talks to it through `--json` and shows a repository's plans.

## Who it is for

Developers who review plans without the TUI, and the later desktop app slices, which build on its window and its way of calling `bfc`.

## How we know it worked

- The app opens a window, lets the user pick a local clone and shows the same plans as `bfc list`, and reopens that repository on the next start.
- Missing `bfc`, a folder that is not a repository or a repository without plans gets a readable message, not a crash.
- CI builds the app on all three systems, without changing the `bfc` jobs.

## Out of scope

- Reading a plan, the discussion and approve (later slices).
- Tabs, several repositories at once, release packaging and signing.
