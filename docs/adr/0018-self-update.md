# ADR 0018: bfc updates itself from GitHub's release pages, without the GitHub API

Date: 2026-11-29. Status: accepted. Decided by the maintainer in the Grill of plan bfc-4a0h.

## Context

`bfc` was updated by hand: open the latest release, download the archive, check it against `checksums.txt`, unpack it and replace the binary. The instructions agents follow (`bfc prime`), the skills and the data format all ship in the binary, so an old `bfc` gives agents old instructions and refuses a plans ref whose `format-version` a newer `bfc` migrated. ADR 0015 says `bfc` never calls the GitHub API.

## Decision

- **Command.** `bfc update [<version>] [--check] [--json]` installs the latest release, or exactly `<version>`, in place of the running binary. `--check` only reports, with exit code 0 (latest), 1 (a newer release exists) or 2 (the lookup failed or the version cannot be compared). `bfc --version` and `bfc version --json` print the version.
- **Lookup without the API.** The latest release is the tag that `https://github.com/admSla99/BeforeCode/releases/latest` redirects to (`/releases/tag/<tag>`), read from the `Location` header without following it. Assets come from `/releases/download/<tag>/<file>`, as GoReleaser names them (`.goreleaser.yaml`). No token, no API rate limit, and ADR 0015's rule stays without exceptions. `bfc` requests no other path.
- **Override.** The variable `BFC_RELEASES_URL` replaces the base URL, for tests (a local fake release server, `internal/update/updatetest`) and mirrors.
- **Verification.** The archive's SHA-256 must match its line in the release's `checksums.txt`; a missing line or a mismatch stops before anything is replaced. No signing beyond that.
- **In-place replacement.** The new binary is written next to the old one, the old one is renamed to `<binary>.old`, the new one renamed into its place, and the old one is put back when a step fails. Windows lets a running `.exe` be renamed but not overwritten or deleted, so `.old` is removed best-effort and a later `bfc update` removes a leftover first. Both renames stay in one directory, so on one filesystem.
- **Versions.** `releases/latest` never points to a pre-release, and `bfc update` refuses one there; a pre-release or an older release is installed only when named (roll back). The installed version is compared with `golang.org/x/mod/semver`.
- **Who may run it.** A `dev` build (from source or `go install`, which set no version) is not replaced; `bfc update` prints the `go install …@latest` line instead. Installing refuses inside an agent, like a Gate (ADR 0011): an agent replacing the tool it runs is a surprise. `--check` works for agents and scripts.
- **Only when asked.** No command but `bfc update` looks for a release: no background check, nothing in the TUI or `bfc doctor`. `bfc doctor` reports a plans ref with a newer `format-version` without the network and names `bfc update` as the fix.

## Considered options

- **The GitHub REST API** (`/repos/…/releases/latest`). Rejected: it needs an exception to ADR 0015, has a rate limit without a token, and gives nothing the redirect does not.
- **A self-update library.** Rejected: the standard library covers HTTP, `tar.gz`, `zip` and SHA-256, and one more dependency in the binary is not worth it.
- **An automatic check**, such as once a day with a notice in the TUI. Rejected for now: it slows commands, needs a way to turn it off, and makes requests the user did not ask for.
- **`--force` to replace a `dev` build.** Asked in the Grill; left out of the approved plan. A `go install` build is updated with `go install`.

## Consequences

- A `bfc` installed by a package manager would be replaced behind its back; package managers are out of scope, and such a `bfc` should be updated by its manager.
- A roll back to a release older than the plans ref's `format-version` succeeds; that `bfc` then refuses to write the ref, and `bfc doctor` says so.
- After an update on Windows, `bfc.exe.old` stays next to the binary until the next update.
- ADR 0029 extends `bfc update` to the Desktop app next to `bfc` (`--desktop`, `checksums-desktop.txt`, both replaced or neither). [ADR 0053](0053-installers-and-updates-for-the-desktop-app.md) replaces that: `bfc update` replaces only `bfc`.
