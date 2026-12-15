---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:57:17Z
agent: claude-code
task: T-3
done: true
---

Walk-throughs moved from README.md into docs/guide.md, checked against the CLI help.

## Changed
- docs/guide.md (new): contents list, Install (scripts, env vars, archives, go install), Update, Start using BeforeCode, Join a repository, Upgrade the plans of an older bfc (migrate), Work on an approved plan, Tasks, Implement from the TUI, Finish plans when their pull requests are merged, Check pull requests, With Claude Code, Syncing and where plans live. Text taken from the old README; "before phase 3" became "written by an older bfc", and a line names the TUI keys n, e, g, s.
- README.md: "Getting started" now has only the two install one-liners and a link to the guide; T-4 rewrites the rest.
- Commit: docs: move the README walk-throughs into docs/guide.md.

## Acceptance criteria
- AC-4: covered; a script compared every line of the old "Getting started" with the guide: all present except three rewordings named above. The README links to docs/guide.md.
- AC-3: every command and flag in the guide exists in bfc --help of this checkout (bootstrap, inbox, list, search, show, ask, reply, wait, approve, migrate, start, ready, claim, handoff, done, export -o, check find --branch, acknowledge -m, setup claude, doctor --fix, use, update --check/--desktop, sync, pull, push); config version 6 for done.on_merge matches internal/config.

## Tests
- No Go code changed; Markdown only.

## Left
none

## Questions
none
