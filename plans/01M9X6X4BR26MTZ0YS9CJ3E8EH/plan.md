## Context

The logo (`docs/assets/bfc-logo.png`, `docs/assets/README.md`) sets the identity: cyan #22e5f5 and orange #f26a1b on deep navy #000720. The TUI does not use it yet. Every TUI style lives in `internal/tui/styles.go` as package-level Lip Gloss styles on the 16 basic ANSI colors (title bold, dim faint, selection reverse video, error red, warn yellow, ok green, accent cyan, Short IDs magenta, "you" black on yellow, the Inbox box with a yellow border, plan states in `stateStyle`). Plan documents are rendered by `renderMarkdown` in `internal/tui/detail.go` with Glamour's standard "dark" style. `CLAUDE.md` (TUI conventions) still says "16 basic ANSI colors" and calls theming a later issue: this plan is that issue.

Decisions from the Grill (Questions on intent.md):

- The TUI keeps the terminal's own background. Colors adapt: the logo's colors on dark terminals, darker variants of the same hues on light terminals.
- Plan documents get a Glamour style built from the same palette.
- Only the TUI changes. The Desktop app (`desktop/`) follows in a later plan.
- One palette, no setting to turn it off. `NO_COLOR` and terminals with 256 or 16 colors fall back on their own.
- This plan records the demo GIF and the screenshots in `docs/assets` again.

Assumed (the author skipped the Question about the deviation in T-3): only the bullets of unordered lists take the palette's cyan. The numbers of ordered lists keep the document's text color, because Glamour writes the number in the style of the surrounding block and no style setting reaches it. Coloring only the ". " after the number looked broken, so it stays as it is.

Facts for the implementation (Bubble Tea v2.1.1, Lip Gloss v2.1.1, Glamour v2.0.1):

- `lipgloss.HasDarkBackground(in, out)` asks the terminal for its background; `lipgloss.LightDark(isDark)` picks a light or dark color; `lipgloss.Complete(profile)` gives a color explicit ANSI 16, ANSI 256 and true color values. The program's color profile arrives as `tea.ColorProfileMsg`.
- Glamour takes a whole style with `glamour.WithStyles(ansi.StyleConfig)`; `styles.DarkStyleConfig` and `styles.LightStyleConfig` are the starting points.
- The golden files of `internal/tui` compare views stripped of styling, so a color change must leave them as they are.
- TUI conventions: anything that needs the terminal runs in the adapter in `cmd/bfc`, not in `tui`; tests run in parallel and never change process state.

## Approach

1. **Palette and theme.** A new `internal/tui/theme.go` holds the palette: each brand color with a dark-terminal value, a light-terminal value, and explicit ANSI 256 and ANSI 16 fallbacks. A `theme` value, built by one constructor from "dark or light", has one Lip Gloss style per role that `styles.go` has today, plus the plan state colors. Roles map to the logo like this: accents, tabs, titles of sections and the approved and in-progress states in cyan; attention (warnings, in-review, the "things need you" box, "you") in orange; selection as navy text on a cyan background on dark terminals and white text on dark cyan on light ones; dim text in a muted blue-grey; errors and the invalid state stay red, tuned to sit with the palette; draft, done and closed stay neutral or dim. No package-level style variables remain: `tui.App` gets the theme from `AppOptions` and hands it to each screen, as it hands over its other dependencies, and tests build a theme the same way.
2. **Light or dark.** The adapter in `cmd/bfc/tui.go` asks the terminal with `lipgloss.HasDarkBackground` before the program starts and passes the result in `AppOptions`. When the terminal does not answer, the theme is dark. Asking before the start means the screen never changes color after it appears.
3. **Fallbacks.** In 256 and 16 colors each palette color uses its explicit fallback, chosen so that the plan states stay distinct from each other and from errors (orange must not fall to the same ANSI color as red). With `NO_COLOR` no color codes are written, and the selected row keeps reverse video so it stays visible.
4. **Documents.** `renderMarkdown` takes the theme and renders with `glamour.WithStyles`: Glamour's dark or light style config with headings, links, inline code, code blocks, the bullets of unordered lists and block quotes recolored from the palette. The numbers of ordered lists keep the text color (see the assumption in Context).
5. **Docs.** `CLAUDE.md` (TUI conventions) and the comment in `styles.go` describe the theme instead of "16 basic ANSI colors"; an ADR records the palette, the light and dark variants, the fallbacks and why there is no setting; `docs/design.md` names the theme where it describes the TUI's styles.
6. **Demo.** `scripts/demo/record.sh` records the demo and the screenshots again. The tapes set a VHS terminal theme whose background is the logo's navy, so the recording matches the README and the social preview. The TUI itself never paints that background.

