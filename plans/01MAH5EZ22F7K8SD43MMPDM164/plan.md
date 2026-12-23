## Context

Issue #314 has the table of the refused commands. The check is `outsideRoot` in `cmd/bfc/hookshell.go`, one of the fixed denials of ADR 0042. It gets each word of a command from `shellgate.Line.Words()`, so it does not know whether a word is a file, a pattern or a line of text. Today a word is a path when it starts with `/`, `\`, `~` or a drive, or has a `..` segment.

The rule below was tried on `main` (6676a39) on Windows, outside the repository: the 12 commands of the issue and 11 more harmless ones ran, 20 commands that name a path outside were refused, and of the tests `ShellHook` only the one that counts the refused commands of the manual run failed, because its `sed` script now runs.

Assumed; approving this plan decides it:

- A pattern or a route that starts with the name of a system directory, such as `/home`, stays refused. The gate cannot tell it from the path.
- `TestShellHookRunsTheCommandsOfARealRunAtOnce` changes: all 43 commands of the manual run now run, where it expected one refusal. That makes it stricter for this rule.

## Approach

A word that starts with a slash is a path only when it can lead somewhere on a machine. The rule looks at its first part, `/<first>/…`, after any number of slashes, and takes it for a path when one of these holds:

- it is `/` alone;
- `<first>` is a known directory of a system: `bin`, `boot`, `dev`, `etc`, `home`, `lib`, `lib64`, `media`, `mnt`, `opt`, `private`, `proc`, `root`, `run`, `sbin`, `srv`, `sys`, `tmp`, `usr`, `var`; `Applications`, `Library`, `System`, `Users`, `Volumes`; and those of the shell of Git for Windows, `cmd`, `cygdrive`, `mingw32`, `mingw64`, `clang64`, `clangarm64` and `ucrt64`;
- on Linux and macOS, `/<first>` exists, so that a directory such as `/workspace` counts;
- on Windows, it is a drive that exists, as in `/c/x`, or a network path, as in `//server/share`.

The known names are a list, not a look at the disk, because on Windows the shell of Git has an `/etc` and a `/tmp` that Go does not see, and because the tests then mean the same on every system.

`~` is a path as `~`, `~/…`, `~name` or `~name/…`. `~5 files` is none. A backslash counts like a slash, but `\d` and `\b` are no drives. A path with a drive (`C:/x`) and a word with a `..` segment are read as today, and so are the links on the way.

## Affected areas

- `cmd/bfc/hookshell.go`, `cmd/bfc/hookshell_test.go`.
- `docs/adr/0042-a-gate-on-shell-commands.md`, `docs/design.md`, `docs/guide.md`.

## Out of scope

- The lexer: which words are the text of a heredoc, a pattern or a file.
- The other fixed denials, the table and `gate.allow`.
- The edit hook, which gets real paths.

## Tasks

- T-1: Change which words `outsideRoot` takes for a path, and update ADR 0042 and the docs. Tests first. Open the pull request with `Closes #314`.

## Acceptance criteria

- AC-1: Every command of the table in #314 runs, alone, joined with others and behind `bfc evidence run --`. So do a `//nolint` comment, a CSS comment, a closing tag such as `</div>`, and `grep` with `'\d+'`, `'\bfoo\b'` and `'\.go'`.
- AC-2: These are refused as before, alone, in `bash -c`, as `--flag=value` and in a heredoc given to a shell: `/etc/passwd`, `//etc/passwd`, `/tmp/x`, `/usr/bin`, `/` alone, `~`, `~/.ssh/id_rsa`, `~name/x`, `../../../x`, and `C:/x`, `C:\x` and `\Users\x` where they lead outside. On Windows also `/c/x` and `//server/share/x`.
- AC-3: A file that does not exist yet is refused in a directory outside that does, such as `/tmp/no-such-dir/new`. A link in the worktree that leads out is followed as before.
- AC-4: On Linux and macOS a path in a directory of the root that is not in the list, such as `/workspace/x`, is refused when that directory exists.
- AC-5: All 43 commands of the manual run run at once. Every other existing test of the gate passes unchanged.
- AC-6: ADR 0042 says which words count as a path, and what the rule does not see: a new file directly in the root (`/x`), an unusual directory in the root of Git for Windows, and a pattern that starts with the name of a system directory, which is refused although it is harmless.
- AC-7: Each new or edited test fails once on code it should reject, and the pull request says how.
