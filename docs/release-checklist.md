# Release checklist

A release is a pushed `v*` tag: `.github/workflows/release.yml` builds the archives and `checksums.txt` with GoReleaser and publishes them. After the workflow is done, check the release by hand. Pre-releases (`v0.3.0-rc.1`) skip step 2, because the scripts and `bfc update` never take them as the latest release.

1. **The release page** lists `bfc_<version>_<os>_<arch>` for linux, darwin and windows on amd64 and arm64 (`.tar.gz`, `.zip` for Windows) and `checksums.txt`, plus `bfc-desktop_<version>_windows_amd64.zip`, `bfc-desktop_<version>_darwin_arm64.zip`, `bfc-desktop_<version>_linux_amd64.tar.gz` and `checksums-desktop.txt` (ADR 0029). A release stuck as a draft means a Desktop job failed: see the workflow run.
2. **The install scripts against the real latest release** (plan bfc-7eck, AC-12). On a Linux or macOS machine without `bfc`:

   ```
   curl -fsSL https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.sh | sh
   ~/.local/bin/bfc version        # prints the new tag
   ~/.local/bin/bfc update --check # exits 0
   ```

   On Windows, in PowerShell, without `BFC_SKIP_PATH`:

   ```
   irm https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.ps1 | iex
   ```

   Then, in a new terminal: `bfc version` prints the new tag, `bfc update --check` exits 0, and `%LOCALAPPDATA%\Programs\bfc` is in the user `Path` once (`[Environment]::GetEnvironmentVariable('Path', 'User')`), with the other entries unchanged. Running the script a second time adds nothing to the `Path`.
3. **`bfc update`** from the previous release installs the new one: `bfc update` prints `updated bfc <old> -> <new>`.
4. **The Desktop app** (plan bfc-bmqj, AC-7). On a Windows machine without `bfc` on `PATH` and without Go, unzip `bfc-desktop_<version>_windows_amd64.zip` and start `bfc-desktop.exe`: open a clone, see its plans and open one, with no "bfc was not found" message. With `bfc` of the previous release installed, `bfc update --desktop` installs the app next to it.

## Before the tag

5. **The demo and the screenshots** (plan bfc-xj1d). When the TUI changed since the last release, run `scripts/demo/record.sh` (Docker and Go; see [scripts/demo/README.md](../scripts/demo/README.md)), look at `docs/assets/demo.gif` and the `screenshot-*.png`, and commit them through a pull request, so the README shows the TUI as released.

## The repository page, by hand

GitHub takes these through its settings page only, not its API.

6. **The social preview.** After a change to the logo or the tagline, render `docs/assets/social-preview.png` again ([docs/assets/README.md](assets/README.md)) and upload it under Settings, General, Social preview. Check it once after the first upload, too.
7. **Reported content** (once). Under Settings, Moderation options, Reported content, allow reports from all users, so that a report under [CODE_OF_CONDUCT.md](../CODE_OF_CONDUCT.md) reaches the maintainer.
