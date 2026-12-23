---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:24:48Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: c7ee0a61b2bf3b82b5342e9d981788096a9fa5b3
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: 8ddd21b5f008ec9c18323d19ce54677978b981eb
findings:
  - severity: blocking
    file: internal/shellgate/shellgate.go
    line: 86
    text: 'parse has no case for a # that starts a comment, so it reads a quote inside a comment as an opening quote. Take the two-line command `git log # it''s` followed by `rm -rf src #''`. The lexer sees one part, `git log # "its\nrm -rf src #"`, with neither Dynamic nor Redirect set. firstmateRefusal and Fixed both pass it. Bash ends the comment at the newline and runs `rm -rf src`. The same form hides `git push --force`, `git update-ref refs/beforecode/plans HEAD`, or `CLAUDECODE= bfc approve <id>`, which goes around the words check of ADR 0049. The lexer gap is older, but before this plan the hook gave the First mate no decision, so its --allowedTools in dontAsk mode still judged the line. Now cmd/bfc/hookshell.go:90 answers `allow`, which overrides that list. This breaks AC-12: every other command must be refused by default, and the fixed denials must hold in all three cases. An apostrophe in an ordinary comment (`# don''t`) is enough to trigger it. Make parse skip an unquoted # at the start of a word up to the newline, or set Dynamic and refuse it also under `commands: all`. Add tests for this line in TestTheFirstMateReadsWithCommands, in refusedAlways and in the shellgate tests; none has a comment outside the heredoc cases.'
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 270
    text: The path check still treats the search pattern of the First mate's reading commands as a path. `gh run view 5 --log-failed | grep '/login'`, `grep '\.go'` and `git log --grep=/api` are refused with `no path outside the worktree`, although they name no path. These are ordinary uses of the commands that AC-12 gives it, and the refusal does not tell the agent what to change. Skip the pattern of grep and the value of --grep, or say in the refusal that a word starting with / or \ is read as a path.
---

The role table, the three config layers, bfc config, the skill list and the doctor check match the criteria and have tests. AC-12 is not met: the lexer does not know shell comments, so a quote in a # comment hides the following lines, and the new outright allow lets the First mate run any command that way in the default configuration. I judged this by reading; no tests were run, and the real runs of AC-5, AC-6, AC-11 and AC-13 are known only from the Handoff and the ADR.
