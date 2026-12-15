---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T19:40:26Z
agent: claude-code
task: T-2
done: true
---

The TUI adapter picks the light or dark theme and the color profile before the program starts; NO_COLOR keeps the selection in reverse video.

## Changed
- cmd/bfc/tui.go: `tuiTheme(env, out, dark)` detects the color profile with colorprofile.Detect (process env plus the command's extra env) and builds `tui.NewTheme(dark(), profile)`; `darkBackground(in, out)` asks `lipgloss.HasDarkBackground` only when both are terminals, else dark. runTUI sets `opts.Theme` and runs the program with `tea.WithColorProfile(profile)`, so the explicit fallbacks reach the terminal unchanged.
- internal/tui/theme.go: without colors (ASCII/NoTTY profile) `selected` and `you` are Reverse(true); `Theme.Dark()` added.
- Commit: "tui: pick the theme from the terminal's background before the start".

## Acceptance criteria
- AC-4: covered by TestTUIThemeFollowsTheBackground and TestDarkBackgroundWithoutATerminal (cmd/bfc) and TestAppKeepsItsTheme (internal/tui: a later BackgroundColorMsg does not change the theme).
- AC-6: covered by TestTUIThemeProfile (NO_COLOR gives the ASCII profile), TestThemeWithoutColors and TestNoColorWritesNoColorCodes (the plan list writes no color SGR codes and shows the selected row with \x1b[7m).

## Tests
go build ./...; go test -count=1 ./internal/tui: ok; go test -count=1 ./cmd/bfc -run 'TUITheme|DarkBackground|TUI': ok; golangci-lint run ./internal/tui/... ./cmd/bfc/...: 0 issues.

## Left
none

## Questions
none
