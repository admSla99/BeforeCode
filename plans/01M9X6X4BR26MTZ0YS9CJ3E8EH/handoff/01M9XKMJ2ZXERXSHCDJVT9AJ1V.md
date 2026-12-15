---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T19:42:26Z
agent: claude-code
task: T-3
done: true
---

Plan documents render with a Glamour style built from the palette, dark and light.

## Changed
- internal/tui/theme.go: `Theme.colorCode(hue)` gives Glamour's color string per profile (hex, ANSI 256 index, ANSI 16 index, nil without colors); `Theme.markdownStyle()` starts from Glamour's DarkStyleConfig or LightStyleConfig and sets headings cyan, H1 navy (dark) or white (light) on cyan, H6, code blocks, block quotes and rules muted, links and link text cyan, inline code orange, and the list bullet cyan (moved from BlockPrefix to Prefix, which Glamour styles with the element's own color; same text).
- internal/tui/detail.go: `renderMarkdown(md, width, th)` uses `glamour.WithStyles(th.markdownStyle())`.
- Commit: "tui: render plan documents in a Glamour style from the palette".

## Acceptance criteria
- AC-7: covered by TestMarkdownUsesThePalette (heading cyan, inline code orange, bullet cyan, dark and light). Checked that it fails when the code color is wrong.
- AC-8: every golden file of internal/tui passes unchanged.

## Tests
go test -count=1 ./internal/tui: ok; golangci-lint run ./internal/tui/...: 0 issues.

## Left
none. Numbered list markers keep the document color: Glamour writes the number in the surrounding style.

## Questions
none
