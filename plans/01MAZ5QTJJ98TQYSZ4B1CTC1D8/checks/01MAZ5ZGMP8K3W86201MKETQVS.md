---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T20:37:56Z
agent: claude-code
plan: 01MAZ5QTJJ98TQYSZ4B1CTC1D8
pr: 353
head_sha: 227c20f8204f5085135ac9aa6b2574eef197be03
base_sha: 90c0063d6768f1a24988b24bfef23084131682dc
plan_blob: 3825832b23f03194c24716f27f765884271ecc71
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
out_of_scope: []
---

**3 met, 0 not met, 0 could not be verified.**

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `schemaVersion` is 8 and `checkSchema` rejects any other version; `TestAnIndexFromBeforeGatesInWordsIsRebuilt` makes a version 7 index with the plan `in-review` and expects `done` on the next read (T-1 reading passed, rejects version 7). |
| AC-2 | met | `index.Check` reports another version as `written by another version of bfc`, the same test asserts it, and `bfc doctor` takes its result from `index.Check`. |
| AC-3 | met | `TestAnotherDerivedStateNeedsAnotherSchemaVersion` compares the Status of fixed Events with `testdata/derived-<schemaVersion>.txt` and its failure says to bump `schemaVersion` (T-1 reading passed, rejects the old `core.Derive`). |

No out-of-scope changes.
