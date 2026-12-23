## Context

ADR 0029 decision 5: `bfc update` downloads the `bfc` archive and the Desktop archive before it replaces anything, and replaces both or neither. `runUpdate` in `cmd/bfc/update.go` does this whenever `DesktopInstalled` finds the app beside `bfc`; `DownloadDesktop` in `internal/update/desktop.go` fails when the release has no `checksums-desktop.txt` (an error that wraps `ErrNoRelease`), or when that file has no line for the platform.

The Electron release will have no `bfc-desktop_*` archive and no `checksums-desktop.txt`. The `bfc` that handles this must be released before it, with the Wails app still in the release.

The tracking issue is #316.

Assumed, not yet grilled: "both or neither" still holds for a release that has a Desktop archive.

## Approach

- `internal/update`: a new error `ErrNoDesktopDownload`, returned by `DownloadDesktop` when `checksums-desktop.txt` is not found, or has no line for the archive of the platform. A failed download, a wrong checksum and an archive that is listed but missing stay the errors they are.
- `cmd/bfc/update.go`: when an installed app meets `ErrNoDesktopDownload`, `bfc update` replaces `bfc` alone, leaves the app and exits 0. It prints a note: the Desktop app beside `bfc` is not updated any more, the new one is on the release page (with its address), and the old one may be deleted. `--json` reports `desktop.updated` as false and gives the note in a new field `note`.
- With `--desktop` and no app installed, the same error fails before anything is replaced and names the release page.
- ADR 0029 gets the amendment in its status line and decision 5.

## Affected areas

- `internal/update/desktop.go`, `internal/update/updatetest` and their tests.
- `cmd/bfc/update.go`, `cmd/bfc/update_desktop_test.go`.
- `docs/adr/0029-*.md`, the section on `bfc update` in `docs/design.md`.

## Out of scope

- The Electron app and the release workflow.
- The install scripts: they come from `main`, so they change with the release that needs it.

## Tasks

- T-1: Return `ErrNoDesktopDownload` from `DownloadDesktop`, update `bfc` alone on it with the note and the `--json` field, fail `--desktop` before anything is replaced, and update ADR 0029 and `docs/design.md`. Tests first.

## Acceptance criteria

- AC-1: With the app installed, `bfc update` to a release without `checksums-desktop.txt` replaces `bfc`, leaves the app's bytes unchanged, prints the note with the release page and exits 0.
- AC-2: The same holds when `checksums-desktop.txt` has no line for the platform.
- AC-3: A wrong checksum, a failed download or a listed archive that is missing still changes neither `bfc` nor the app and exits with an error.
- AC-4: `bfc update --desktop` without an installed app, to a release without a Desktop archive, changes nothing and names the release page.
- AC-5: `bfc update --json` in the case of AC-1 has `desktop.updated` false and the text in `note`.
- AC-6: `bfc update` to a release with a Desktop archive replaces both, as before; the existing tests pass unchanged.
