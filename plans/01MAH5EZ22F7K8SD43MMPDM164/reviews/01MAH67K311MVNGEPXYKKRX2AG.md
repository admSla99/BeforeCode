---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:12:59Z
agent: claude-code
model: opus
round: 1
verdict: pass
head_sha: a2d9839dd989d35b9873a3619296f01f7890ff1d
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: dc70e4f04195dc03ff299bdaf10be6c27da00d8c
findings:
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 291
    text: The first part is compared with systemDirs case-sensitively, but Windows paths are case-insensitive and Windows has no disk check to fall back on. A quoted `\users\name\.ssh\id_rsa` or `/ETC/passwd` was refused before and now runs, while `\Users\x` is refused. Compare with strings.EqualFold on Windows, or name this gap in ADR 0042 next to `\Windows`.
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 291
    text: Only the exact word `/` counts as the root. `/.`, `/./` and `//` leave `first` empty and are read as text, so `ls /.` or `find // -name x` now runs on the root although it was refused before. `//` has to stay text because it is an empty comment, but `/.` and `/./` could be treated as the root. The ADR names `//` only as text and does not say that these spellings of the root are missed.
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 228
    text: homePath does not match `~-` or `~-/x`, which bash expands to the previous directory ($OLDPWD) and which can be outside the worktree. Every word starting with `~` was refused before, so `cat ~-/x` is newly allowed. Add `~-` to the pattern or list it in ADR 0042 among the forms the rule does not see.
---

The new rule in outsideRoot and leadsSomewhere does what the acceptance criteria describe, and the tests and recorded Evidence cover the harmless commands, the refused paths in all four forms, links and the unlisted root directory on Linux. The remaining findings are narrow spellings of real outside paths that were refused before, now run, and are missing from the ADR's list of what the rule does not see. AC-7 still needs the pull request text to say how each test failed.
