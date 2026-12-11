## Context

The Desktop app (`desktop/`, ADR 0026) is a separate Go module and binary, `bfc-desktop`, built with Wails v3 (Svelte + TypeScript). It reaches plans only by running `bfc … --json` (`desktop/internal/bfccli`), and `bfccli.New` finds `bfc` only with `exec.LookPath("bfc")`. Releases (`.github/workflows/release.yml`, GoReleaser with `.goreleaser.yaml`) build only `bfc`: six archives `bfc_<version>_<os>_<arch>.{tar.gz,zip}` and `checksums.txt`. CI's `desktop` job already builds the app with `wails3 build` on ubuntu-latest, macos-latest and windows-latest (Linux needs `libgtk-4-dev libwebkitgtk-6.0-dev`). `bfc update` (ADR 0018, `cmd/bfc/update.go`, `internal/update`) replaces only its own binary, with `update.Replace` (old binary moved aside to `.old`, which also works for a running `.exe` on Windows); `install.sh` and `install.ps1` install only `bfc` and take their options from variables (`BFC_VERSION`, `BFC_INSTALL_DIR`); `bfc doctor` (`internal/doctor`) checks the setup.

Decided with the maintainer (Intent and Grill):
- The two binaries stay separate (ADR 0026: `bfc` stays one static `CGO_ENABLED=0` binary; Wails needs CGO and GTK on Linux). The release ships a Desktop download with the `bfc` of the same tag bundled next to the app.
- Desktop downloads exist only for the GitHub-hosted runners' native platforms: `windows_amd64`, `darwin_arm64`, `linux_amd64`. On any other platform `bfc update --desktop` and the scripts' Desktop option refuse with a message naming the supported platforms and pointing to building from `desktop/`; `bfc` itself still installs.
- Layout: `bfc-desktop` (`bfc-desktop.exe`; `bfc-desktop.app` on macOS) sits side by side with `bfc`, in the download and when installed. The app looks for `bfc` next to its executable, on macOS also beside its `.app` bundle, before `PATH`.
- Installing puts the Desktop app in `bfc`'s own directory, so an installed app shares the terminal's `bfc`. `bfc update` updates the Desktop app whenever it finds it next to itself; `bfc update --desktop` installs it there.
- `bfc update` downloads and verifies both archives first, then replaces both; on any failure neither changes. A running Desktop app is replaced like `bfc` (moved aside to `.old`, Windows too); the new version runs after the app restarts.
- Desktop checksums go to a separate `checksums-desktop.txt`; `checksums.txt` is untouched.
- If a Desktop build fails, the whole release fails: no tag is published without all three Desktop downloads.
- Install scripts and `bfc update` handle first-run blockers: on macOS they remove the quarantine attribute from the installed app; on Linux they check for GTK 4 and WebKitGTK 6.0 and, when missing, print the command to install them (the app is still installed).
- The Desktop app records the `bfc` it uses in a per-user file when it starts; `bfc doctor` compares the version of each recorded `bfc` with its own. An entry whose `bfc` no longer exists is dropped from the file silently.
- Installing is chosen with `BFC_DESKTOP=1` in both scripts, plus `--desktop` in `install.sh`.
- Verification: the release job checks that each Desktop download's bundled `bfc version` prints the tag; starting the app and reviewing a plan is a manual check.

Assumed (not grilled):
- Asset names: `bfc-desktop_<version>_windows_amd64.zip` (`bfc-desktop.exe`, `bfc.exe`, `LICENSE`, `README.md`), `bfc-desktop_<version>_darwin_arm64.zip` (`bfc-desktop.app`, `bfc`, `LICENSE`, `README.md`), `bfc-desktop_<version>_linux_amd64.tar.gz` (`bfc-desktop`, `bfc`, `LICENSE`, `README.md`).
- The per-user file is `bfc/desktop.json` under `os.UserConfigDir()`: `{"bfc": ["<absolute path>", …]}`, one entry per distinct `bfc` a Desktop app has used. The Desktop app adds its path if missing; `bfc doctor` removes missing ones.
- To hold the release back until the Desktop downloads are attached, GoReleaser creates the release as a draft (`release.draft: true`) and the workflow's last job publishes it. A draft is invisible to `releases/latest`, so `bfc update` and the scripts never see a half-finished release. This is the only change to `.goreleaser.yaml`.
- The Desktop app's version is the output of its bundled `bfc version`; there is no separate version file.
- On macOS an app started from Finder gets a minimal `PATH` without `~/.local/bin` or Homebrew, one more reason the `bfc` beside the app comes first.

