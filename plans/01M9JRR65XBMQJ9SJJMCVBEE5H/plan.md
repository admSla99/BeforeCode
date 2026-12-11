## Context

The Desktop app (`desktop/`, ADR 0026) is a separate Go module and binary, `bfc-desktop`, built with Wails v3 (Svelte + TypeScript). It reaches plans only by running `bfc … --json` (`desktop/internal/bfccli`), and `bfccli.New` finds `bfc` only with `exec.LookPath("bfc")`. Releases (`.github/workflows/release.yml`, GoReleaser with `.goreleaser.yaml`) build only `bfc`: six archives `bfc_<version>_<os>_<arch>.{tar.gz,zip}` and `checksums.txt`. CI's `desktop` job already builds the app with `wails3 build` on ubuntu-latest, macos-latest and windows-latest (Linux needs `libgtk-4-dev libwebkitgtk-6.0-dev`).

Decided with the maintainer: the two binaries stay separate (ADR 0026 point 5: `bfc` stays one static `CGO_ENABLED=0` binary, Wails needs CGO and GTK on Linux), but the release ships the Desktop app with the `bfc` of the same tag bundled next to it, and the app looks for `bfc` next to its own executable first.

Assumed (not grilled):
- Desktop downloads are built for the architectures of the GitHub-hosted runners only: `windows_amd64`, `darwin_arm64`, `linux_amd64`. Other architectures can build from source.
- Asset names: `bfc-desktop_<version>_windows_amd64.zip` (`bfc-desktop.exe`, `bfc.exe`, `LICENSE`, `README.md`), `bfc-desktop_<version>_darwin_arm64.zip` (`bfc-desktop.app` with `bfc` in `Contents/MacOS/`, `LICENSE`, `README.md`), `bfc-desktop_<version>_linux_amd64.tar.gz` (`bfc-desktop`, `bfc`, `LICENSE`, `README.md`). Their SHA-256 sums go to a separate `bfc-desktop_checksums.txt`, so GoReleaser's `checksums.txt`, which `bfc update`, `install.sh` and `install.ps1` read by exact archive name, is untouched.
- On macOS an app started from Finder gets a minimal `PATH` without `~/.local/bin` or Homebrew, which is one more reason the bundled `bfc` comes first.
- The app is unsigned; the README says how to open it anyway (macOS: right-click → Open or `xattr -dr com.apple.quarantine bfc-desktop.app`; Windows: SmartScreen "Run anyway"). The Linux binary needs GTK 4 and WebKitGTK 6.0 installed.

## Approach

1. **Find `bfc` next to the app.** `bfccli.New` first looks in the directory of `os.Executable()` (symlinks resolved) for `bfc` (`bfc.exe` on Windows) that is a regular, executable file; only when there is none it falls back to `exec.LookPath("bfc")`. The lookup takes the executable's directory and the lookup function as inputs (a small internal `find(dir, lookPath)`), so it is tested with a temporary directory and a fake `PATH` lookup, without changing process state. `ErrNotFound`'s message says it looked next to the app and on `PATH`. On macOS the executable is `bfc-desktop.app/Contents/MacOS/bfc-desktop`, so the same rule finds `Contents/MacOS/bfc`.
2. **Build and attach in the release workflow.** `release.yml` keeps the GoReleaser job as it is and uploads its `dist/*` archives as a workflow artifact. A new job `desktop`, `needs: release`, runs a matrix over ubuntu-latest, macos-latest and windows-latest with the same setup as CI's `desktop` job, runs `go test ./...` in `desktop/`, builds with `wails3 build` (on macOS `wails3 package` for the `.app`), takes `bfc` out of the matching GoReleaser archive from the artifact, puts it next to `bfc-desktop` (or into `Contents/MacOS/`), packs the archive named above and uploads it to the tag's release with `gh release upload`. A final job, `needs: desktop`, computes `bfc-desktop_checksums.txt` over the three archives and uploads it. The packing is a script in `desktop/build/release/` (POSIX sh, run with bash on Windows runners too) so it can be run locally against a `dist/` folder.
3. **Document.** `desktop/README.md` gets a "Download" section (which asset, that `bfc` is inside, the unsigned-app notes, Linux libraries); the root `README.md` links to it from Getting started; ADR 0026's Consequences get a line saying the release bundles `bfc` with the Desktop app and the app prefers it to `PATH`. CLAUDE.md's CI paragraph mentions the new release job.

