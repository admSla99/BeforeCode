---
title: "Desktop app: installers and updates for Electron, and Wails removed"
labels: [desktop-app, release]
---

## Problem

The Electron app can be built, but not installed or updated: the release still ships the Wails app, which `bfc update` replaces as one file. An Electron app is a folder of files, and on Windows a folder with open files cannot be moved aside.

## Who it is for

Developers who install the Desktop app on Windows and Linux and want it, and `bfc`, to stay current without a terminal.

## How we know it worked

- On Windows and Linux the app is installed from the release page and updates itself with one click.
- The app, the terminal and the hooks use one `bfc` of one version.
- `desktop/` holds no Go module and no Wails.

## Out of scope

- Signing, and a macOS download.
- arm64 downloads, and channels for early versions.
- A new look.
