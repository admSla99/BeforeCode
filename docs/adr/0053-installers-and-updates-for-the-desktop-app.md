# ADR 0053: The Desktop app is installed by packages, updates itself and shares one bfc

Date: 2026-12-23. Status: accepted. Decided by the maintainer in plan bfc-efwv (tracking issue #316). Replaces [ADR 0029](0029-desktop-release.md). Completes [ADR 0052](0052-the-desktop-app-on-electron.md), decision 7: the Wails app is removed. Amends [ADR 0018](0018-self-update.md) (what `bfc update` replaces) and [ADR 0043](0043-macos-after-the-merge.md), decision 5: a release has no macOS app.

## Context

An Electron app is a folder of files, not one file that `bfc update` can replace, and on Windows a folder with open files cannot be moved aside. The hooks of a session run `bfc` from `PATH`, so the app and the terminal must still share one `bfc`, as ADR 0029 decided. That `bfc` cannot stay inside the app: a runner outlives the app (ADR 0037) and on Windows would lock `bfc.exe` while the installer replaces it, and an AppImage is mounted only while it runs.

## Decision

1. **Packages.** A release has an installer for Windows x64 (NSIS, one click, for one user, without administrator rights) and, for Linux x64, an AppImage whose name has no version, so that it can be replaced in place, and a `.deb`. There is no macOS download until one can be tested; CI only builds the app there. Nothing is signed: `win.verifyUpdateCodeSignature` is false, and the updater still checks the SHA-512 of `latest.yml`. The AppImage uses the beta runtime (`1.0.3`), which needs no `libfuse2`.
2. **The app updates itself** with `electron-updater` from GitHub releases. It checks at its start and every 4 hours; nothing is downloaded or installed without a click. A running turn is named before the restart and ends with it; a runner goes on. A failure keeps the installed version and shows the release page.
3. **One shared `bfc`.** Each package carries the `bfc` of its tag as a resource. At its start the app looks for `bfc` on `PATH` and in the directory of the install scripts. With none it installs its own there; an older release is replaced as `bfc update` replaces itself; a newer one and a `dev` build are left alone. It runs that `bfc` and records it in `desktop.json`.
4. **The install scripts and `bfc update` install only `bfc`.** `BFC_DESKTOP=1`, `install.sh --desktop` and `bfc update --desktop` install or update it as without them and name the release page. `bfc update --json` has no `desktop` field any more.
5. **The old app** beside the shared `bfc` (`bfc-desktop.exe`, `bfc-desktop`) is left by `bfc update`; the new app offers once to remove that one file.
6. **Release.** The workflow builds the packages after GoReleaser, uploads them with `latest.yml` and `latest-linux.yml` to the draft, and publishes only when all are there and their sums match. Otherwise the release stays a draft.

## Considered options

- **Keep `bfc` inside the app.** Rejected: see the context.
- **Let `bfc update` download and run the installer.** Rejected: a second way to update an app that updates itself.
- **Download in the background without a click.** Rejected: the restart ends running turns.

## Consequences

- An app of an earlier release (`bfc-desktop`) does not become the new one by itself. Its user downloads the new app once from the release page.
- `desktop/` is an npm package without a Go module. The root `go.mod` ignores it, because some npm dependencies hold Go files.
- Where Linux restricts user namespaces, the AppImage starts with `--no-sandbox` and Chromium's sandbox is off.