## Approach

1. **Find `bfc` next to the app.** `bfccli.New` looks, in order, in the directory of `os.Executable()` (symlinks resolved), on macOS in the directory that contains the `.app` bundle (three levels up from `Contents/MacOS/bfc-desktop`), then `exec.LookPath("bfc")`. A candidate must be a regular file, executable outside Windows. The lookup takes the executable path, the OS and the lookup function as inputs (`find(exe, goos, lookPath)`), so it is tested without changing process state. `ErrNotFound`'s message says where it looked.
2. **Record the `bfc` in use.** When the app has found its `bfc`, it adds the absolute path to `desktop.json` (create the directory if needed; a write error is logged, never shown as a failure).
3. **Release workflow.** GoReleaser publishes a draft release and uploads its `dist/` archives as a workflow artifact. A `desktop` matrix job (`needs: release`) on ubuntu-latest, macos-latest and windows-latest, with the setup of CI's `desktop` job, runs `go test ./...` in `desktop/`, builds (`wails3 build`; `wails3 package` for the `.app` on macOS), packs with a script in `desktop/build/release/` (POSIX sh, bash on Windows runners) that takes `bfc` from the matching GoReleaser archive, runs the bundled `bfc version` and fails unless it prints `bfc <tag>`, and uploads with `gh release upload`. A final job (`needs: desktop`) writes and uploads `checksums-desktop.txt` and publishes the release (`gh release edit --draft=false`). Any failure leaves only a draft.
4. **Desktop install in `internal/update`.** `DesktopAsset(tag, goos, goarch)` gives the archive name or an error naming the three supported platforms; `DownloadDesktop` fetches it and checks it against `checksums-desktop.txt`; `DesktopInstalled(dir, goos)` says whether `bfc-desktop` is in `dir`; `InstallDesktop(dir, archive)` puts the app into `dir` with the `.old` move-aside of `Replace` (for the `.app` directory too) and puts it back on failure; `Unquarantine` (macOS, `xattr -dr com.apple.quarantine`) and `MissingLinuxLibs` (looks for `libgtk-4.so.1` and `libwebkitgtk-6.0.so.4` with `ldconfig -p`) report the first-run blockers.
5. **`bfc update`.** When `bfc-desktop` is next to the running `bfc`, or with `--desktop`, `bfc update` downloads and verifies both the `bfc` archive and the Desktop archive before replacing anything, then replaces `bfc` and the app; if replacing the app fails, `bfc` is put back. It prints `updated bfc vA -> vB` and `updated bfc-desktop vA -> vB` (restart the app if it is open), then the first-run notes. `--check` and `--json` report the Desktop app (`desktop.installed`, `desktop.version`). On an unsupported platform `--desktop` fails before downloading anything; plain `bfc update` there ignores a hand-built `bfc-desktop` and updates only `bfc`. It still refuses inside an agent, as today.
6. **`bfc doctor`.** A new check "Desktop app's bfc" reads `desktop.json`: skipped with no file or no entries; drops entries whose file is gone; runs `<path> version` for each remaining entry and passes when all equal the running `bfc`'s version; otherwise warns per entry: `the Desktop app uses <path> vB, this bfc is vA; run "<path>" update` (or `bfc update` when the entry is next to the running `bfc`). A `dev` build is named as such in the detail. No `--fix`: it needs the network.
7. **Install scripts.** With `BFC_DESKTOP=1` (or `install.sh --desktop`) they install `bfc` as today, then the Desktop archive of the same tag into the same directory, checked against `checksums-desktop.txt`, then remove the quarantine attribute (macOS) or print the missing-library command (Linux). On an unsupported platform they install `bfc`, then fail with the message above. Without the option they do exactly what they do today.
8. **Document.** `desktop/README.md` gets a "Download and install" section; the root `README.md` mentions the Desktop option and `bfc update --desktop`; a new ADR 0027 records the release, layout, update and doctor decisions, and ADR 0026 and ADR 0018 point to it. CLAUDE.md's CI paragraph mentions the new release jobs.

## Affected areas

