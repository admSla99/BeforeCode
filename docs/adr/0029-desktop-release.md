# ADR 0029: The release ships the Desktop app with bfc beside it

Date: 2026-12-11. Status: replaced by [ADR 0053](0053-installers-and-updates-for-the-desktop-app.md). Decided by the maintainer in plan bfc-bmqj. Extends ADR 0027 (the Desktop app) and ADR 0018 (`bfc update`). Amended in plan bfc-4z9e (#316) on 2026-12-23: decision 5, a release without a Desktop download updates `bfc` alone.

## Context

The Desktop app (`bfc-desktop`, ADR 0027) was in no release: whoever wanted it had to install Go, Node.js and the Wails CLI and build `desktop/`. It also could not work alone: it runs `bfc … --json` and looked for `bfc` only on `PATH`, so it needed a second install, and nothing kept the two at one version. Merging them into one binary is not an option: Wails needs CGO and, on Linux, GTK and WebKitGTK, and `bfc` must stay one static binary that starts on servers, in CI and in agent containers.

## Decision

1. **Two binaries, one download.** `bfc` stays one static `CGO_ENABLED=0` binary and its archives and `checksums.txt` do not change. Each release also has a Desktop download for the native platforms of GitHub's hosted runners only: `bfc-desktop_<version>_windows_amd64.zip` (`bfc-desktop.exe`, `bfc.exe`), `bfc-desktop_<version>_darwin_arm64.zip` (`bfc-desktop.app`, `bfc`) and `bfc-desktop_<version>_linux_amd64.tar.gz` (`bfc-desktop`, `bfc`), each with `LICENSE` and `README.md`. The bundled `bfc` is the one of the same tag. Their SHA-256 sums are in a separate `checksums-desktop.txt`.
2. **Side by side.** In the download and when installed, `bfc` sits next to `bfc-desktop`, on macOS next to `bfc-desktop.app`. The app runs the `bfc` next to its executable, on macOS also the one beside its bundle, before the one on `PATH` (`desktop/internal/bfccli`). A `bfc` must be a regular file, executable outside Windows. A build from source without a bundled `bfc` still finds the one on `PATH`. The app's version is the version of that `bfc`; it has no version of its own.
3. **The release workflow.** GoReleaser creates the release as a draft (`release.draft: true`) and hands its archives to a `desktop` matrix job on `windows-latest`, `macos-latest` and `ubuntu-latest`, which tests and builds the app, packs it with `desktop/build/release/pack.sh` and uploads it. The script takes `bfc` from the GoReleaser archive and fails unless the bundled `bfc version` prints the tag. A last job writes `checksums-desktop.txt` and publishes the release. When any Desktop build or upload fails, the release stays a draft, which `releases/latest`, `bfc update` and the install scripts do not see.
4. **Installing.** The Desktop app goes into `bfc`'s own directory and shares that `bfc`. `bfc update --desktop` installs it there, and the install scripts do with `BFC_DESKTOP=1` (and `install.sh --desktop`). `bfc update` updates the app whenever it finds `bfc-desktop` next to itself.
5. **Both or neither.** `bfc update` downloads and checks the `bfc` archive and the Desktop archive before it replaces anything, then replaces `bfc` and the app; when the app cannot be replaced, `bfc` is put back. A running app is replaced like `bfc` (ADR 0018): moved aside to `.old`, on Windows too, also the `.app` directory; the new version runs after the app restarts. "Both or neither" holds for a release that has a Desktop download. The Desktop app moves to Electron with its own installer and updates (#316), and from then on a release has none. When `checksums-desktop.txt` is missing from the release, or has no line for the platform, `bfc update` replaces `bfc` alone, leaves the installed app as it is, and prints a note: the app is not updated any more, the new one is on the release page, and the old one may be deleted. On a roll back to such a release, which may be from before the Desktop app, the note says only that the app is unchanged. `bfc update --desktop` without an installed app fails there before it replaces anything and names the release page. A failed download, a wrong checksum, or an archive that is listed but missing still changes neither.
6. **Other platforms.** `windows/arm64`, `darwin/amd64` and `linux/arm64` get no Desktop download. `bfc update --desktop` fails there before downloading anything, and the scripts install `bfc`, then fail; both name the supported platforms and building from `desktop/`. Plain `bfc update` there leaves a hand-built `bfc-desktop` alone.
7. **First start.** Without signing, the scripts and `bfc update` remove the `com.apple.quarantine` attribute from the installed app on macOS, and on Linux check for GTK 4 and WebKitGTK 6.0 (`ldconfig -p`) and print the command that installs them; the app is installed either way.
8. **`bfc doctor` compares versions.** When it starts, the Desktop app adds the absolute path of the `bfc` it uses to `bfc/desktop.json` in the user's config directory (`{"bfc": [...]}`, each path once). `bfc doctor`'s check "Desktop app's bfc" runs `version` for each entry and warns, with the update command for that `bfc`, when it differs from its own; it drops entries whose file is gone without a warning and is skipped with no file or no entries. It has no `--fix`: an update needs the network.

## Considered options

- **One binary that is both `bfc` and the app.** Rejected: CGO and GTK would follow `bfc` onto servers and into containers.
- **All six `bfc` platforms for the Desktop app.** Rejected for now: arm64 runners and cross-compiling with CGO add cost for few users; they can build from `desktop/`.
- **The Desktop sums in `checksums.txt`.** Rejected: its lines and the tools that read it stay as they are.
- **`bfc` inside the `.app` bundle.** Rejected: an installed app shares the terminal's `bfc`, so the download has the same layout as an install.
- **Update `bfc` even when the app fails.** Rejected: the two would drift apart, which is what this decision prevents.
- **Installers, signing, notarization, an update check in the app.** Out of scope.

## Consequences

- A release takes longer: three more runners, and no release is published while one of them fails.
- On macOS an app started from Finder gets a minimal `PATH`; the `bfc` beside the bundle is found regardless.
- `docs/release-checklist.md` adds the manual check: unzip the Windows download on a machine without `bfc` and Go, start the app, open a clone and a plan.
