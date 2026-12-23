---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:31:11Z
agent: claude-code
plan: 01MAH5EZ22F7K8SD43MMPDM164
pr: 315
head_sha: 75552821110efa13347343df61648f9509aa2898
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: dc70e4f04195dc03ff299bdaf10be6c27da00d8c
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: cannot-verify
out_of_scope:
  - cmd/bfc/hookshell.go also takes for a path a shell pattern for a name in the root (matchesRoot, /. and /:), with an exception for the /* that opens a comment (opensComment), which the approach does not call for (asked in open Question 01MAH7ST1QVZWTRNHYGP3K5SFF).
  - cmd/bfc/hookshell.go also takes for a path a first part that holds a variable or a substitution, such as /$DIR, which the approach treats as text (asked in open Question 01MAHDQPDZ194Z4X6XQ93DWJBA).
---

**6 met, 0 not met, 1 could not verify.**

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `TestShellHookRunsTextThatOnlyLooksLikeAPath` runs the 12 commands it labels as the table of #314 and the listed extras, alone, joined and behind `bfc evidence run --`; the rule in `leadsSomewhere` takes them for text. |
| AC-2 | met | `TestShellHookDeniesEveryPathThatLeadsOutside` covers every listed path in all four forms, with `/c/x` and `//server/share/x` on Windows. |
| AC-3 | met | The test refuses `/tmp/no-such-dir/new`, `TestShellHookFollowsALinkThatLeadsOut` covers a link, and `followLinks` is unchanged. |
| AC-4 | met | On Linux and macOS `os.Lstat` looks the first part up in `/`; the Linux container reading of T-1 rejects without it and passes with it (at a2d9839). |
| AC-5 | met | The test of the manual run now expects all 43 commands to run; no other existing test is changed. |
| AC-6 | met | ADR 0042 says which words are paths and names the three gaps of the criterion, among others. |
| AC-7 | cannot-verify | The pull request says how each of the six tests failed, but the recorded readings stop at a2d9839: `TestShellHookTellsAPatternOfTheRootFromAComment` and the later extensions of other tests have no recorded failing run, only the description's claim. |

Out-of-scope changes:

- `cmd/bfc/hookshell.go` also takes for a path a shell pattern for a name in the root (with an exception for the `/*` that opens a comment); the approach does not call for it (open Question 01MAH7ST1QVZWTRNHYGP3K5SFF).
- `cmd/bfc/hookshell.go` also takes for a path a first part with a variable or a substitution, which the approach treats as text (open Question 01MAHDQPDZ194Z4X6XQ93DWJBA).

CI for head 7555282 was still running when this was checked, and no test was run for this check.