- `desktop/internal/bfccli/bfccli.go` and its tests; the app's start-up code in `desktop/` (record the `bfc`).
- `.github/workflows/release.yml`; `.goreleaser.yaml` (`release.draft` only); `desktop/build/release/` (new packing script).
- `internal/update` (Desktop asset, download, install, first-run checks) and `cmd/bfc/update.go`.
- `internal/doctor` (new check) and its tests.
- `install.sh`, `install.ps1` and their tests in `internal/install` (fake release gains Desktop archives).
- `desktop/README.md`, `README.md`, `docs/adr/0027-…` (new), `docs/adr/0026-desktop-review-app.md`, `docs/adr/0018-self-update.md`, `CLAUDE.md`.

## Out of scope

- One binary that is both `bfc` and the Desktop app; any Wails or CGO dependency in the root `go.mod`.
- Changes to the `bfc` archives and the format of `checksums.txt`.
- The Desktop app choosing a `bfc` by version, or a configurable `bfc` path in its settings.
- Code signing, notarization, installers (MSIX, NSIS, DMG, AppImage, deb/rpm), an update check inside the Desktop app.
- Start menu shortcuts, `.desktop` files or other launcher entries.
- Desktop downloads for `windows_arm64`, `darwin_amd64`, `linux_arm64`.
- Installing GTK or WebKitGTK; uninstalling the Desktop app with a command.
- An automated start of the app in the release job.

## Tasks

- T-1: In `desktop/internal/bfccli`, find `bfc` next to the executable, on macOS also beside the `.app` bundle, then on `PATH`, through a testable `find(exe, goos, lookPath)`; update `ErrNotFound`'s message and the tests.
- T-9: In `desktop/`, record the found `bfc` path in `<UserConfigDir>/bfc/desktop.json` at start-up (add if missing, never fail the start), with tests using a temporary config directory.
- T-2: Add the packing script in `desktop/build/release/` that, given the tag, the OS, the built app and a `dist/` folder with the GoReleaser archives, writes the Desktop archive with `bfc` side by side and fails unless the bundled `bfc version` prints the tag.
- T-3: Make GoReleaser publish a draft, and extend `.github/workflows/release.yml` with the `desktop` matrix job (test, build, pack, upload) and a final job that uploads `checksums-desktop.txt` and publishes the release.
- T-5: In `internal/update`, add `DesktopAsset`, `DownloadDesktop`, `DesktopInstalled`, `InstallDesktop`, `Unquarantine` and `MissingLinuxLibs`, tested against a local HTTP server serving a fake release with Desktop archives.
- T-6: In `cmd/bfc/update.go`, update the Desktop app next to `bfc` and install it with `--desktop`, verifying both downloads before replacing either and restoring `bfc` when the app's replacement fails; report it in `--check` and `--json`; print the first-run notes; tests use `BFC_RELEASES_URL` with `setEnv`.
- T-7: In `internal/doctor`, add the "Desktop app's bfc" check over `desktop.json` (skip, drop missing entries, pass, warn with the fix) and its tests.
- T-8: Add the Desktop option to `install.sh` (`--desktop`, `BFC_DESKTOP=1`) and `install.ps1` (`BFC_DESKTOP=1`): same directory as `bfc`, `checksums-desktop.txt`, quarantine removal, Linux library check, error on an unsupported platform; extend their tests in `internal/install`.
- T-4: Document the download, install and update in `desktop/README.md` and `README.md`, write ADR 0027 and point ADR 0026 and ADR 0018 to it, and add the release jobs to CLAUDE.md's CI paragraph.

## Acceptance criteria

