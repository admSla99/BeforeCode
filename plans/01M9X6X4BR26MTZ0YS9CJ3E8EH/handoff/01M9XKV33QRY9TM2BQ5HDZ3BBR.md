---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T19:46:00Z
agent: claude-code
task: T-5
done: true
---

Demo GIF and the five screenshots re-recorded with the new theme on the logo's navy background.

## Changed
- scripts/demo/demo.tape, screenshots.tape: `Set Theme` with background #000720 (palette foreground and ANSI colors) and `Env COLORTERM "truecolor"` after the Set lines.
- scripts/demo/README.md: says so (ADR 0032).
- docs/assets/demo.gif (481 KB) and screenshot-inbox/plans/plan/tasks/grill.png recorded with scripts/demo/record.sh (Docker), checked by eye: cyan headings, selection and approved/in-progress, orange in-review, box and inline code, muted dim text, navy background.
- Commit: "demo: record the GIF and screenshots in the logo's colors".

## Acceptance criteria
- AC-9: covered; the GIF is 0.48 MB, under 5 MB.

## Tests
record.sh exited 0 with no VHS warnings or Wait timeouts.

## Left
none

## Questions
none
