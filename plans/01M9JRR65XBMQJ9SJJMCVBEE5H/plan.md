## Context

The Desktop app (`desktop/`, ADR 0026) is a separate Go module and binary, `bfc-desktop`, built with Wails v3 (Svelte + TypeScript). It reaches plans only by running `bfc … --json` (`desktop/internal/bfccli`), and `bfccli.New` finds `bfc` only with `exec.LookPath("bfc")`. Releases (`.github/workflows/release.yml`, GoReleaser with `.goreleaser.yaml`) build only `bfc`: six archives `bfc_<version>_<os>_<arch>.{tar.gz,zip}` and `checksums.txt`. CI's `desktop` job already builds the app with `wails3 build` on ubuntu-latest, macos-latest and windows-latest (Linux needs `libgtk-4-dev libwebkitgtk-6.0-dev`). `bfc update` (ADR 0018, `cmd/bfc/update.go`, `internal/update`) replaces only its own binary; `install.sh` and `install.ps1` install only `bfc`; `bfc doctor` (`internal/doctor`) checks the setup.

Decided with the maintainer:
- The two binaries stay separate (ADR 0026 point 5: `bfc` stays one static `CGO_ENABLED=0` binary; Wails needs CGO and GTK on Linux). The release ships the Desktop app with the `bfc` of the same tag bundled next to it, and the app looks for `bfc` next to its own executable first.
- `bfc update` also updates the Desktop app when it finds it installed, and `bfc update --desktop` installs it when it is not.
- The app does not choose between its bundled `bfc` and the one on `PATH` by version. Instead `bfc doctor` warns when there are two `bfc` (the one running and the Desktop app's) at different versions and says how to fix it.
- `install.sh` and `install.ps1` can install the Desktop app together with `bfc`.

Assumed (not grilled):
- Desktop downloads are built for the architectures of the GitHub-hosted runners only: `windows_amd64`, `darwin_arm64`, `linux_amd64`. Elsewhere the Desktop app is built from source, and `bfc update --desktop` and the scripts say it has no download for that platform.
- Asset names: `bfc-desktop_<version>_windows_amd64.zip` (`bfc-desktop.exe`, `bfc.exe`, `LICENSE`, `README.md`), `bfc-desktop_<version>_darwin_arm64.zip` (`bfc-desktop.app` with `bfc` in `Contents/MacOS/`, `LICENSE`, `README.md`), `bfc-desktop_<version>_linux_amd64.tar.gz` (`bfc-desktop`, `bfc`, `LICENSE`, `README.md`). Their SHA-256 sums go to a separate `bfc-desktop_checksums.txt`, so GoReleaser's `checksums.txt`, which older `bfc update` and the scripts read by exact archive name, is untouched.
- The Desktop install directory, one fixed place per OS that `bfc update`, `bfc doctor` and the scripts share: Windows `%LOCALAPPDATA%\Programs\bfc-desktop`, macOS `~/Applications/bfc-desktop.app`, Linux `~/.local/share/bfc-desktop`. The variable `BFC_DESKTOP_DIR` replaces it (tests, other places). A Desktop app unpacked by hand somewhere else is not found; it still works, and updates by downloading again.
- Installing also makes the app easy to start: on Windows a Start menu shortcut, on Linux `~/.local/share/applications/bfc-desktop.desktop` and a link `~/.local/bin/bfc-desktop`; on macOS `~/Applications` is enough.
- The Desktop app's version is the output of its bundled `bfc version`; there is no separate version file.
- On macOS an app started from Finder gets a minimal `PATH` without `~/.local/bin` or Homebrew, one more reason the bundled `bfc` comes first. Files downloaded with curl or by `bfc update` carry no quarantine flag.
- The app is unsigned; the README says how to open a browser download anyway (macOS: right-click → Open or `xattr -dr com.apple.quarantine bfc-desktop.app`; Windows: SmartScreen "Run anyway"). The Linux binary needs GTK 4 and WebKitGTK 6.0 installed.

## Approach

1. **Find `bfc` next to the app.** `bfccli.New` first looks in the directory of `os.Executable()` (symlinks resolved) for `bfc` (`bfc.exe` on Windows) that is a regular, executable file; only when there is none it falls back to `exec.LookPath("bfc")`. The lookup takes the directory and the lookup function as inputs (`find(dir, lookPath)`), so it is tested without changing process state. `ErrNotFound`'s message says it looked next to the app and on `PATH`.
2. **Build and attach in the release workflow.** `release.yml` keeps the GoReleaser job and uploads its `dist/*` archives as a workflow artifact. A new job `desktop`, `needs: release`, runs a matrix over ubuntu-latest, macos-latest and windows-latest with the setup of CI's `desktop` job, runs `go test ./...` in `desktop/`, builds with `wails3 build` (on macOS `wails3 package` for the `.app`), takes `bfc` from the matching GoReleaser archive, packs the archive named above with a script in `desktop/build/release/` (POSIX sh, bash on Windows runners too) and uploads it with `gh release upload`. A last job writes and uploads `bfc-desktop_checksums.txt`.
3. **Desktop install in `internal/update`.** New functions next to `Download`/`Replace`: `DesktopDir(goos, home, localAppData, override)` gives the install directory; `DesktopAsset(tag, goos, goarch)` the archive name, or an error naming the three supported platforms; `DownloadDesktop` fetches the archive and checks it against `bfc-desktop_checksums.txt`; `InstallDesktop(dir, archive)` unpacks into a new directory beside the target and swaps it in (the old one renamed aside, then removed; on Windows a running `bfc-desktop.exe` is renamed, not overwritten), so a failed install leaves the old app working; `DesktopVersion(dir)` runs the bundled `bfc version`.
4. **`bfc update`.** After it updates (or finds current) its own binary, `bfc update` looks for the Desktop app in the install directory; when found at a version other than the target, it installs the target's Desktop archive there and prints `updated bfc-desktop vA -> vB` (restart the app if it is open). When this `bfc` is itself the Desktop app's bundled one, the Desktop update replaces both and the separate self-replace is skipped. `bfc update --desktop` installs the Desktop app also when it is missing. `--check` reports the Desktop app's version too; `--json` gains a `desktop` object (`installed`, `version`, `updated`). A failed Desktop update leaves `bfc`'s own update in place, says what failed and exits non-zero. All of it refuses inside an agent, like `bfc update` today.
5. **`bfc doctor`.** A new check "Desktop app's bfc": skipped when no Desktop app is in the install directory; passes when its bundled `bfc` has the version of the running `bfc`, naming both paths; warns when they differ: `two bfc: <this path> vA, and <desktop path>\bfc vB used by the Desktop app; run bfc update to bring both to the latest release`. When the running `bfc` is a `dev` build, the detail says so and the fix is to install a release. No `--fix`: it needs the network.
6. **Install scripts.** `install.sh --desktop` (`BFC_DESKTOP=1`) and `install.ps1` with `BFC_DESKTOP=1` install `bfc` as today and then the Desktop app of the same tag into the install directory (`BFC_DESKTOP_DIR` overrides), checked against `bfc-desktop_checksums.txt`, with the shortcut or `.desktop` file above. On a platform without a Desktop download they install `bfc`, then stop with an error that says so. Without the option they do exactly what they do today.
7. **Document.** `desktop/README.md` gets a "Download and install" section; the root `README.md` mentions the Desktop option of the install scripts and `bfc update --desktop`; a new ADR 0027 records the release, install directory, update and doctor decisions, and ADR 0026 and ADR 0018 point to it. CLAUDE.md's CI paragraph mentions the new release job.

## Affected areas

- `desktop/internal/bfccli/bfccli.go` and its tests.
- `.github/workflows/release.yml`; `desktop/build/release/` (new packing script).
- `internal/update` (Desktop install directory, download, install, version) and `cmd/bfc/update.go`.
- `internal/doctor/doctor.go` (new check) and its tests.
- `install.sh`, `install.ps1` and their tests in `internal/install` (fake release gains Desktop archives).
- `desktop/README.md`, `README.md`, `docs/adr/0027-…` (new), `docs/adr/0026-desktop-review-app.md`, `docs/adr/0018-…`, `CLAUDE.md`.

## Out of scope

- One binary that is both `bfc` and the Desktop app; any Wails or CGO dependency in the root `go.mod`.
- Changes to `.goreleaser.yaml` and the format of `checksums.txt`.
- The Desktop app choosing a `bfc` by version, or a configurable `bfc` path in its settings.
- Code signing, notarization, installers (MSIX, NSIS, DMG, AppImage, deb/rpm), an update check inside the Desktop app.
- Desktop downloads for `windows_arm64`, `darwin_amd64`, `linux_arm64`.
- Uninstalling the Desktop app with a command.

## Tasks

- T-1: In `desktop/internal/bfccli`, find `bfc` (`bfc.exe` on Windows) in the directory of the running executable first and on `PATH` second, through a testable `find(dir, lookPath)`; update `ErrNotFound`'s message and the tests.
- T-2: Add the packing script in `desktop/build/release/` that, given the tag, the OS, the built app and a `dist/` folder with the GoReleaser archives, writes the Desktop archive with `bfc` bundled as described in Context.
- T-3: Extend `.github/workflows/release.yml`: upload GoReleaser's `dist/` as an artifact, add the `desktop` matrix job that tests, builds, packs with the script and uploads with `gh release upload`, and a job that uploads `bfc-desktop_checksums.txt`.
- T-4: Document the download, install and update in `desktop/README.md` and `README.md`, write ADR 0027 and point ADR 0026 and ADR 0018 to it, and add the release job to CLAUDE.md's CI paragraph.
- T-5: In `internal/update`, add `DesktopDir`, `DesktopAsset`, `DownloadDesktop`, `InstallDesktop` and `DesktopVersion`, tested against a local HTTP server serving a fake release with Desktop archives.
- T-6: In `cmd/bfc/update.go`, update the installed Desktop app with `bfc update`, install it with `bfc update --desktop`, report it in `--check` and `--json`, and handle the bundled-`bfc` case; tests use `BFC_RELEASES_URL` and `BFC_DESKTOP_DIR` with `setEnv`.
- T-7: In `internal/doctor`, add the "Desktop app's bfc" check (skip, pass, warn with the fix) and its tests.
- T-8: Add the Desktop option to `install.sh` and `install.ps1` (install directory, checksum, shortcut or `.desktop` file, error on an unsupported platform) and extend their tests in `internal/install`.

## Acceptance criteria

- AC-1: With a `bfc` (`bfc.exe` on Windows) in the same directory as the running `bfc-desktop`, the app runs that `bfc` even when another `bfc` is on `PATH`; a unit test shows `find` returns the file next to the executable.
- AC-2: With no `bfc` next to the executable, the app uses the `bfc` on `PATH`; with neither, `bfccli.New` returns `ErrNotFound` and the window shows a message that says `bfc` was looked for next to the app and on `PATH`. Unit tests cover both.
- AC-3: A directory named `bfc`, or (outside Windows) a `bfc` file without the executable bit, next to the executable is skipped and the `PATH` lookup is used; a unit test covers it.
- AC-4: Run locally on a `dist/` folder with GoReleaser archives of tag `v9.9.9`, the packing script writes `bfc-desktop_9.9.9_linux_amd64.tar.gz` containing `bfc-desktop`, `bfc`, `LICENSE` and `README.md`, and the `bfc` in it is the one from `bfc_9.9.9_linux_amd64.tar.gz` (same SHA-256).
- AC-5: After pushing a `v*` tag, the GitHub release has the six `bfc_*` archives and `checksums.txt` exactly as before, plus `bfc-desktop_<version>_windows_amd64.zip`, `bfc-desktop_<version>_darwin_arm64.zip`, `bfc-desktop_<version>_linux_amd64.tar.gz` and `bfc-desktop_checksums.txt`, whose lines match the SHA-256 of the three Desktop archives.
- AC-6: On the macOS download, `bfc-desktop.app/Contents/MacOS/bfc` exists, and `Contents/MacOS/bfc version` prints `bfc v<tag>`; on Windows and Linux the bundled `bfc version` prints the same tag.
- AC-7: On a Windows machine without `bfc` on `PATH` and without Go, unzipping the Windows download and starting `bfc-desktop.exe` lets the user open a clone, see its plans and open one, with no "bfc was not found" message.
- AC-8: `go test ./...` and `golangci-lint run` pass in the root module and in `desktop/`, and the root `go.mod` has no Wails dependency.
- AC-9: `desktop/README.md` has a "Download and install" section naming the asset for each OS, saying `bfc` is bundled, how to install with the scripts and `bfc update --desktop`, how to open a browser-downloaded unsigned app on macOS and Windows, and the GTK 4 and WebKitGTK 6.0 libraries needed on Linux; ADR 0027 exists and ADR 0026 and ADR 0018 link to it.
- AC-10: With bfc vA running and a Desktop app of vA in the install directory, `bfc update` against a fake release vB replaces both: the running `bfc version` and the Desktop app's bundled `bfc version` both print vB, and the output has `updated bfc vA -> vB` and `updated bfc-desktop vA -> vB`.
- AC-11: With no Desktop app in the install directory, `bfc update` updates only `bfc` and does not create the directory; `bfc update --desktop` installs the Desktop app of the target version there, also when `bfc` itself is already current.
- AC-12: When the Desktop archive's SHA-256 does not match `bfc-desktop_checksums.txt`, or the download fails, the installed Desktop app is unchanged, `bfc update` prints why and exits non-zero, and `bfc` itself keeps its update.
- AC-13: `bfc update --desktop` on a platform without a Desktop download (e.g. `linux_arm64`) fails with a message naming the supported platforms and changes nothing; `bfc update --check --json` includes `desktop.installed` and `desktop.version`.
- AC-14: `bfc doctor` with a Desktop app whose bundled `bfc` is at another version than the running `bfc` shows a warning naming both paths and versions and the fix `run bfc update`; with the same version the check passes; with no Desktop app it is skipped.
- AC-15: `install.sh --desktop` (and `BFC_DESKTOP=1`) against the fake release installs `bfc` into its usual place and the Desktop app into `BFC_DESKTOP_DIR`, verified against `bfc-desktop_checksums.txt`; a wrong checksum installs no Desktop app and exits non-zero; without the option the result is the same as today.
- AC-16: `install.ps1` with `BFC_DESKTOP=1` against the fake release installs `bfc.exe` and the Desktop app into `BFC_DESKTOP_DIR` and creates a Start menu shortcut to `bfc-desktop.exe` (skipped in tests by a variable); without it the result is the same as today.
