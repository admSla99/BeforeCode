---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:29:39Z
agent: claude-code
model: opus
round: 1
verdict: pass
head_sha: 66d5375cb33b8fd495dad874982f83bcbcd56caf
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: dc70e4f04195dc03ff299bdaf10be6c27da00d8c
findings:
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 358
    text: matchesRoot misses two brace forms that were refused before the change. In `rm -rf /{,x}` the shell expands the empty alternative to `/`, but strings.FieldsFunc drops empty fields, so only `x` is compared and the command runs. In `cat /{x/y,etc/passwd}` leadsSomewhere cuts the first part at the first slash, so only `{x` is compared and the alternative `etc/passwd` is never seen. ADR 0042 names only braces inside a name and ranges as unseen, and says that `{a,b}` for a system directory or the root is a path. Treat an empty alternative as the root and compare the first part of each alternative of the whole brace group, or name both forms in the ADR.
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 318
    text: The root is recognised as `.` or `:` only when that is the whole first part. In `docker run -v /.:/mnt x` the first part is `.:`, and the name cut at the colon is `.`, which is no system directory and no drive. On Windows the command therefore runs, although `/:/mnt` and `/.` are refused and it was refused before the change; on Linux and macOS os.Lstat("/.") catches it. Compare the name after the cut at the colon with `.` as well.
  - severity: advice
    file: cmd/bfc/hookshell_test.go
    line: 286
    text: The only Handoff records Evidence for commit a2d9839. No passing or rejecting run is recorded for the later code commits 8b5e677, 4d05c4e and 66d5375, which add opensComment, matchesRoot, the variable rule, the drive cases and TestShellHookTellsAPatternOfTheRootFromAComment, and extend TestShellHookDeniesAnUnlistedDirectoryOfTheRoot. The Handoff text is also out of date, because it still says that `/*` is not seen. For AC-7 the pull request must show both tests failing on code they should reject, the second one on Linux or macOS.
---

From reading the code and tests, outsideRoot and leadsSomewhere do what the acceptance criteria say: the listed comments, patterns and routes are text, and the listed outside paths stay refused in all four forms, with links followed and existing root directories checked on Linux and macOS. What remains are a few brace and mount spellings of the root that were refused before, now run and are not named in ADR 0042. The recorded Evidence covers only the first of the three code commits, so AC-7 still depends on the text of the pull request.
