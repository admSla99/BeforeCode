---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:53:04Z
agent: claude-code
task: T-3
done: true
---

Wrote ADR 0031 and described bfc check run and the third automatic trigger in docs/design.md and README.md.

## Changed
- docs/adr/0031-pasted-implementation-ends-with-a-plan-check.md (new): the decisions of the plan, including claude.Options.Unset for the check turn's environment; amends ADR 0023 decision 6 with trigger (C) and narrows decision 5's tools.
- docs/adr/0023-required-and-automatic-plan-check.md: status line names the amendment by ADR 0031.
- docs/design.md: the plan check table row, the Implementation prompt item (the note under check.run: auto, runPrompt), section 7 (bfc check run, the narrowed tools, no CLAUDECODE).
- README.md: the check paragraph and the command list name bfc check run.
- Commit 364431e.

## Acceptance criteria
- AC-14: covered by the documents above (no test reads them).

## Tests
Documentation only; no tests read these files.

## Left
none. Every Task is completed; the pull request comes next.

## Questions
01M9WZK0MDRSJM0ZXD5ZTJC5PN: the record of the T-1 deviation (claude.Options.Unset in internal/agent/claude); no answer needed to go on.
