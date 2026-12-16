---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-16T18:58:55Z
agent: claude-code
task: T-4
done: true
---

Documents for claude.exempt: ADR 0034 amending ADR 0011, ADR 0003 version 7, design, CONTEXT, guide, CLAUDE.md, hook help.

## Changed
- docs/adr/0034-exempt-paths-of-the-edit-hook.md: the decision, the rejected options (quick change per branch, light plan, hook.exempt, gitignore syntax, prefixes) and consequences.
- docs/adr/0011-…: status line names the amendment by ADR 0034.
- docs/adr/0003-config-file-v1.md: title "versions 2 to 7", "Version 7" section with the claude.exempt rules.
- docs/design.md: Gates table row, the PreToolUse hook paragraph, the doctor check list.
- CONTEXT.md: the term Exempt path.
- docs/guide.md: "With Claude Code" explains claude.exempt with an example and the "update bfc" note.
- CLAUDE.md: the settled line on the hook names the exemptions.
- cmd/bfc/hook.go: Long help of bfc hook pre-tool-use.
- Commit 75ae667.

## Acceptance criteria
- No criterion of its own; documents AC-1 to AC-11 as implemented in T-1 to T-3.

## Tests
go build ./...; go test -count=1 ./cmd/bfc -run 'TestHook|Help|Usage': pass.

## Left
none

## Questions
none
