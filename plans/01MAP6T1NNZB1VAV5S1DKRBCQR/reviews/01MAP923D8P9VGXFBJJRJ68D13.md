---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-25T09:38:37Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 12927d744549fa917c76a1be77d8c751b18d4556
base_sha: 3a2533ba4197deb54db194f061817e235fb4b77d
plan_blob: 62664cd17a056aca0be6dd0375ef77c44f56d7c3
findings:
  - severity: blocking
    file: internal/shellgate/rtk.go
    line: 41
    text: For `rtk run -c <line>` (also `--command`, and with err, test and summary) behindRtk returns only the value of -c and drops all other words. The lexer keeps the file of a redirection as a word of the part, and the path check in cmd/bfc/hookshell.go sees only Commands(). So `rtk run -c "echo x" > ../outside.txt` and `rtk run -c cat < ~/.ssh/id_rsa` yield just `echo x` and `cat`, pass 'no path outside the worktree', and a Task gets an outright allow. Before this change the word was judged and the command denied, and `sh -c` still keeps its words. Return the remaining words for judging as well, and add tests with > and < behind `rtk run -c`.
  - severity: blocking
    file: internal/shellgate/rtk.go
    line: 91
    text: BehindRtk panics with index out of range when the line for the shell is empty. For `rtk run -c` without a value, `rtk run -c ""`, `rtk err ""` or `rtk proxy ""`, behindRtk returns (nil, ""). The guard `line != "" || len(command) == len(words)` is then false, words becomes nil, and the loop condition reads words[0]. firstmateRefusal calls this for every part, so `bfc hook shell` crashes with a stack trace instead of giving the First mate the refusal that names what it may run. Return p.Words when command is empty, and test these forms.
  - severity: blocking
    file: cmd/bfc/firstmate.go
    line: 57
    text: 'Prefixes are now compared only with p.BehindRtk(), so a prefix in roles.firstmate.commands that itself starts with rtk can no longer match. With `commands: [rtk gain]` or `[rtk go test]`, the words become `gain` or `go test` while the wanted prefix is still `rtk gain` or `rtk go test`. The hook refuses a command that the config permits and that passed before this change. withRtk still keeps such an entry in --allowedTools, so the two lists disagree. Match the prefix against p.Words as well as BehindRtk(), and add a test with such an entry.'
  - severity: advice
    file: docs/adr/0059-commands-behind-rtk.md
    line: 29
    text: The real run of AC-8 cannot be checked yet. The Handoff of T-2 only says that it passed and goes into a pull request comment, without commands or results. The comment should cover both kinds of repository, the Task's git status, add and commit, the First mate's git log, the review of a diff that rtk cuts, and the same review without rtk on PATH.
---

The unwrapping, the tool lists, the prompts and dontAsk match the criteria for the commands they list. The new rtk code loses redirected paths behind `rtk run -c`, which opens a hole in the fixed denial for paths outside the worktree. It also panics on an empty rtk line in the First mate's hook, and stops configured First mate prefixes that start with `rtk` from matching.
