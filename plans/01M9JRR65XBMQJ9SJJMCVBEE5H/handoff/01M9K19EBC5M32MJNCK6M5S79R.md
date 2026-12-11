---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T17:09:23Z
agent: claude-code
task: T-1
done: true
---

bfccli.New finds bfc next to the app (and beside the macOS .app bundle) before PATH

## Changed
desktop/internal/bfccli/bfccli.go: find(exe, goos, lookPath) looks in the executable's directory (symlinks resolved), on darwin also beside X.app when exe is X.app/Contents/MacOS/…, then lookPath("bfc"). A candidate must be a regular file; the executable-bit check asks the host file system (runtime.GOOS). ErrNotFound reads "bfc was not found next to the app or on PATH"; New wraps it with "looked in <dirs>, PATH" and returns a Runner whose NotFound field Run/Stream return. internal/service Bfc() shows that error text in the window. Commit ee9af11.

## Acceptance criteria
AC-1: covered by TestFindNextToTheExecutable, TestFindBesideTheAppBundle, TestFindPrefersTheExecutablesDirectory.
AC-2: covered by TestFindOnPath, TestFindNowhere, TestRunReportsWhereNewLooked, TestBfcStatus (service).
AC-3: covered by TestFindSkipsADirectory, TestFindSkipsANonExecutableFile (skipped on Windows).

## Tests
desktop: go test ./... pass; golangci-lint run --config ../.golangci.yml ./... no issues.

## Left
none

## Questions
none
