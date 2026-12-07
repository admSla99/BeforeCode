---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T21:05:02Z
agent: claude-code
plan: 01M989QP921Q1HP79H72ZY7T43
pr: 162
head_sha: 81a1213c09f30cde5e59eefdf9ef52aeda0018e5
base_sha: b05c8bdbb3b54f73c3bea3281018f71544781ab1
plan_blob: f4e67eaa5303fe476cba4bcc4d0b501c46518b8e
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: met
out_of_scope: []
---

9 met, 0 not met, 0 cannot verify; no out-of-scope changes.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | Every command and flag in README.md (incl. check find --branch, export -o, handoff --done -m, ask --wait, wait, update --check, doctor --fix) matches bfc --help or the command source; keys tab, g, f/ctrl+f, w, s, a, p, i, v, K match internal/tui/keys.go. |
| AC-2 | met | inbox, ready, claim, handoff, done, acknowledge, check and export each appear with their role in the flow; a new paragraph describes p and i on the tasks tab. |
| AC-3 | met | The status line names phase 2 done and the implemented phase 3 parts from design.md section 7; the "under way" claim is gone. |
| AC-4 | met | The Gates paragraph lists submit, approve, request-changes, withdraw, close, done, names acknowledge too, and states the approval rule with required_approvals: 0 (ADR 0016). |
| AC-5 | met | CLAUDE.md and design.md section 6 add internal/install/; the layout now matches internal/, cmd/bfc and e2e. |
| AC-6 | met | The plan check line cites docs/adr/0023-required-and-automatic-plan-check.md; no bare "ADR 0023" remains. |
| AC-7 | met | New bullets cite ADR 0016, 0017/0019, 0020/0021/0024/0025 and 0022, each matching its Decision section. |
| AC-8 | met | CLAUDE.md is 108 lines; each new decision is one bullet pointing to its ADR. |
| AC-9 | met | Diff touches only README.md, CLAUDE.md and one added line of docs/design.md. |

No out-of-scope changes.
