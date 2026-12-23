---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:54:46Z
agent: claude-code
model: opus
round: 1
verdict: pass
head_sha: d37a4eb8b192481ff19af5f2d7911ce20649a644
base_sha: bea2c63ff3498396ea8784fe7c4e8b6424dc9874
plan_blob: 8ddd21b5f008ec9c18323d19ce54677978b981eb
findings:
  - severity: advice
    file: internal/shellgate/shellgate.go
    line: 135
    text: 'The part without its redirections is added only when the redirection stands before the command name. One between the command and its subcommand still hides the subcommand: `git 2>&1 push --force origin x` is read as the git command `2`, and `git >log push --force origin x` as `log`. In the same way `CLAUDECODE= bfc >x approve <id>` shows `x` where the Gate should be. The default list of the First mate refuses these lines, but a Task and `commands: all` let them pass. The base had the gap too, and ADR 0042 says the gate does not stop evasion, so it does not block. Adding the stripped part whenever any word belongs to a redirection would close it; TestALeadingRedirectionHidesNoCommand covers only leading ones.'
  - severity: advice
    file: internal/shellgate/shellgate.go
    line: 84
    text: readings parses the whole rest of the text again for each line with a possible comment and appends all its parts, so the work and the number of parts grow with the square of the comment lines. A Task that writes a file of 1000 comment lines among 2000 lines through `cat > f <<'EOF'` gives about a million parts, and fixed then runs the path check on each word of them. The hook may become slow enough to time out. Keep only parts not seen yet, or stop a reading where it meets an earlier one at the same unquoted line start. No test has a long text with many comments.
  - severity: advice
    file: cmd/bfc/config.go
    line: 72
    text: The refusal inside an agent rests on insideAgent alone, and the shell gate has no rule for `bfc config set`. A Task may run any bfc command, so `env -u CLAUDECODE bfc config set firstmate.commands all` passes its gate and gives the developer's First mate, which works in their own checkout, every command a Task may run. The Gates are refused to a Task by the shell gate whatever the environment says. Refusing `bfc config set` and `unset` there too, or also when BFC_RUN is set, would make this setting as safe.
  - severity: advice
    file: internal/shellgate/shellgate.go
    line: 65
    text: The plan puts any change to what the shell gate refuses out of scope, but the handling of comments, carriage returns, `>&2foo`, leading redirections and writes to the plans ref also changes what a Task is refused. ADR 0042 records the comment rule, and Question 01MAHEJGYSBV427JKRNFM93R7R asks the developer about the departure but is still open. The pull request should name the departure, and the Question should be answered before the merge.
---

The role table, the three config layers, bfc config, the skill list, the doctor check and the First mate's commands match the acceptance criteria and have tests. The lexer now judges the rest of the text after each possible comment, which closes the comment gaps of the earlier rounds, and I found only narrow gaps that the base had too. I judged by reading only; no tests were run, and the real runs of AC-4, AC-5, AC-6, AC-11 and AC-13 are known only from the Handoffs and the ADR.
