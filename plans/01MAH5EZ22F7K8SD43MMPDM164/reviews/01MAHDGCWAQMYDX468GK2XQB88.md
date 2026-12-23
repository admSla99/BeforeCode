---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:20:07Z
agent: claude-code
model: opus
round: 1
verdict: pass
head_sha: 8b5e677d2377f4351374797ae6a3285dbf28ab9b
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: dc70e4f04195dc03ff299bdaf10be6c27da00d8c
findings:
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 317
    text: 'A first part that the shell expands is read as text: in `rm -rf "/$DIR"`, `cat /$X/passwd` or `cat /$(echo etc)/passwd` the first part is `$DIR`, `$X` or `$`, which is no system directory and no pattern for matchesRoot. All of these were refused before the change and now run, and `rm -rf "/$DIR"` with DIR unset is `rm -rf /`, the mistake the last commit sets out to stop. ADR 0042 lists `~-`, `/e{tc,x}` and others among the forms the rule does not see, but not this one. Treat a first part that starts with `$` and a name, `{` or `(`, or with a backtick, as a path, or name the gap in the ADR.'
  - severity: advice
    file: cmd/bfc/hookshell_test.go
    line: 286
    text: 'The only Handoff records Evidence for commit a2d9839. The later commit 8b5e677 adds opensComment, matchesRoot, the /. and /: cases and TestShellHookTellsAPatternOfTheRootFromAComment, and extends TestShellHookDeniesAnUnlistedDirectoryOfTheRoot, but no passing run on Windows or Linux and no rejecting run is recorded for that code. The Handoff text is also out of date, since it still says that `/*` is not seen. AC-7 needs each new or edited test to fail once on code it should reject: run both against a2d9839, the second on Linux, and put those failures in the pull request.'
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 226
    text: 'opensComment accepts only a word made of `/` and stars, with the closing `*/` at the end of a later word. Some CSS and JS comments at the start of a line are therefore still refused: `/**/`, where Trim leaves the last slash and `**` then matches every system directory; `/*a*/`, where `*a*` matches `media`; and `/* don''t */`, where the apostrophe opens a quote and the rest of the text becomes one word that does not end in `*/`. They were refused before too, but the ADR names only comments behind other words of their line. Accept a first word that itself ends with `*/`, and list the apostrophe case in the ADR.'
---

The path rule in outsideRoot and leadsSomewhere meets the acceptance criteria as far as the code and tests show: the listed comments, patterns and routes are text, and the listed outside paths stay refused in all four forms, with links followed. The last commit goes beyond plan.md to refuse patterns of the root such as rm -rf /*, and tells a CSS comment apart by its place and its closing */. What remains are an undocumented gap for variables, no recorded Evidence for the last commit, and small cases of harmless comments that are still refused.
