## Context

This plan starts when `bfc-4z9e` is released and `bfc-5zjw` is merged. The tracking issue is #316.

Decided by the maintainer: updates as in T3 Code (`electron-updater` with GitHub Releases); Windows and Linux are tested by hand; macOS is built in CI only, with no download until it can be tested.

The hooks in `.claude/settings.json` run `bfc` from `PATH`, so the app and the terminal must share one `bfc`, as ADR 0029 decided. It cannot stay inside the app: a runner outlives the app (ADR 0037) and on Windows would lock `bfc.exe` while the installer replaces it, and an AppImage is mounted only while it runs. Renaming a running `.exe` on Windows works, which `bfc update` relies on.

Assumed, not yet grilled: downloads for Windows x64 (NSIS) and Linux x64 (AppImage and `.deb`); the app updates the shared `bfc` without asking; the app is not signed.

## Approach

- Packages: `electron-builder` with a per-user, one-click NSIS installer that needs no administrator, an AppImage whose name has no version (`electron-updater` replaces it in place only then) and a `.deb`. Each carries the `bfc` of its tag as a resource. Without a certificate, `win.verifyUpdateCodeSignature` is false; `electron-updater` still checks the SHA-512 of `latest.yml`.
- One `bfc`: at its start the app looks for `bfc` on `PATH` and in the default directory of the install scripts. With none it installs its own there and puts the directory on `PATH` as the scripts do; an older release is replaced the way `bfc update` does it (moved aside, renamed into place, put back on failure); a newer one and a `dev` build are left alone. It then runs that `bfc` and records it in `desktop.json`.
- The old app: when the Wails app (`bfc-desktop.exe`, or the file `bfc-desktop` on Linux) lies beside the shared `bfc`, the new app says so once and removes it on a click. It removes nothing else and nothing without the click.
- Updates: the app checks at its start and every 4 hours while open. A new version shows a button; one click downloads it, shows progress and restarts. Nothing is downloaded or installed without the click. A running turn is named before the restart, and ends with it; a runner goes on. A failure keeps the installed version and shows the release page.
- Release: the workflow builds the packages on Windows and Linux after GoReleaser, uploads them with `latest.yml` and `latest-linux.yml` to the draft, and publishes when all are there.
- Removal: the Go module, the Svelte frontend, the Wails build files, `pack.sh`, the Wails steps in CI, the check for GTK and WebKitGTK. `desktop/app/` moves to `desktop/`. `BFC_DESKTOP=1`, `install.sh --desktop` and `bfc update --desktop` install `bfc` as before and name the download page for the app.
- A new ADR replaces ADR 0029.

## Affected areas

- `desktop/`, `.github/workflows/`, `install.sh`, `install.ps1`.
- `internal/update/desktop.go`, `cmd/bfc/update.go`, `internal/install`, `internal/doctor` and their tests.
- ADRs 0018, 0027, 0029 and 0043, `docs/design.md`, `docs/ci.md`, `docs/release-checklist.md`, `docs/guide.md`, `README.md`, `AGENTS.md`.

## Out of scope

- Signing, notarization, a macOS download, arm64, channels, an update in the background without a click.

## Tasks

- T-1: Install and update the shared `bfc` from the app at its start, and offer to remove the Wails app beside it. Tests first.
  after: none
- T-2: Add the update check, the button, progress and restart with `electron-updater`, tested against a local server. Tests first.
  after: none
- T-3: Configure `electron-builder` for NSIS, AppImage and `.deb` with the `bfc` of the tag, and change the release workflow.
  after: T-1, T-2
- T-4: Remove Wails, the Go module and the Svelte frontend, move `desktop/app/` to `desktop/`, change the install scripts and `bfc update`, and write the ADR and the docs.

## Acceptance criteria

- AC-1: On Windows without `bfc` and without administrator rights, the installer installs the app, the app starts, and `bfc version` in a new terminal prints the version of the release.
- AC-2: On Linux the AppImage and the `.deb` start on the maintainer's system, and the pull request says whether Chromium's sandbox was on.
- AC-3: From a test release to the next one, the app updates itself on Windows and Linux with one click and restarts on the new version; the last repository is kept.
- AC-4: The update of AC-3 succeeds on Windows while a runner works, and the runner goes on.
- AC-5: An older release of `bfc` on `PATH` is replaced by the app's; a newer one and a `dev` build stay as they are.
- AC-6: Without a click nothing is downloaded. A download with a wrong checksum is not installed, and the app says so and stays usable.
- AC-7: `bfc update` of the release of `bfc-4z9e` updates `bfc` to this release with the Wails app beside it.
- AC-8: A release whose packages or `latest*.yml` are incomplete stays a draft.
- AC-9: `git grep -i wails` finds only ADRs, and `desktop/` has no `go.mod`.
- AC-10: CI builds the app on macOS, and the release has no macOS app; the docs say so.
- AC-11: With the Wails app beside the shared `bfc`, the new app offers once to remove it; the click removes that file alone, and without the click it stays.
