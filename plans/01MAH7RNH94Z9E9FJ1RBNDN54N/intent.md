---
title: "bfc update: update bfc when a release has no old Desktop download"
labels: [desktop-app, cli]
---

## Problem

The Desktop app moves to Electron and gets its own installer and updates. From then on a release has no `bfc-desktop_*` archive. `bfc update` replaces `bfc` and the Desktop app beside it, or neither, so with an app installed it would refuse to update `bfc` at all.

## Who it is for

Everyone who has the Desktop app installed next to `bfc` when the release with the Electron app comes out.

## How we know it worked

- With the old app beside it, `bfc update` to a release without a Desktop archive updates `bfc`, leaves the app alone and says where the new app is.
- `bfc update` to a release that has the archive works as before.

## Out of scope

- The Electron app, its installers and its updates.
- Removing the old app or `bfc update --desktop`.
