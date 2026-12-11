---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T17:14:17Z
agent: claude-code
task: T-2
done: true
---

Packing script desktop/build/release/pack.sh writes the Desktop download with the tag's bfc beside the app

## Changed
desktop/build/release/pack.sh (POSIX sh, executable): pack.sh <tag> <goos> <app> <dist> [<out>]. goos windows|darwin|linux maps to windows_amd64 (zip), darwin_arm64 (zip), linux_amd64 (tar.gz); other platforms are refused naming the three. Takes bfc/bfc.exe, LICENSE, README.md from dist/bfc_<version>_<goos>_<arch>.<ext>, copies the app (bfc-desktop.exe, bfc-desktop.app dir, bfc-desktop) beside it, runs the bundled `bfc version` and fails unless it prints "bfc <tag>", then writes bfc-desktop_<version>_<goos>_<arch>.<ext> into <out> (default <dist>) and prints its path. tar goes through stdin/stdout (GNU tar reads C:\ as a host); zip via ditto (macOS), zip, or bsdtar (System32\tar.exe on Windows); unzip or bsdtar to read the Windows bfc zip. Tests in desktop/build/release/pack_test.go with testdata/fakebfc. Commit 00cf063.

## Acceptance criteria
AC-4: covered by TestPackBundlesBfc/linux (top-level names, same SHA-256) and TestPackRefusesAnotherVersion.
AC-6: script side covered (TestPackBundlesBfc/darwin: bfc beside bfc-desktop.app; version check); the runner side is T-3.

## Tests
desktop: go vet, go test ./build/release (all three targets pass on Windows with Git Bash), golangci-lint no issues. Not run on Linux/macOS locally; CI's desktop job runs go test ./... there.

## Left
none. For T-3: call it from bash with working-directory desktop, e.g. `sh build/release/pack.sh "$TAG" <goos> bin/bfc-desktop[.exe|.app] ../dist`.

## Questions
none
