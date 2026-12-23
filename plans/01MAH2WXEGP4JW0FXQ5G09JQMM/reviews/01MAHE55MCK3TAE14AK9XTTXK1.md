---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:31:28Z
agent: claude-code
model: opus
round: 2
verdict: blocking
head_sha: 854027b6dcdac02e4569736588972d72ee2722ea
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: 8ddd21b5f008ec9c18323d19ce54677978b981eb
findings:
  - severity: blocking
    file: internal/shellgate/shellgate.go
    line: 90
    text: 'The new case takes any # after a blank for a comment, also inside a parameter expansion, where bash reads it as text. Take `v=${line%% #*}; git push --force origin x`, whose first part is the usual way to strip a trailing comment. parse does not track `${...}`: it ends the word at the blank, sees ` #`, and skips to the newline. The only part left is `v=${line%%`, which Commands() strips as an assignment. Fixed, the table and the path check then see no command. Bash runs the force push. At c7ee0a6 the same line was split at the `;` and refused with `no force push`, so this fix introduced the gap. Dynamic is set, but only firstmateRefusal looks at it. With `commands: all` judgeFirstmate replaces that refusal with table(), and judge() for a Task never reads Dynamic, so both answer `allow`. A push to the default branch, `git update-ref refs/beforecode/plans HEAD`, `curl` and paths outside the worktree are hidden the same way. This breaks AC-12, whose denials must hold in all three cases, and it changes what the gate refuses to a Task, which the plan puts out of scope. Do not start a comment inside an open `${...}` (or `$((...))`), or when unsure judge both readings: the rest of the line as commands, and the lines after it. Add this line to refusedAlways and to TestACommentHidesNoCommand; no comment test has a # inside an expansion.'
  - severity: advice
    file: internal/shellgate/shellgate.go
    line: 90
    text: 'A comment directly after a parenthesis is still not recognised, because ( and ) are missing from the preceding characters. In `(# it''s`, newline, `git push --force origin x`, newline, `#'')`, the apostrophe still opens a quote that hides the push. By default the parenthesis makes the line Dynamic and it is refused. With `commands: all` and for a Task it passes. This gap is older than the fix, but it is the same form as the previous finding. A # after ( can be added safely; after ) it is ambiguous, because `$(ls)#x` is a word.'
  - severity: advice
    file: internal/shellgate/shellgate.go
    line: 78
    text: 'A carriage return only sets Dynamic, which nothing reads with `commands: all` or for a Task. If Git Bash drops the character, as the comment says, then a backslash, a carriage return and a quote still hide the following lines from the fixed denials there. The new test checks only the Dynamic flag, not that the gate refuses such a line under `all`.'
  - severity: advice
    file: docs/adr/0051-what-a-session-starts-with.md
    line: 53
    text: 'Decision 6 says that a substitution and a redirection to a file are refused unless `commands` is `all`. Since this fix a comment and a carriage return are refused too, also in a line of allowed commands such as `git log # why`. Neither the ADR nor the firstmate skill says so.'
---

The blocking finding of the previous round is fixed for its lines: a quote in a comment no longer hides the next line, and by default every comment is refused to the First mate. The new comment rule also fires inside `${...}`, where bash has no comment, so the rest of the line is dropped unjudged. With `commands: all`, and for every Task, a force push after `${line%% #*}` now passes, though the lexer caught it before this fix. I judged by reading; no tests were run.
