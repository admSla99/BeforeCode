---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:30:07Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: f058ec59957b322be2b30b58de05a9bcc30dbb1a
base_sha: 2657671ce772420fe9249dc0e8658261cb120245
plan_blob: 074a4ee70b35b36a8d52e1229c9121684704315b
findings:
  - severity: blocking
    file: internal/shellgate/refused.go
    line: 160
    text: AC-3 says the forms of git that only show or list run at once. branchReads compares each option with a fixed list that has `-a`, `-r`, `-v` and `-vv` but no joined short options. `git branch -av`, `-avv`, `-ra` and `-rv` therefore reach `return false` and are refused as "changes what the clone shares with the developer". `git branch -av` is a common way to list branches, so an unattended agent gets a false refusal that tells it not to look for another way. Accept clusters made only of the letters a, r, v, l and i, and add these forms to TestRefusedLeavesEverythingElseAlone, which now tests only `-a` and `-vv`.
  - severity: advice
    file: internal/shellgate/refused.go
    line: 45
    text: stripKeywords runs after Line.Commands() has unwrapped `bfc evidence run` and `bash -c`, and nothing unwraps again once the keyword is removed. `for i in 1 2; do bfc evidence run -- git stash; done` and `if bash -c 'curl x'; then ls; fi` therefore pass, although each form is refused by itself. ADR 0042 says commands are judged in a loop or condition, in `bash -c` and behind `bfc evidence run --`, and does not list this combination as a gap. The test covers only the single forms.
  - severity: advice
    file: internal/shellgate/refused.go
    line: 196
    text: hasFlag treats any single-dash word that contains the letter as the flag, including a value attached to another option. `git clean -fdx -enode_modules` deletes files, but the `n` in `-enode_modules` makes it count as a dry run, so it is allowed. Stop reading a cluster at an option that takes a value (`-e` for git clean).
  - severity: advice
    file: internal/shellgate/refused.go
    line: 73
    text: 'A command in unquoted backticks is not recognized: the lexer keeps the backtick in the word, so in "echo `curl x`" and "`curl x`" no command word equals `curl`, and the line runs. The unquoted `$(curl x)` is refused. ADR 0042 names only a substitution inside double quotes as unseen, so either handle backticks or add them to that sentence.'
  - severity: advice
    text: AC-8 rests only on a sentence in the Handoff of T-2 (a real run ended completed, and its gate.log has 8 lines and no verdict of a model). The Evidence holds no record of that run. Put the gate.log lines or the plan's final state in the pull request or in a comment on the issue, so that a person can check it.
---

The reviewer model is gone, step 2 is the planned table, gate.allow is read from the default branch, and the docs agree with the code. AC-3 is not met: branchReads refuses joined short options such as `git branch -av`, which only list, and no test covers them. The other findings are gaps in how the table reads some command forms, and missing Evidence for the real run.
