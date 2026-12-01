## Context

A non-interactive run (`i` on the tasks tab, ADR 0020, ADR 0021) starts `claude -p --permission-mode acceptEdits` with `--allowedTools` from `implementTools` in `cmd/bfc/implement.go` (`Bash(bfc:*)`, `Bash(git:*)`, `Bash(gh pr create:*)`, `Bash(gh pr view:*)`). Any other command must be allowed in the Claude Code settings; a headless run cannot ask, so the agent is refused and pauses the Task. The confirmation (`implementLines` in `internal/tui/detail.go`) shows the command line, the log path and the pull request line, but not where the missing permissions go. In the AC-5 test of bfc-k11a two runs paused on `sh` and `python`, and `git add` was refused because a user hook rewrote it to `rtk git add`.

The confirmation gets data only through `tui.ImplementRun`, which `tuiImplement.Prepare` fills; `Prepare` writes nothing. The repository root is `loc.Root` in `tuiImplement.setup`; the settings file name is `claude.SettingsPath` (`.claude/settings.json`).

Assumed (no Grill was held):
- The warning does not repeat the allowed tools: they are on the command line it stands under. It reads: "Besides the tools above, it may run only the commands allowed in" followed by the full path, and "(not found)" after the path when the file does not exist.
- The warning names the repository's `.claude/settings.json` as the place to add commands, but does not claim that no other settings apply: Claude Code also reads the user's and the local settings (the `rtk` hook in bfc-k11a came from the user's settings).
- Whether the file exists is checked with one `os.Stat` in `Prepare`; its content is not read.

## Approach

`ImplementRun` gets two fields: `Settings`, the absolute path of the repository's `.claude/settings.json` (`filepath.Join(loc.Root, claude.SettingsPath)`, with native separators), and `SettingsFound`, whether that file exists. `Prepare` fills them. Keeping the check in the adapter keeps I/O out of `tui`, as the TUI conventions require.

`implementLines` adds the warning between the log path and the pull request line, styled as a warning (`styleWarn`), wrapped to the width like the command line and the log path. The confirmation must still fit 80x24 with the help line on the bottom row; the plan detail already gives the lines above the status bar to `implementLines`, so the task list loses rows, not the confirmation.

## Affected areas

- `internal/tui/implement.go`: `ImplementRun` gains `Settings` and `SettingsFound`.
- `internal/tui/detail.go`: `implementLines` renders the warning.
- `internal/tui` tests and goldens: `TestImplementConfirmation` and a new test for a missing file; the fake implementer fills the new fields.
- `cmd/bfc/implement.go`: `Prepare` fills the fields; `cmd/bfc/implement_test.go` tests it against a temporary repository.
- `docs/adr/0020-implement-from-the-tui.md` (Consequences) and `docs/design.md`: the confirmation names the settings file.

## Out of scope

- Changing which tools the run allows, or making the list configurable.
- Reading, checking or editing the permissions in `.claude/settings.json`, reading the user's or local settings, or detecting hooks that rewrite commands.
- The ready-to-paste prompt (`p`): an interactive session asks for permission itself.

## Tasks

- T-1: Add `Settings` and `SettingsFound` to `tui.ImplementRun` and fill them in `tuiImplement.Prepare` from the repository root and `claude.SettingsPath`, with tests in `cmd/bfc` for a repository with and without `.claude/settings.json`.
- T-2: Show the warning in the confirmation in `implementLines`, with "(not found)" when the file is missing; update `TestImplementConfirmation` and add a golden test for the missing file, both at 80x24, and review the goldens by eye.
- T-3: Update ADR 0020 (Consequences) and `docs/design.md` to say the confirmation names the repository's `.claude/settings.json` and whether it exists.

## Acceptance criteria

- AC-1: After `i` on the tasks tab, before Enter, the confirmation shows a line saying that besides the tools on the command line the run may use only the commands allowed in the repository's Claude Code settings, followed by the full absolute path of `<repository root>/.claude/settings.json`.
- AC-2: When `.claude/settings.json` does not exist in the repository root, the confirmation shows the same path followed by "(not found)"; when it exists, "(not found)" is not shown.
- AC-3: At 80x24 the whole confirmation (question, command line, log path, settings warning, pull request line, enter/esc line) is visible above the status bar, and the help line is on the bottom row; golden files for both the found and the missing case show this.
- AC-4: `Prepare` still writes nothing: after `Prepare` on a repository without `.claude/settings.json`, the file still does not exist and no log file has been created.
- AC-5: The ready-to-paste prompt (`p`) and the command line of the run are unchanged.
