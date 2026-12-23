---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:34:42Z
agent: claude-code
model: opus
round: 3
verdict: pass
head_sha: da3193e264c5875f684882fae945f7b3694fbcad
base_sha: 2657671ce772420fe9249dc0e8658261cb120245
plan_blob: 074a4ee70b35b36a8d52e1229c9121684704315b
findings:
  - severity: advice
    file: internal/shellgate/refused.go
    line: 63
    text: lookUp lowercases the program name, so `CURL x` is refused, but lookUpGit then calls gitSubcommand (fixed.go:92), which compares commandName(words[0]) with "git" case-sensitively. On Windows, where the shell can find git.exe under any case, `GIT push --force origin x` or `GIT stash` gets an empty subcommand and passes both steps. Lowercase the name in commandName or gitSubcommand so that both steps agree, and add a test.
  - severity: advice
    file: internal/shellgate/shellgate.go
    line: 304
    text: stripPrefixes removes `time`, `command`, `exec` and `nohup` but not their options. In `time -p git push --force origin x` or `command -p curl x`, the option is then read as the command, so neither step refuses the line. Similarly, `function f { git push --force; }` keeps `function` as its first word. ADR 0042 does not list these forms among what the gate does not see. Skip the options of these prefixes (but keep `command -v` and `command -V` harmless), or name the gap in the ADR.
---

Both blocking findings of round 2 are fixed: keywords and wrappers are now stripped in Line.Commands(), which the fixed denials, the path check and the table share, and git branch listings accept separate option values and --abbrev. The new tests cover the reported forms, including a force push and a default-branch push in a condition or loop with git push in gate.allow. Only two narrow gaps in how a command is recognized remain, as advice; no tests were run in this review.
