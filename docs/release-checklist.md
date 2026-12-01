# Release checklist

A release is a pushed `v*` tag: `.github/workflows/release.yml` builds the archives and `checksums.txt` with GoReleaser and publishes them. After the workflow is done, check the release by hand. Pre-releases (`v0.3.0-rc.1`) skip step 2, because the scripts and `bfc update` never take them as the latest release.

1. **The release page** lists `bfc_<version>_<os>_<arch>` for linux, darwin and windows on amd64 and arm64 (`.tar.gz`, `.zip` for Windows) and `checksums.txt`.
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
