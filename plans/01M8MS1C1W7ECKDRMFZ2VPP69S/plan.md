## Context

Today `bfc` is installed without Go by downloading a release archive by hand (README "Install"). The other way is `go install`, which needs Go 1.27+ and gives a `bfc` that `bfc update` does not replace. This plan adds two install scripts at the repository root, `install.sh` (Linux, macOS) and `install.ps1` (Windows). People run them with one command straight from `main`:

- `curl -fsSL https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.sh | sh`
- `irm https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.ps1 | iex`

Facts the scripts rely on (see `.goreleaser.yaml` and `internal/update/update.go`):
- Archives are named `bfc_<version without v>_<os>_<arch>.tar.gz` (`.zip` on Windows), for linux, darwin and windows and for amd64 and arm64. Each contains `bfc` or `bfc.exe`, `LICENSE` and `README.md`.
- `checksums.txt` in each release has `<sha256>  <archive name>` lines.
- `bfc update` finds the latest release from the redirect of `https://github.com/admSla99/BeforeCode/releases/latest` to `/releases/tag/<tag>`, without the GitHub API. The scripts do the same, so they are not rate-limited and need no token.
- A `bfc` installed from a release archive updates itself with `bfc update`.

Decisions from the author:
- **Install directory**: a user directory without sudo or admin rights by default: `~/.local/bin` on Linux and macOS, `%LOCALAPPDATA%\Programs\bfc` on Windows. `bfc update` can then replace the binary without elevated rights.
- **PATH**: `install.ps1` adds the install directory to the user `Path` (HKCU, no admin) when it is missing. `install.sh` never edits shell profiles; it prints the `export PATH=...` line to add when the directory is not on `PATH`.

Assumed (not asked; the author may change them before approving):
- Options are environment variables, because `curl | sh` and `irm | iex` cannot pass arguments easily: `BFC_VERSION` (a tag such as `v0.1.5`; default latest), `BFC_INSTALL_DIR` (overrides the default directory) and `BFC_BASE_URL` (default `https://github.com/admSla99/BeforeCode`, used by the tests to point at a local server). `install.sh` also accepts `--version <tag>` and `--dir <path>` when it is run as a file.
- `install.sh` is POSIX `sh` (no bashisms). It uses `curl`, or `wget` when `curl` is missing, plus `tar`, and `sha256sum`, or `shasum -a 256` on macOS. It stops with a clear message when one is missing.
- Running a script again over an existing `bfc` replaces it with the requested version.

## Approach

Each script follows the steps of `bfc update`:
1. Detect the OS and architecture. Linux and Darwin map to `linux`/`darwin`, and `x86_64`/`amd64` and `aarch64`/`arm64` map to `amd64`/`arm64`. On Windows, `PROCESSOR_ARCHITECTURE` is AMD64 or ARM64. Anything else stops with a message that names the release page.
2. Resolve the tag: `BFC_VERSION`, or the latest release from the redirect. A pre-release is refused as latest, like `Latest` in `internal/update`.
3. Download `checksums.txt` and the archive into a new temporary directory, which is removed on exit.
4. Check the archive's SHA-256 against its line in `checksums.txt`. On a mismatch or a missing line, stop with a non-zero exit before anything is installed.
5. Extract only the binary, write it into the install directory (created if missing), and make it executable on Unix.
6. Print the installed version (`bfc version`) and, when needed, the PATH note (Unix) or the PATH change (Windows).

The scripts are tested from Go so they run in normal CI with no network. A test builds a fake release (archives that contain a tiny `bfc` script or binary, and `checksums.txt`) and serves it with `httptest`, including the `/releases/latest` redirect. It runs the script with `BFC_BASE_URL` pointing at the server and `BFC_INSTALL_DIR` in `t.TempDir()`. The `sh` tests run on Linux and macOS and the PowerShell tests on Windows (skipped when `sh` or `pwsh`/`powershell` is missing). Like the rest of the repository, the tests run with `t.Parallel()` and pass everything through the command's environment, never `t.Setenv`. The real end-to-end check against GitHub is a manual step in the release checklist, not a unit test.

## Affected areas

- New: `install.sh`, `install.ps1` at the repository root.
- New: `internal/install/` with Go tests only (`install_test.go`, plus a fake-release helper), so `go test ./...` covers the scripts.
- `.gitattributes`: keep `install.sh` LF. `install.ps1` must also work with LF.
- `.github/workflows/ci.yml`: run `shellcheck install.sh` on Linux. The Go tests already run on all three systems.
- `README.md`: the "Install" section shows the two one-line commands first, then the manual download and `go install`. It explains `BFC_VERSION` and `BFC_INSTALL_DIR`.
- `docs/design.md`: a short note on installation, if it describes distribution.

