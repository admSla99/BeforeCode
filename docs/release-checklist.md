# Release checklist

A release is a pushed `v*` tag: `.github/workflows/release.yml` builds the archives and `checksums.txt` with GoReleaser and publishes them. After the workflow is done, check the release by hand. Pre-releases (`v0.3.0-rc.1`) skip step 2, because the scripts and `bfc update` never take them as the latest release.

1. **The release page** lists `bfc_<version>_<os>_<arch>` for linux, darwin and windows on amd64 and arm64 (`.tar.gz`, `.zip` for Windows) and `checksums.txt`, plus `BeforeCode-<version>-windows-x64.exe` with its `.blockmap`, `BeforeCode-linux-x86_64.AppImage`, `BeforeCode-<version>-linux-amd64.deb`, `latest.yml` and `latest-linux.yml`, and no macOS app. A release stuck as a draft means a Desktop job or the check of the packages failed: see the workflow run.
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
4. **The Desktop app** (plan bfc-efwv), on Windows and Linux.
   - With the app of an earlier release (`bfc-desktop`) beside `bfc`, `bfc update` of that release updates `bfc` and leaves it; the new app offers once to remove it.
   - On a Windows machine without `bfc`, as a user without administrator rights, run `BeforeCode-<version>-windows-x64.exe`: the app starts, and `bfc version` in a new terminal prints the new tag.
   - On Linux, start the AppImage and the installed `.deb`. Note whether Chromium's sandbox was on: a process of the app with `--no-sandbox` means it was off.
   - From an earlier release of the app, press the update button: the app restarts on the new version with the last repository open. On Linux do it twice, from the AppImage and from the installed `.deb`: they update in different ways. On Windows do it while a runner works; the runner goes on.

## Before the tag

5. **The demo and the screenshots** (plan bfc-xj1d). When the TUI changed since the last release, run `scripts/demo/record.sh` (Docker and Go; see [scripts/demo/README.md](../scripts/demo/README.md)), look at `docs/assets/demo.gif` and the `screenshot-*.png`, and commit them through a pull request, so the README shows the TUI as released.

## The repository page, by hand

GitHub takes these through its settings page only, not its API.

6. **The social preview.** After a change to the logo or the tagline, render `docs/assets/social-preview.png` again ([docs/assets/README.md](assets/README.md)) and upload it under Settings, General, Social preview. Check it once after the first upload, too.
7. **Reported content** (once). Under Settings, Moderation options, Reported content, allow reports from all users, so that a report under [CODE_OF_CONDUCT.md](../CODE_OF_CONDUCT.md) reaches the maintainer.
