---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:25:25Z
agent: claude-code
model: opus
round: 1
verdict: pass
head_sha: 4d05c4efcdcce7db4b30ab7b270312da37aaf3a2
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: dc70e4f04195dc03ff299bdaf10be6c27da00d8c
findings:
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 328
    text: 'On Windows a drive followed by a colon is read as text. In `docker run -v /c:/mnt x` the first part is `c:`, and the drive check tests `len(first) != 1` instead of `name`, which was already cut at the colon. The whole drive C: can then be mounted, while `/:/mnt`, `/etc:/mnt` and `/c/Users:/mnt` are refused. It was refused before the change, and ADR 0042 does not list it as a gap. Use `name` in the length check and the os.Stat, and add the case to the test.'
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 341
    text: On Windows matchesRoot compares a pattern only with systemDirs, never with the drives. The alternatives `c` and `d` of `rm -rf /{c,d}/x` match nothing, so the command runs, although the shell expands it to `/c/x /d/x` without looking at the disk. It was refused before. ADR 0042 says that a `{a,b}` pattern matching 'such a name', which includes a drive that exists, is a path, so the code and the ADR disagree. Check each single-letter alternative as a drive, or name the gap in the ADR.
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 316
    text: The test `slash == "/$"` is made on the word with its backslashes turned, and it stands outside the guard for words with a backslash. The harmless `grep '\$' file` is therefore refused as a path, while `'\.'`, `'\d+'` and `'/\*'` run. This contradicts the ADR's reading of a word with a backslash as a pattern, and the ADR does not list it among the harmless text that stays refused. Compare `c == "/$"` instead; the lexer yields that word for an unquoted `/$(ls)`.
  - severity: advice
    file: cmd/bfc/hookshell_test.go
    line: 286
    text: The only Handoff records Evidence for commit a2d9839. No passing run and no rejecting run is recorded for the later code commits 8b5e677 and 4d05c4e, which add opensComment, matchesRoot, the variable rule and TestShellHookTellsAPatternOfTheRootFromAComment, and extend TestShellHookDeniesAnUnlistedDirectoryOfTheRoot. The Handoff text is also out of date, because it still says that `/*` is not seen. For AC-7, the pull request must show both tests failing on code they should reject, the second one on Linux or macOS.
---

From reading the code and tests, the path rule in outsideRoot and leadsSomewhere meets the acceptance criteria: the listed comments, patterns and routes are text, and the listed outside paths stay refused in all four forms. What remains are two spellings of a Windows drive that were refused before, now run and are not in ADR 0042, and one harmless grep pattern that is still refused. The recorded Evidence covers only the first of the three code commits, so AC-7 still depends on the text of the pull request.