## Out of scope

- Package managers: Homebrew, Scoop, winget, apt, AUR.
- Signing the binaries or the scripts, or checking signatures beyond `checksums.txt`.
- Uninstall scripts.
- Changing the release archives, `.goreleaser.yaml` or `bfc update`.
- Editing shell profiles (`.bashrc`, `.zshrc`, `.profile`) from `install.sh`.
- Installing pre-releases as "latest"; they can still be installed with `BFC_VERSION`.

## Tasks

- T-1: Test harness: a Go helper in `internal/install` that builds a fake release (tar.gz and zip archives for the host OS and arch, `checksums.txt`) and serves it with `httptest`, with `/releases/latest` redirecting to `/releases/tag/<tag>`. Also a helper that runs a script with a given environment and returns its exit code and output. Test first.
- T-2: `install.sh`: POSIX sh that detects OS and arch, resolves the tag, downloads, checks the SHA-256, installs into `~/.local/bin` or `BFC_INSTALL_DIR`, supports `BFC_VERSION`, `--version` and `--dir`, and prints the PATH hint. Tests against the fake release cover success, a pinned version, a bad checksum, a missing archive and an unsupported arch. Also `shellcheck` in CI and LF in `.gitattributes`.
- T-3: `install.ps1`: the same for Windows PowerShell 5.1 and PowerShell 7. It installs into `%LOCALAPPDATA%\Programs\bfc` or `BFC_INSTALL_DIR`, supports `BFC_VERSION`, and adds the directory to the user `Path` when it is missing. The tests set `BFC_SKIP_PATH=1` so they never change the machine's `Path`. Tests cover success, a pinned version and a bad checksum.
- T-4: Docs: the README "Install" section with the one-line commands first and the environment variables, a note in `docs/design.md` if it covers distribution, and a manual release-checklist step that runs both one-liners against the real latest release.

## Acceptance criteria

- AC-1: Against the fake release, `sh install.sh` with `BFC_INSTALL_DIR=<tmp>` exits 0 and leaves `<tmp>/bfc` executable, containing exactly the binary from the latest release's archive for the host OS and arch.
- AC-2: With `BFC_VERSION=v0.1.0` (or `--version v0.1.0`), `install.sh` installs the binary from that release, not from the latest one.
- AC-3: When the archive's SHA-256 does not match `checksums.txt`, or `checksums.txt` has no line for it, `install.sh` exits non-zero with a message that names the archive, and leaves no `bfc` in the install directory.
- AC-4: When the release has no archive for the detected OS and arch, or the arch is unsupported, `install.sh` exits non-zero and names the OS, the arch and the release page.
- AC-5: Without `BFC_INSTALL_DIR`, `install.sh` installs into `$HOME/.local/bin`, creating it if missing. When that directory is not on `PATH`, it prints an `export PATH=...` line and changes no file outside the install directory.
- AC-6: `install.sh` runs under a POSIX `sh` (dash on Linux), and `shellcheck install.sh` reports nothing in CI.
- AC-7: On Windows, against the fake release, `install.ps1` with `BFC_INSTALL_DIR=<tmp>` exits 0 and leaves `<tmp>\bfc.exe` equal to the binary in the latest release's zip. With `BFC_VERSION`, it installs that release.
- AC-8: When the checksum does not match, `install.ps1` fails with a message that names the archive and leaves no `bfc.exe` in the install directory.
- AC-9: Without `BFC_INSTALL_DIR`, `install.ps1` installs into `%LOCALAPPDATA%\Programs\bfc`. When that directory is not in the user `Path`, it adds it there (HKCU) unless `BFC_SKIP_PATH=1`, and it never asks for admin rights.
- AC-10: Neither script calls the GitHub API (`api.github.com`). The latest release comes from the `/releases/latest` redirect, and a redirect to a pre-release tag is refused.
- AC-11: The README "Install" section shows the `curl … | sh` and `irm … | iex` commands before the manual download and `go install`, and documents `BFC_VERSION` and `BFC_INSTALL_DIR`.
- AC-12: A `bfc` installed by either script from a real release reports that release with `bfc version`, and `bfc update --check` exits 0 right after installation (checked manually in the release checklist).
