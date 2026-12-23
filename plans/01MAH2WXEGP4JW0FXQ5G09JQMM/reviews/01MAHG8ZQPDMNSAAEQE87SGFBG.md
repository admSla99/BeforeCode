---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T13:08:30Z
agent: claude-code
model: opus
round: 2
verdict: pass
head_sha: 4884aac32a717164040d06c4f47837c4e1cd0b3c
base_sha: bea2c63ff3498396ea8784fe7c4e8b6424dc9874
plan_blob: 8ddd21b5f008ec9c18323d19ce54677978b981eb
findings:
  - severity: advice
    file: internal/shellgate/shellgate.go
    line: 232
    text: 'The `<` case does not know a duplicated input descriptor. In `<&0` or `<&-` the & that follows is read as a separator, so the command is cut there. `git push origin x <&0 --force` becomes the parts `git push origin x` and `0 --force`, and `git push origin <&0 main` loses its refspec, though bash passes both on to git push. The First mate''s prefix list refuses such a line because of the part that starts with `0` or `-`. A Task, and `commands: all`, let it pass when gate.allow has `git push`. The base had this gap too, and ADR 0042 says the gate does not stop evasion, so it does not block. Reading <&n and <&- as >&n is read would close it; TestARedirectionDoesNotEndTheCommand covers only the output forms.'
  - severity: advice
    file: internal/shellgate/fixed.go
    line: 181
    text: 'pushDenial compares the destination only with the short name of the default branch, after removing `refs/heads/`. With `commands: [git push]` these lines pass the First mate''s list and the fixed denials, and the hook answers `allow`, although git can update main with each: `git push origin heads/main`, `git push origin :` (all matching branches), `git push origin ''refs/heads/*''`, and `git push --branches origin` from another branch (the newer name of --all). This plan did not change the refspec rules and a Task has the same gap, so it does not block, but AC-12 says a push to the default branch is refused in all three cases. Refusing `:`, a destination with `*`, `heads/<default>` and `--branches` would be a small addition here or in an issue of its own.'
---

The blocking finding of the previous round is fixed: a command with any redirection is now also judged without its redirection words, with tests in shellgate and through the First mate's hook. I found no new blocking problem in the fix or in the rest of the change, only two narrow push forms that the base missed too. I judged by reading only; no tests were run, and the real runs of AC-4, AC-5, AC-6, AC-11 and AC-13 are known only from the Handoff and the ADR.
