---
title: Install bfc with one command on Linux, macOS and Windows
labels: [install, release]
---

## Problem

Installing `bfc` without Go takes manual steps today: find the right archive in the latest GitHub release, download it, unpack it and put `bfc` on the `PATH`. `checksums.txt` is there, but people rarely check it by hand. `go install` is a single command, but only for people who have Go 1.27+, and a `bfc` built that way cannot update itself with `bfc update`. A new user should get a working, self-updating `bfc` with one command they copy from the README.

## Who it is for

Developers and teams who want to try BeforeCode or set it up in a repository and do not have Go, or do not want to build it. It also helps maintainers who write onboarding docs: one line per platform.

## How we know it worked

- On a clean Linux or macOS machine, `curl -fsSL https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.sh | sh` installs the latest release. After that `bfc version` prints that release, and `bfc update --check` exits 0.
- On Windows, `irm https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.ps1 | iex` in PowerShell does the same.
- Both scripts check the archive against `checksums.txt` and stop without installing anything when it does not match.
- A specific version and a custom install directory can be chosen.
- The README shows these commands first, before the manual download and `go install`.

## Out of scope

- Package managers (Homebrew, Scoop, winget, apt and others).
- Signing the binaries or the scripts.
- Uninstall scripts.
- Changing the release archives or `bfc update`.