## Affected areas

- `internal/tui/theme.go` (new), `internal/tui/styles.go`, every screen in `internal/tui` that uses a style (`app.go`, `planlist.go`, `inbox.go`, `detail.go`, `grill.go`, `aiturn.go`, `sync.go`), `renderMarkdown` in `detail.go`, and their tests
- `cmd/bfc/tui.go`: the background check and `AppOptions`
- `CLAUDE.md`, `docs/design.md`, a new ADR in `docs/adr/`
- `scripts/demo/*.tape`, `docs/assets/demo.gif`, `docs/assets/screenshot-*.png`

## Out of scope

- Layout, keys, wording and behaviour of every screen.
- Painting a background color in the TUI.
- A setting or environment variable to choose or turn off colors, and user-defined themes.
- The Desktop app; it follows in a later plan.
- The logo, and changes to the README beyond the re-recorded images.
- The CLI's plain output (`bfc list`, `bfc show` and the others).
- Coloring the numbers of ordered lists in plan documents; Glamour's style settings do not reach them.

## Tasks

- T-1: Add the palette and the theme in `internal/tui/theme.go` with dark and light values and explicit ANSI 256 and 16 fallbacks, replace the package-level styles of `styles.go` with the theme, pass it from `AppOptions` through `tui.App` to every screen, and test the contrast, the fallbacks and that no other file in `internal/tui` names a color.
- T-2: Detect the terminal background in the adapter in `cmd/bfc/tui.go` before the program starts, pass it in `AppOptions` with dark as the default, and keep the selected row visible under `NO_COLOR`.
- T-3: Build the Glamour style for plan documents from the palette, dark and light, and render plan.md and intent.md with it in `renderMarkdown`; the bullets of unordered lists take the cyan, the numbers of ordered lists keep the text color.
- T-4: Update the TUI conventions in `CLAUDE.md`, the comment in `styles.go` and `docs/design.md`, and record the palette decision as an ADR.
- T-5: Set the VHS theme with the logo's navy background in `scripts/demo/*.tape`, run `scripts/demo/record.sh`, check the new GIF and screenshots by eye, and commit them.

## Acceptance criteria

- AC-1: Every color used in `internal/tui` comes from the palette in `internal/tui/theme.go`; a test fails when any other non-test file in `internal/tui` names a color (a Lip Gloss color constant, `lipgloss.Color` or a hex value).
- AC-2: With a dark theme in true color, the selected row is navy #000720 on cyan #22e5f5, the in-review state, warnings and the Inbox's "things need you" box are orange #f26a1b, and the approved and in-progress states are cyan #22e5f5.
- AC-3: Every text color of the light theme reaches a contrast ratio of at least 4.5:1 against white, and every text color of the dark theme at least 4.5:1 against black and against the logo's navy, as a test computes with the WCAG formula; dim text at least 3:1.
- AC-4: `bfc` on a terminal that reports a light background uses the light theme, on a dark one or one that does not answer the dark theme; the colors do not change after the first frame.
- AC-5: With the ANSI 16 and ANSI 256 profiles, the plan states draft, in-review, approved or in-progress, done or closed, and invalid each get a different color, and orange never becomes the same ANSI color as the error red.
- AC-6: With `NO_COLOR` set, the TUI writes no color codes and the selected row is still shown in reverse video.
- AC-7: plan.md and intent.md on the plan detail render their headings in the palette's cyan and inline code in its orange, in the dark and the light theme, as a test of `renderMarkdown` shows.
- AC-8: Every existing golden file of `internal/tui` passes unchanged: no layout, wording or key changed.
- AC-9: `docs/assets/demo.gif` and the five `docs/assets/screenshot-*.png`, recorded again with `scripts/demo/record.sh`, show the new colors on the logo's navy background, and the GIF stays under 5 MB.
- AC-10: `CLAUDE.md` describes the theme instead of "16 basic ANSI colors", and an ADR in `docs/adr/` records the palette, the light and dark variants, the fallbacks and why there is no setting.
