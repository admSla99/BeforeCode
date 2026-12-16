---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-16T19:35:19Z
agent: claude-code
plan: 01MA020TM994VCG0930AGSQVJJ
pr: 204
head_sha: 75ae667f80d06e681ac7aa0903562fa56184aa18
base_sha: 23fd8f9bca794664bcf5d57e02450c8792c5213f
plan_blob: 7a3df280e69efc90ef9d644a9e8b6df26616fc94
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
  AC-10: met
  AC-11: met
out_of_scope: []
---

11 met, 0 not met, 0 cannot verify.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `needsPlan` asks `cfg.Exempted` after `exemptDirs`; `TestHookAllowsExemptPathsWithoutAPlan` allows `docs/guide.md` with no output and blocks `cmd/bfc/main.go` with the `bfc start <id>` reason. |
| AC-2 | met | `TestHookAllowsExemptPathsInEveryPlanState` writes `docs/guide.md` with a Current plan in draft, in-review, approved, in-progress, done and closed. |
| AC-3 | met | `internal/config/exempt.go` matches segments with `path.Match`, `**` and the trailing `/`; `TestExemptedMatchesTheGlobsOfClaudeExempt` has every example of the criterion. |
| AC-4 | met | The hook passes `caseInsensitiveFS` as `foldCase`; the hook test expects `Notes/` to allow `notes/a.txt` only on Windows and macOS, and the matcher test covers `Docs/` vs `docs/guide.md` with and without folding. |
| AC-5 | met | `Parse` runs `checkExempt` on each entry (empty, absolute, backslash, `..`, invalid glob) with an error naming `claude.exempt` and the entry, and refuses the key below version 7 naming version 7; config tests cover each case, `TestDoctorRefusesAnInvalidExemptEntry` the doctor. |
| AC-6 | met | With an empty list `Exempted` is false, so `needsPlan` decides as before; `writeExempt` and the doctor case print nothing without the key; the existing prime goldens are unchanged and the new tests check the output without the key. |
| AC-7 | met | The fast path returns on `!cfg.Enforce()` and `checkEdit` keeps that case; `TestHookWithExemptPathsAndEnforceOrABrokenConfig` allows `main.go` with `enforce: false`. |
| AC-8 | met | `writeExempt` in `cmd/bfc/prime.go` adds the line with the entries (capped at `primeListLimit`); golden `TestPrimeNamesTheExemptPaths` and `TestPrimeCommandReadsTheExemptPaths`. |
| AC-9 | met | `checkClaudeHook` passes with `; edits without a plan: …` when the list is set and enforce is on; `TestDoctorNamesTheExemptPaths`. |
| AC-10 | met | `config.Version` is 7 and `Render` writes `exempt` only when set; the init test checks `version: 7` without `exempt` and that the file parses; the version 6 binary on `main` refuses a newer version with "run bfc update", which the parse test now shows for version 8. |
| AC-11 | met | The fast path reads the config (a file read) before `needsPlan`; `TestHookAllowsAnExemptEditWithOneGitStart` counts one git start with `GIT_TRACE`. |

No out-of-scope changes.
