# ADR 0032: The TUI takes its colors from the logo

Date: 2026-12-15. Status: accepted. Decided by the maintainer in plan bfc-26mt.

## Context

The logo (`docs/assets/bfc-logo.png`) gives BeforeCode an identity: cyan #22e5f5 and orange #f26a1b on deep navy #000720. The TUI used the 16 basic ANSI colors from package-level styles in `internal/tui/styles.go` (yellow, green, cyan, magenta, red, reverse video) and rendered plan documents with Glamour's standard "dark" style, so `bfc` in the demo and the screenshots did not look like the product the README shows. The TUI must stay readable on light and dark terminals, and on terminals with only 256 or 16 colors.

## Decision

1. **One palette in `internal/tui/theme.go`.** It is the only file of `internal/tui` that names a color; a test fails when another does. Each palette color has a shade for dark terminals, a shade for light terminals, and an explicit ANSI 256 and ANSI 16 fallback for each:

   | Color | Dark (256, 16) | Light (256, 16) | Used for |
   | --- | --- | --- | --- |
   | cyan | #22e5f5 (45, bright cyan) | #007a87 (23, cyan) | accents, tabs, headings, the help keys, Short IDs, selection, approved and in-progress |
   | orange | #f26a1b (208, bright yellow) | #b84a00 (130, yellow) | warnings, in-review, the "things need you" box, "you" |
   | navy | #000720 (17, black) | #000720 (17, black) | text on cyan and orange on dark terminals |
   | white | #ffffff (231, bright white) | #ffffff (231, bright white) | text on cyan and orange on light terminals |
   | text | #d8deeb (253, white) | #000720 (17, black) | the draft state |
   | muted | #7381a3 (103, bright black) | #5a6782 (60, bright black) | dim text, done and closed |
   | red | #ff5c6c (203, bright red) | #c4162a (160, red) | errors and invalid |
   | green | #4be3a0 (79, bright green) | #0b7a4b (29, green) | good news: answers, merged, a done sync |

   The selected row is navy on cyan on dark terminals and white on dark cyan on light ones. Titles stay bold in the terminal's own text color.
2. **A `Theme` value, not package-level styles.** `tui.NewTheme(dark, profile)` builds one Lip Gloss style per role and the plan state colors. `tui.App` gets it from `AppOptions.Theme` and hands it to every screen through its constructor, as it hands over the other dependencies; tests build a theme the same way. A zero `Theme` is the dark true color one.
3. **The terminal's background stays.** The TUI never paints a background. The adapter in `cmd/bfc/tui.go` asks the terminal with `lipgloss.HasDarkBackground` before the program starts and uses the light shades when it reports a light background, the dark ones when it reports a dark one or does not answer. Asking before the start means the colors never change after the first frame.
4. **Explicit fallbacks, chosen per profile.** The adapter detects the color profile with `colorprofile.Detect` and the program renders with the same profile (`tea.WithColorProfile`), so the theme picks its color for that profile with `lipgloss.Complete` and the renderer passes it unchanged. The fallbacks keep the plan states draft, in-review, approved or in-progress, done or closed, and invalid distinct, and orange never falls to the ANSI color of the error red, as an automatic downsampling of #f26a1b to 16 colors would. With `NO_COLOR` the profile has no colors: no color codes are written, and the selected row and "you" use reverse video so they stay visible.
5. **Plan documents in the same palette.** `renderMarkdown` renders with Glamour's dark or light style config, recolored from the palette: headings, links and list bullets in cyan (the first heading navy or white on cyan), inline code in orange, code blocks, block quotes and rules in muted. Glamour's syntax colors of fenced code stay.
6. **No setting.** There is one palette, without a config key or environment variable to choose or turn off colors and without user themes. `NO_COLOR` and the terminal's profile already turn colors down, and one identity is the point.
7. **Contrast is tested.** A test computes the WCAG contrast of every text color: at least 4.5:1 against white for the light theme, against black and against the logo's navy for the dark theme, 3:1 for dim text, and 4.5:1 for the selected row and "you" against their background.

## Considered options

- **Paint the logo's navy over the whole screen.** Rejected in the Grill: it fights the terminal's own theme and transparency, and the logo's cyan would need no light variant only because the TUI hides the terminal's background. The demo recording sets the navy background in its VHS theme instead.
- **Colors tuned for dark terminals only.** Rejected: the logo's cyan and orange are unreadable on white.
- **Let the renderer downsample the true colors.** Rejected: in 16 colors orange lands on red and several states on the same color.
- **A setting to switch back to the plain ANSI colors.** Rejected in the Grill, see decision 6.
- **Theme the Desktop app in the same change.** Left to a later plan; the Desktop app has its own styles.

## Consequences

- The README, the demo and a user's own terminal show the same cyan and orange.
- A new screen takes its styles from the `Theme` it is given; naming a color anywhere but `theme.go` fails a test.
- The golden files of `internal/tui` compare views without styling, so color changes leave them as they are; the color tests in `theme_test.go` cover the colors.
