---
title: Desktop app opens no console window for bfc on Windows
labels: [desktop, bug]
---

## Problem

On Windows the released Desktop app (v0.6.0) opens a new console window, a Windows Terminal tab, for every action: listing plans, showing a plan, commenting, approving, asking Claude, and every 15 s for the background `bfc sync`. The windows pile up over the app. The app is a GUI binary without a console (`-H windowsgui`), so Windows gives each `bfc.exe` it starts a console of its own.

## Who it is for

Everyone who reviews plans with the Desktop app on Windows. It makes the app unusable there.

## How we know it worked

The Windows release app works through its actions and its background sync without any console window opening. macOS and Linux behave as before.

## Out of scope

- Signing the app or other first-start warnings.
- Changing how `bfc` itself starts `git` or `claude`; they share the hidden console `bfc` gets.
