---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:41:20Z
agent: claude-code
task: T-6
done: true
---

Documents for merged pull requests: ADR 0026, design.md, CONTEXT.md, ADR 0003 version 6, ADR 0013 done fields, bfc done --help and the README.

## Changed
- docs/adr/0026-merged-pull-requests-finish-plans.md: the decision (showing, reading, merged_prs, offer, auto, Gate rules, rejected options, consequences).
- docs/design.md: plan list mark, detail status bar and d offer, new section 8 under the plan check, bfc sync note.
- docs/adr/0003-config-file-v1.md: version 6 with done.on_merge; title "versions 2 to 6".
- docs/adr/0013-data-format-v2.md: done carries skip_check and merged_prs; older readers read it as an ordinary done.
- CONTEXT.md: Merged pull request, Automatic done.
- cmd/bfc/done.go: help paragraph on merges.
- README.md: "Finish plans when their pull requests are merged" with the config snippet.
- ADR 0002 already points to ADR 0013 for done; no change needed there.

## Acceptance criteria
Documents for AC-1 to AC-12; behaviour is covered by T-1 to T-5.

## Tests
go build, go vet, bfc done/help tests pass; golangci-lint no issues.

## Left
none

## Questions
none
