---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T19:36:49Z
agent: claude-code
task: T-1
done: true
---

Palette and Theme in internal/tui/theme.go; every screen takes its styles from the Theme passed through AppOptions.

## Changed
- internal/tui/theme.go (new): palette hues (cyan, orange, navy, white, text, muted, red, green) with dark/light shades and explicit ANSI 256 / ANSI 16 fallbacks; `Theme` built by `NewTheme(dark bool, profile colorprofile.Profile)` with roles title, heading, dim, selected, err, tab, warn, ok, accent, short, you, box, help styles, and `state(core.State)`. A zero Theme falls back to dark true color (`orDefault`).
- styles.go: package-level styles and stateStyle removed.
- Screens (app, inbox, planlist, detail, grill, aiturn, sync) use `m.th.<role>`; `NewInbox`, `NewPlanList`, `NewPlanDetail`, `NewGrill` take a Theme; `AppOptions.Theme` added; `syncState.hint` takes the Theme. Screen and section headings use the cyan heading role.
- go.mod: colorprofile is a direct dependency.
- Commit: "tui: add the logo's palette as a theme for every screen".

## Acceptance criteria
- AC-1: covered by TestOnlyThemeNamesColors and TestNamedColorsFindsColors (AST scan of non-test files for Lip Gloss/ansi/image/color color names and hex strings).
- AC-2: covered by TestDarkThemeUsesTheLogo.
- AC-3: covered by TestThemeContrast (WCAG formula; light vs white, dark vs black and navy; dim 3:1; selected and you fg/bg).
- AC-5: covered by TestThemeFallbacks (ANSI and ANSI256, dark and light).
- AC-8: all existing golden files pass unchanged.
- AC-4, AC-6: not in this Task (T-2). TestThemeWithoutColors shows the Ascii profile drops colors, but the selected row has no reverse video yet.

## Tests
go build ./...; go test -count=1 ./internal/tui: ok. (-race needs cgo, not available on this machine.)

## Left
none. T-2 must build the theme in cmd/bfc/tui.go with `tui.NewTheme(dark, profile)`: dark from lipgloss.HasDarkBackground, profile from colorprofile.Detect, since the explicit fallbacks are picked by profile when the theme is built. Under NO_COLOR the selected style needs Reverse(true) (T-2). T-3 can read `Theme.dark`, `Theme.color(hue)` for Glamour.

## Questions
none
