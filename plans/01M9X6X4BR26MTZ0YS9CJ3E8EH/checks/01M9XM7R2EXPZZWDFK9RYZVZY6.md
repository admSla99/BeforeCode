---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T19:52:55Z
agent: claude-code
plan: 01M9X6X4BR26MTZ0YS9CJ3E8EH
pr: 202
head_sha: cb612803ba097c3e1a5d659e2993360624de40f5
base_sha: f3e67ed89ff8fc3f821c10591fe836fae9a897e7
plan_blob: 750907be9d27696d6f12905bc109593bd07bbe17
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: met
  AC-10: met
out_of_scope: []
---

10 met, 0 not met, 0 cannot verify.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | All colors live in `internal/tui/theme.go`; `TestOnlyThemeNamesColors` scans every other non-test file's AST for Lip Gloss, x/ansi and image/color color names and hex strings, and `TestNamedColorsFindsColors` proves the scan finds them. |
| AC-2 | met | `NewTheme(true, TrueColor)` sets selected navy #000720 on cyan #22e5f5, warn, in-review and the box border orange #f26a1b, approved and in-progress cyan; `TestDarkThemeUsesTheLogo` asserts each. |
| AC-3 | met | `TestThemeContrast` computes WCAG luminance and contrast: light theme vs white, dark theme vs black and navy, 4.5:1 for text and states, 3:1 for dim and help descriptions, plus selected and you fg/bg. |
| AC-4 | met | `cmd/bfc/tui.go` asks `lipgloss.HasDarkBackground` once before `tea.NewProgram`, dark when no terminal; `TestTUIThemeFollowsTheBackground`, `TestDarkBackgroundWithoutATerminal` and `TestAppKeepsItsTheme` (a later `BackgroundColorMsg` keeps the theme). |
| AC-5 | met | Explicit fallbacks: 16 colors dark White/BrightYellow/BrightCyan/BrightBlack/BrightRed, light Black/Yellow/Cyan/BrightBlack/Red; 256 colors 253/208/45/103/203 and 17/130/23/60/160; `TestThemeFallbacks` checks distinct states and orange != red. |
| AC-6 | met | `colorprofile.Detect` with NO_COLOR gives ASCII (`TestTUIThemeProfile`); without colors selected and you use Reverse; `TestNoColorWritesNoColorCodes` finds no color SGR and finds `\x1b[7m` in the plan list. |
| AC-7 | met | `renderMarkdown` uses `glamour.WithStyles(th.markdownStyle())` with headings cyan and inline code orange; `TestMarkdownUsesThePalette` checks both, dark and light. |
| AC-8 | met | No file under `internal/tui/testdata` changes in the diff; view code only swaps styles, wording and layout are untouched. |
| AC-9 | met | `demo.gif` (481,636 bytes) and the five `screenshot-*.png` are re-recorded; the tapes set a VHS theme with background #000720; the images show cyan headings and selection and orange in-review on navy. |
| AC-10 | met | `CLAUDE.md` TUI conventions describe the Theme instead of "16 basic ANSI colors"; ADR 0032 records the palette table, light and dark shades, 256/16 fallbacks and the no-setting decision. |

No out-of-scope changes. (`go.mod` making colorprofile a direct dependency, `docs/design.md` and `scripts/demo/README.md` serve the plan.)