## Affected areas

- `desktop/internal/bfccli/bfccli.go` and its tests: lookup next to the executable, then `PATH`.
- `.github/workflows/release.yml`: artifact upload from GoReleaser, `desktop` matrix job, checksums job.
- `desktop/build/release/` (new): the packing script.
- `desktop/README.md`, `README.md`, `docs/adr/0026-desktop-review-app.md`, `CLAUDE.md`.

## Out of scope

- One binary that is both `bfc` and the Desktop app; any Wails or CGO dependency in the root `go.mod`.
- Changes to `.goreleaser.yaml`, `checksums.txt`, `internal/update`, `install.sh`, `install.ps1`.
- Code signing, notarization, installers (MSIX, NSIS, DMG, AppImage, deb/rpm), auto-update of the Desktop app.
- Desktop builds for `windows_arm64`, `darwin_amd64`, `linux_arm64`.
- New features of the Desktop app or a configurable `bfc` path in its settings.

## Tasks

- T-1: In `desktop/internal/bfccli`, find `bfc` (`bfc.exe` on Windows) in the directory of the running executable first and on `PATH` second, through a testable `find(dir, lookPath)`; update `ErrNotFound`'s message and the tests.
- T-2: Add the packing script in `desktop/build/release/` that, given the tag, the OS, the built app and a `dist/` folder with the GoReleaser archives, writes the Desktop archive with `bfc` bundled as described in Context.
- T-3: Extend `.github/workflows/release.yml`: upload GoReleaser's `dist/` as an artifact, add the `desktop` matrix job that tests, builds, packs with the script and uploads with `gh release upload`, and a job that uploads `bfc-desktop_checksums.txt`.
- T-4: Document the download in `desktop/README.md` and `README.md`, add the consequence to ADR 0026 and the release job to CLAUDE.md's CI paragraph.

## Acceptance criteria

- AC-1: With a `bfc` (`bfc.exe` on Windows) in the same directory as the running `bfc-desktop`, the app runs that `bfc` even when another `bfc` is on `PATH`; a unit test shows `find` returns the file next to the executable.
- AC-2: With no `bfc` next to the executable, the app uses the `bfc` on `PATH`; with neither, `bfccli.New` returns `ErrNotFound` and the window shows a message that says `bfc` was looked for next to the app and on `PATH`. Unit tests cover both.
- AC-3: A directory named `bfc`, or (outside Windows) a `bfc` file without the executable bit, next to the executable is skipped and the `PATH` lookup is used; a unit test covers it.
- AC-4: Run locally on a `dist/` folder with GoReleaser archives of tag `v9.9.9`, the packing script writes `bfc-desktop_9.9.9_linux_amd64.tar.gz` containing `bfc-desktop`, `bfc`, `LICENSE` and `README.md`, and the `bfc` in it is the one from `bfc_9.9.9_linux_amd64.tar.gz` (same SHA-256).
- AC-5: After pushing a `v*` tag, the GitHub release has the six `bfc_*` archives and `checksums.txt` exactly as before, plus `bfc-desktop_<version>_windows_amd64.zip`, `bfc-desktop_<version>_darwin_arm64.zip`, `bfc-desktop_<version>_linux_amd64.tar.gz` and `bfc-desktop_checksums.txt`, whose lines match the SHA-256 of the three Desktop archives.
- AC-6: On the macOS download, `bfc-desktop.app/Contents/MacOS/bfc` exists, and `Contents/MacOS/bfc version` prints `bfc v<tag>`; on Windows and Linux the bundled `bfc version` prints the same tag.
- AC-7: On a Windows machine without `bfc` on `PATH` and without Go, unzipping the Windows download and starting `bfc-desktop.exe` lets the user open a clone, see its plans and open one, with no "bfc was not found" message.
- AC-8: `go test ./...` and `golangci-lint run` pass in the root module and in `desktop/`, and `go.mod` in the root has no Wails dependency.
- AC-9: `desktop/README.md` has a Download section naming the asset for each OS, saying `bfc` is bundled, how to open the unsigned app on macOS and Windows, and the GTK 4 and WebKitGTK 6.0 libraries needed on Linux; ADR 0026's Consequences mention the bundled `bfc`.