- AC-1: With a `bfc` (`bfc.exe` on Windows) in the same directory as the running `bfc-desktop`, the app runs that `bfc` even when another `bfc` is on `PATH`; on macOS a `bfc` beside `bfc-desktop.app` is found for the executable `bfc-desktop.app/Contents/MacOS/bfc-desktop`. Unit tests of `find` cover both.
- AC-2: With no `bfc` next to the executable or the bundle, the app uses the `bfc` on `PATH`; with neither, `bfccli.New` returns `ErrNotFound` and the window shows a message that names the places it looked. Unit tests cover both.
- AC-3: A directory named `bfc`, or (outside Windows) a `bfc` file without the executable bit, next to the executable is skipped and the `PATH` lookup is used; a unit test covers it.
- AC-4: Run locally on a `dist/` folder with GoReleaser archives of tag `v9.9.9`, the packing script writes `bfc-desktop_9.9.9_linux_amd64.tar.gz` containing `bfc-desktop`, `bfc`, `LICENSE` and `README.md` at its top level, and the `bfc` in it is the one from `bfc_9.9.9_linux_amd64.tar.gz` (same SHA-256); with a `bfc` that prints another version the script exits non-zero.
- AC-5: After pushing a `v*` tag, the published GitHub release has the six `bfc_*` archives and `checksums.txt` exactly as before, plus `bfc-desktop_<version>_windows_amd64.zip`, `bfc-desktop_<version>_darwin_arm64.zip`, `bfc-desktop_<version>_linux_amd64.tar.gz` and `checksums-desktop.txt`, whose lines match the SHA-256 of the three Desktop archives.
- AC-6: In the macOS download `bfc` sits beside `bfc-desktop.app`, and in each download the bundled `bfc version` prints `bfc <tag>`; the release job checks this on each runner.
- AC-7: Manual check: on a Windows machine without `bfc` on `PATH` and without Go, unzipping the Windows download and starting `bfc-desktop.exe` lets the user open a clone, see its plans and open one, with no "bfc was not found" message.
- AC-8: `go test ./...` and `golangci-lint run` pass in the root module and in `desktop/`, and the root `go.mod` has no Wails dependency.
- AC-9: `desktop/README.md` has a "Download and install" section naming the asset for each OS, saying `bfc` is bundled beside the app, how to install with the scripts and `bfc update --desktop`, how to open a browser-downloaded unsigned app on macOS and Windows, and the GTK 4 and WebKitGTK 6.0 libraries needed on Linux; ADR 0027 exists and ADR 0026 and ADR 0018 link to it.
- AC-10: With `bfc` vA running and a Desktop app of vA in the same directory, `bfc update` against a fake release vB replaces both: `bfc version` and the app's directory contents are vB, and the output has `updated bfc vA -> vB` and `updated bfc-desktop vA -> vB`.
- AC-11: With no `bfc-desktop` next to `bfc`, `bfc update` updates only `bfc`; `bfc update --desktop` installs the Desktop app of the target version in `bfc`'s directory, also when `bfc` itself is already current.
- AC-12: When either archive's download fails or its SHA-256 does not match `checksums.txt` or `checksums-desktop.txt`, or replacing the app fails, both `bfc` and the Desktop app are unchanged, `bfc update` prints why and exits non-zero.
- AC-13: `bfc update --desktop` on a platform without a Desktop download (e.g. `linux_arm64`) fails with a message naming the supported platforms and building from `desktop/`, and changes nothing; `bfc update --check --json` includes `desktop.installed` and `desktop.version`.
- AC-14: With `desktop.json` naming a `bfc` at another version than the running `bfc`, `bfc doctor` warns with both paths and versions and the update command for that `bfc`; with the same version the check passes; with no file or no entries it is skipped.
- AC-15: `install.sh --desktop` (and `BFC_DESKTOP=1`) against the fake release installs `bfc` and the Desktop app into the same directory, verified against `checksums-desktop.txt`; a wrong checksum installs no Desktop app and exits non-zero; without the option the result is the same as today.
- AC-16: `install.ps1` with `BFC_DESKTOP=1` against the fake release installs `bfc.exe` and `bfc-desktop.exe` into the same directory; without it the result is the same as today.
- AC-17: Updating a running Desktop app on Windows succeeds: the old `bfc-desktop.exe` is moved to `bfc-desktop.exe.old` and the new one is in place; a test of `InstallDesktop` covers the move-aside and the restore on failure, also for a `.app` directory.
- AC-18: On macOS the installed `bfc-desktop.app` has no `com.apple.quarantine` attribute after `bfc update --desktop` or the script's Desktop option; on Linux without GTK 4 or WebKitGTK 6.0, both print the package install command and still install the app.
- AC-19: If any Desktop build or upload fails in the release workflow, the release stays a draft: `releases/latest` still points to the previous tag and `bfc update` does not offer the new one.
- AC-20: An entry in `desktop.json` whose file no longer exists is removed by `bfc doctor` without a warning; starting the Desktop app adds its `bfc` path once, not again on later starts.
