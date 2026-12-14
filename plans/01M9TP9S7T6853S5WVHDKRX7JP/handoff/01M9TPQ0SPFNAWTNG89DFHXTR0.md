---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-14T16:38:29Z
agent: claude-code
task: T-1
done: true
---

bfccli starts every bfc call without a console window on Windows; build and tests pass

## Changed
Commit 81d099b on bfc-6853-desktop-app-opens-no-console-window-for-bfc-on (pushed):
- desktop/internal/bfccli/bfccli.go: command(ctx, path, dir, args...) sets Dir and calls hideConsole; Run and Stream use it.
- desktop/internal/bfccli/console_windows.go: hideConsole sets SysProcAttr{HideWindow: true, CreationFlags: CREATE_NO_WINDOW 0x08000000}.
- desktop/internal/bfccli/console_other.go (!windows): no-op.
- desktop/internal/bfccli/console_windows_test.go: TestCommandHidesConsole.

## Acceptance criteria
- AC-1: covered by TestCommandHidesConsole (passes on Windows).
- AC-2: console_other.go leaves SysProcAttr unset; go vet of bfccli passes for GOOS=linux and darwin; full macOS/Linux build is in CI (Wails needs CGO).
- AC-3: existing bfccli tests unchanged and pass on Windows (17 passed); CI runs macOS/Linux.
- AC-4: left for a person: check the Windows release app after merge.

## Tests
desktop/: go build ./... ok; go test ./internal/bfccli ok (17 passed).

## Left
AC-4 person check on the Windows release build. Pull request opened with "Plan: bfc-6853".

## Questions
none
