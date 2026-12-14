## Context

The Desktop app (`desktop/`, ADR 0027) reaches plans only by running `bfc … --json`. Every call goes through `desktop/internal/bfccli`: `Runner.Run` (`bfccli.go`, list, show, comment, approve, ask, the 15 s `bfc sync`) and `Runner.Stream` (the Claude Code turn), both built with `exec.CommandContext`.

The Windows release build links the app with `-H windowsgui` (`desktop/build/windows/Taskfile.yml`), so the app has no console. `bfc.exe` is a console program; a console program started by a process without a console gets a new console window, unless the process is created with `CREATE_NO_WINDOW`. In v0.6.0 every action and every sync therefore opens a Windows Terminal tab. `bfc` itself starts `git` and `claude` with its own console, so once `bfc` runs in a hidden console its children open none either.

Tests and `wails3 dev` run with a console, which is why nothing caught it.

## Approach

Create the `bfc` command in one place in `bfccli`, a `command(ctx, path, dir, args...)` helper used by both `Run` and `Stream`, which sets the directory and calls a platform function `hideConsole(cmd)`:

- `console_windows.go`: sets `cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}`, with `createNoWindow = 0x08000000` (`CREATE_NO_WINDOW`) defined locally, so no `golang.org/x/sys` dependency.
- `console_other.go` (`//go:build !windows`): does nothing.

A Windows-only unit test checks that the command `command` builds carries both flags; the existing `bfccli` tests keep showing that `bfc` still runs, its stdout and stderr still arrive and the exit code is still read. CI runs the `desktop` job on Windows, so the test runs there.

## Affected areas

- `desktop/internal/bfccli/bfccli.go`: `Run` and `Stream` use `command`.
- `desktop/internal/bfccli/console_windows.go`, `console_other.go`: new.
- `desktop/internal/bfccli/console_windows_test.go`: new.

## Out of scope

- Signing the app or other first-start warnings (SmartScreen).
- How `bfc` starts `git` or `claude`.
- The `bfc` CLI module and the release workflow; the fix ships with the next release.

## Tasks

- T-1: Write the failing Windows test `console_windows_test.go` for `command`, then add `command` and `hideConsole` (`console_windows.go`, `console_other.go`), use `command` in `Runner.Run` and `Runner.Stream`, run `go build ./...` and `go test ./internal/bfccli` in `desktop/`, and open a pull request.

## Acceptance criteria

- AC-1: On Windows, the `exec.Cmd` that `bfccli` builds for every `bfc` call, through `Run` and through `Stream`, has `SysProcAttr.HideWindow` set and `CREATE_NO_WINDOW` (`0x08000000`) in `SysProcAttr.CreationFlags`; a Windows-only test in `desktop/internal/bfccli` checks it.
- AC-2: On macOS and Linux, `bfccli` leaves `SysProcAttr` unset, and `desktop/` builds on all three systems.
- AC-3: The existing `bfccli` tests pass unchanged on Windows, macOS and Linux: `bfc` runs in the given directory, its stdout, stderr and exit code arrive, and the timeout still stops it.
- AC-4: The Windows release app (`wails3 build`, `-H windowsgui`) opens no console window when it lists plans, shows a plan, comments, approves, asks Claude Code or syncs in the background, checked by a person.
