---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T17:55:23Z
agent: claude-code
task: T-4
done: true
---

Docs for the Desktop download, install and update; ADR 0027

## Changed
docs/adr/0027-desktop-release.md (new): two binaries one download, side-by-side layout and lookup order, draft release + desktop/publish jobs, install next to bfc, both-or-neither update, unsupported platforms, first-start blockers, desktop.json and the doctor check. ADR 0026 consequences and ADR 0018 consequences link to it. desktop/README.md: "Download and install" (asset table per OS, bfc bundled, scripts with BFC_DESKTOP=1 / --desktop, bfc update --desktop, opening the unsigned app on macOS and Windows, GTK 4 / WebKitGTK 6.0 on Linux), bfc lookup text, layout entries. README.md: BFC_DESKTOP, bfc update --desktop, bfc-desktop_* downloads. CLAUDE.md CI paragraph: release jobs. docs/design.md: bfc update step 6 and the doctor check. docs/release-checklist.md: Desktop assets and the manual AC-7 check. Commit 5806029.

## Acceptance criteria
AC-9: covered (desktop/README.md section, ADR 0027, links from ADR 0026 and 0018).

## Tests
Docs only; no code changed.

## Left
none

## Questions
none
