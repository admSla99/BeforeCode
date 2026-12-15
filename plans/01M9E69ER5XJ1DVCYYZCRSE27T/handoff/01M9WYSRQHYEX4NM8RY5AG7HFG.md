---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:38:17Z
agent: claude-code
task: T-1
done: true
---

Logo (light and dark SVG) and the 1280x640 social preview, with its SVG source and render command.

## Changed
- docs/assets/logo.svg, docs/assets/logo-dark.svg: hand-written SVG logo, a terminal window with two checked items and a prompt, plus a "bfc" wordmark drawn as strokes (no font needed). Light variant: ink #1f2328, green #1a7f37; dark variant: ink #e6edf3, green #3fb950. viewBox 0 0 340 120.
- docs/assets/social-preview.svg (source) and social-preview.png (1280x640, 52 KB): the dark logo, "Plan before code." and "Write, approve and share plans for AI coding agents, in Git." on #0d1117.
- docs/assets/README.md: what the images are and the Docker command (alpine, rsvg-convert, DejaVu) that renders the PNG; the upload is by hand in Settings.
- Commit: docs: logo and social preview.

## Acceptance criteria
- AC-1: partly; the logo images exist, the README shows them in T-4.
- AC-9: the social preview upload step goes into docs/release-checklist.md in T-6.

## Tests
- Rendered both logos in headless Chrome on white and dark backgrounds and the PNG in Docker; checked them by eye. No Go code changed.

## Left
none

## Questions
none
