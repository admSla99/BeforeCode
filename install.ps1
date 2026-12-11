# Install bfc (BeforeCode) on Windows from a GitHub release:
#
#   irm https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.ps1 | iex
#
# It downloads the release zip for this architecture, checks it against the
# release's checksums.txt and puts bfc.exe into %LOCALAPPDATA%\Programs\bfc,
# which it adds to the user Path. It needs no admin rights and never calls
# the GitHub API. It runs in Windows PowerShell 5.1 and PowerShell 7.
# With BFC_DESKTOP=1 it also installs the Desktop app, bfc-desktop.exe, of
# the same release next to bfc.exe, checked against checksums-desktop.txt
# (ADR 0027).
#
# Options, as environment variables:
#   BFC_VERSION      release tag to install, e.g. v0.1.5; default: latest
#   BFC_INSTALL_DIR  directory for bfc.exe; default: %LOCALAPPDATA%\Programs\bfc
#   BFC_DESKTOP      1 also installs the Desktop app
#   BFC_SKIP_PATH    1 leaves the user Path as it is
#   BFC_BASE_URL     repository URL; default: https://github.com/admSla99/BeforeCode

# The script block keeps the variables and preferences out of the caller's
# session, which matters under `iex`. Errors are thrown, never `exit`, so a
# failure under `iex` does not close the caller's window.
& {
    Set-StrictMode -Version 2
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # Invoke-WebRequest is slow with a progress bar in 5.1

    $baseUrl = $env:BFC_BASE_URL
    if (-not $baseUrl) { $baseUrl = 'https://github.com/admSla99/BeforeCode' }
    $baseUrl = $baseUrl.TrimEnd('/')
    $releases = "$baseUrl/releases"

    # Windows PowerShell 5.1 may not offer TLS 1.2 by default; GitHub needs it.
    try {
        [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    } catch {}

    # 1. The architecture, named as in the release archives. A 32-bit
    # PowerShell on 64-bit Windows reports x86 and the real one in
    # PROCESSOR_ARCHITEW6432.
    $machine = $env:PROCESSOR_ARCHITEW6432
    if (-not $machine) { $machine = $env:PROCESSOR_ARCHITECTURE }
    switch ($machine) {
        'AMD64' { $arch = 'amd64' }
        'ARM64' { $arch = 'arm64' }
        default { throw "install.ps1: no bfc for Windows on the architecture $machine; see $releases" }
    }

    $installDir = $env:BFC_INSTALL_DIR
    if (-not $installDir) {
        if (-not $env:LOCALAPPDATA) { throw 'install.ps1: LOCALAPPDATA is not set; set BFC_INSTALL_DIR' }
        $installDir = Join-Path $env:LOCALAPPDATA 'Programs\bfc'
    }

    # 2. The tag: BFC_VERSION, or the latest release from the redirect of
    # <releases>/latest, which is read without following it.
    $tag = $env:BFC_VERSION
    if ($tag) {
        if (-not $tag.StartsWith('v')) { $tag = "v$tag" }
    } else {
        $request = [System.Net.HttpWebRequest]::Create("$releases/latest")
        $request.AllowAutoRedirect = $false
        $request.UserAgent = 'bfc-install'
        $response = $null
        try {
            $response = $request.GetResponse()
        } catch {
            $e = $_.Exception
            while ($e -and -not ($e -is [System.Net.WebException])) { $e = $e.InnerException }
            if ($e -and $e.Response) { $response = $e.Response }
            else { throw "install.ps1: could not look up the latest release at $releases/latest`: $($_.Exception.Message)" }
        }
        $location = $response.Headers['Location']
        $response.Close()
        if (-not $location -or $location -notmatch '/releases/tag/([^/?#]+)$') {
            throw "install.ps1: could not find the latest release: $releases/latest does not redirect to a release"
        }
        $tag = $Matches[1]
        if ($tag -notmatch '^v[0-9]') { throw "install.ps1: the latest release has the tag $tag, which is not a version" }
        if ($tag.Contains('-')) {
            throw "install.ps1: the latest release points to the pre-release $tag; install it with `$env:BFC_VERSION = '$tag'"
        }
    }

    $archive = "bfc_$($tag.Substring(1))_windows_$arch.zip"
    $downloadUrl = "$releases/download/$tag"

    # 3. Download into a new temporary directory, removed at the end.
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("bfc-install-" + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    try {
        Write-Host "Installing bfc $tag for windows/$arch from $releases"
        $checksums = Join-Path $tmp 'checksums.txt'
        try {
            Invoke-WebRequest -UseBasicParsing -Uri "$downloadUrl/checksums.txt" -OutFile $checksums
        } catch {
            throw "install.ps1: could not download checksums.txt of $tag; is $tag a release? See $releases"
        }
        $zip = Join-Path $tmp $archive
        try {
            Invoke-WebRequest -UseBasicParsing -Uri "$downloadUrl/$archive" -OutFile $zip
        } catch {
            throw "install.ps1: release $tag has no archive $archive for windows/$arch; see $releases/tag/$tag"
        }

        # 4. Check the archive against checksums.txt before installing anything.
        $expected = $null
        foreach ($line in Get-Content -LiteralPath $checksums) {
            $fields = $line -split '\s+'
            if ($fields.Count -ge 2 -and $fields[1] -eq $archive) { $expected = $fields[0].ToLowerInvariant(); break }
        }
        if (-not $expected) { throw "install.ps1: checksums.txt of $tag has no line for $archive; nothing was installed" }
        # .NET, not Get-FileHash: Windows PowerShell 5.1 started from
        # PowerShell 7 inherits its PSModulePath and cannot load Get-FileHash.
        $sha = [Security.Cryptography.SHA256]::Create()
        $stream = [IO.File]::OpenRead($zip)
        try {
            $actual = ([BitConverter]::ToString($sha.ComputeHash($stream)) -replace '-', '').ToLowerInvariant()
        } finally {
            $stream.Dispose()
            $sha.Dispose()
        }
        if ($actual -ne $expected) {
            throw "install.ps1: checksum mismatch for $archive`: checksums.txt says $expected, the download has $actual; nothing was installed"
        }

        # 5. Extract only bfc.exe and move it into place. A running bfc.exe
        # cannot be overwritten but can be renamed, so the old one is moved
        # aside first and put back when the move fails.
        Add-Type -AssemblyName System.IO.Compression.FileSystem
        $newExe = Join-Path $tmp 'bfc.exe'
        $reader = [IO.Compression.ZipFile]::OpenRead($zip)
        try {
            $entry = $reader.Entries | Where-Object { $_.FullName -eq 'bfc.exe' } | Select-Object -First 1
            if (-not $entry) { throw "install.ps1: $archive holds no bfc.exe" }
            [IO.Compression.ZipFileExtensions]::ExtractToFile($entry, $newExe, $true)
        } finally {
            $reader.Dispose()
        }

        New-Item -ItemType Directory -Force -Path $installDir | Out-Null
        $target = Join-Path $installDir 'bfc.exe'
        $old = "$target.old"
        if (Test-Path -LiteralPath $old) { Remove-Item -LiteralPath $old -Force -ErrorAction SilentlyContinue }
        $movedAside = $false
        if (Test-Path -LiteralPath $target) {
            Move-Item -LiteralPath $target -Destination $old -Force
            $movedAside = $true
        }
        try {
            Move-Item -LiteralPath $newExe -Destination $target -Force
        } catch {
            if ($movedAside) { Move-Item -LiteralPath $old -Destination $target -Force }
            throw "install.ps1: could not write $target`: $($_.Exception.Message)"
        }
        if ($movedAside) { Remove-Item -LiteralPath $old -Force -ErrorAction SilentlyContinue }

        # 6. Report the installed version.
        Write-Host "Installed $target"
        try { & $target version } catch { Write-Host "($target version did not run: $($_.Exception.Message))" }

        # 7. The Desktop app of the same release, next to bfc.exe.
        if ($env:BFC_DESKTOP -eq '1') {
            if ($arch -ne 'amd64') {
                throw "install.ps1: no Desktop app download for windows/$arch (bfc is installed): the Desktop app is released for windows/amd64, darwin/arm64 and linux/amd64; build it from desktop/ as desktop/README.md says"
            }
            $desktopArchive = "bfc-desktop_$($tag.Substring(1))_windows_$arch.zip"
            Write-Host "Installing the Desktop app $tag for windows/$arch"
            $desktopSums = Join-Path $tmp 'checksums-desktop.txt'
            try {
                Invoke-WebRequest -UseBasicParsing -Uri "$downloadUrl/checksums-desktop.txt" -OutFile $desktopSums
            } catch {
                throw "install.ps1: could not download checksums-desktop.txt of $tag; no Desktop app was installed"
            }
            $desktopZip = Join-Path $tmp $desktopArchive
            try {
                Invoke-WebRequest -UseBasicParsing -Uri "$downloadUrl/$desktopArchive" -OutFile $desktopZip
            } catch {
                throw "install.ps1: release $tag has no Desktop archive $desktopArchive; no Desktop app was installed"
            }
            $expected = $null
            foreach ($line in Get-Content -LiteralPath $desktopSums) {
                $fields = $line -split '\s+'
                if ($fields.Count -ge 2 -and $fields[1] -eq $desktopArchive) { $expected = $fields[0].ToLowerInvariant(); break }
            }
            if (-not $expected) { throw "install.ps1: checksums-desktop.txt of $tag has no line for $desktopArchive; no Desktop app was installed" }
            $sha = [Security.Cryptography.SHA256]::Create()
            $stream = [IO.File]::OpenRead($desktopZip)
            try {
                $actual = ([BitConverter]::ToString($sha.ComputeHash($stream)) -replace '-', '').ToLowerInvariant()
            } finally {
                $stream.Dispose()
                $sha.Dispose()
            }
            if ($actual -ne $expected) {
                throw "install.ps1: checksum mismatch for $desktopArchive`: checksums-desktop.txt says $expected, the download has $actual; no Desktop app was installed"
            }
            $newApp = Join-Path $tmp 'bfc-desktop.exe'
            $reader = [IO.Compression.ZipFile]::OpenRead($desktopZip)
            try {
                $entry = $reader.Entries | Where-Object { $_.FullName -eq 'bfc-desktop.exe' } | Select-Object -First 1
                if (-not $entry) { throw "install.ps1: $desktopArchive holds no bfc-desktop.exe" }
                [IO.Compression.ZipFileExtensions]::ExtractToFile($entry, $newApp, $true)
            } finally {
                $reader.Dispose()
            }
            # A running bfc-desktop.exe is moved aside like bfc.exe.
            $appTarget = Join-Path $installDir 'bfc-desktop.exe'
            $appOld = "$appTarget.old"
            if (Test-Path -LiteralPath $appOld) { Remove-Item -LiteralPath $appOld -Force -ErrorAction SilentlyContinue }
            $appAside = $false
            if (Test-Path -LiteralPath $appTarget) {
                Move-Item -LiteralPath $appTarget -Destination $appOld -Force
                $appAside = $true
            }
            try {
                Move-Item -LiteralPath $newApp -Destination $appTarget -Force
            } catch {
                if ($appAside) { Move-Item -LiteralPath $appOld -Destination $appTarget -Force }
                throw "install.ps1: could not write $appTarget`: $($_.Exception.Message)"
            }
            if ($appAside) { Remove-Item -LiteralPath $appOld -Force -ErrorAction SilentlyContinue }
            Write-Host "Installed $appTarget"
        }
    } finally {
        Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
    }

    # 8. Put the directory on the user Path.

    $norm = { param($p) $p.Trim().TrimEnd('\').ToLowerInvariant() }
    $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment')
    $userPath = ''
    if ($key) {
        $userPath = [string]$key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
        $key.Close()
    }
    $entries = @($userPath -split ';' | Where-Object { $_ } | ForEach-Object { & $norm ([Environment]::ExpandEnvironmentVariables($_)) })
    if ($entries -contains (& $norm $installDir)) {
        return
    }
    if ($env:BFC_SKIP_PATH -eq '1') {
        Write-Host ""
        Write-Host "$installDir is not in your user Path, and BFC_SKIP_PATH=1 leaves it as it is. Add it with:"
        Write-Host "  [Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ';$installDir', 'User')"
        return
    }
    # Written to HKCU\Environment directly, keeping the value's kind, so
    # entries such as %USERPROFILE%\bin stay unexpanded.
    $key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Environment')
    try {
        $kind = [Microsoft.Win32.RegistryValueKind]::ExpandString
        if ($userPath) { $kind = $key.GetValueKind('Path') }
        $newPath = if ($userPath) { $userPath.TrimEnd(';') + ';' + $installDir } else { $installDir }
        $key.SetValue('Path', $newPath, $kind)
    } finally {
        $key.Close()
    }
    # Setting and removing a user variable through .NET tells running
    # programs, such as Explorer, that the environment changed.
    $notify = 'BFC_INSTALL_' + [Guid]::NewGuid().ToString('N')
    [Environment]::SetEnvironmentVariable($notify, '1', 'User')
    [Environment]::SetEnvironmentVariable($notify, $null, 'User')
    $env:Path = "$env:Path;$installDir"
    Write-Host ""
    Write-Host "Added $installDir to your user Path. Open a new terminal to use bfc there."
}
