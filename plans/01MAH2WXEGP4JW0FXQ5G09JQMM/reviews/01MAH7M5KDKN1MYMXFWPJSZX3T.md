---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:37:19Z
agent: claude-code
model: opus
round: 3
verdict: blocking
head_sha: d561e7fff6ce873b675ded7888068df7b9222734
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: 8ddd21b5f008ec9c18323d19ce54677978b981eb
findings:
  - severity: blocking
    file: cmd/bfc/hookshell.go
    line: 265
    text: 'The `continue` skips every word of a First mate `bfc` command, including the target of an output redirection. In shellgate.go the lexer handles `>` by setting Line.Redirect and making the target an ordinary word of the same part. By default firstmateRefusal refuses such a line. With `commands: all` that refusal is replaced by `table`, which has no rule for bfc. `fixed` then reaches this skip because words[1] is in firstmateCommands, and the hook answers `allow`. So `bfc show bfc-7k2m > ../x`, `bfc list --json > ~/notes.md` and `bfc show bfc-7k2m >> ~/.bashrc` write outside the worktree, while a Task is refused the same lines with `no path outside the worktree`. This breaks AC-12 (`all` lets it run what a Task may) and ADR 0051, which says the fixed denials hold in every case except the Gates. The ADR''s new sentence covers only a file read with `<`. Do not skip the check when line.Redirect is set, or have the lexer mark redirection targets so that they are always judged. Add a test that `bfc show bfc-7k2m > ../x` is refused with `commands: all`; the present tests redirect only `go vet`, `go test`, `git log` and `echo`.'
---

The finding of round 2 is fixed for `bfc export -o` and has a test. The narrowed skip still leaves out the target of an output redirection. With `commands: all`, `bfc show <id> > ../x` or `> ~/notes.md` is allowed outright, though a Task is refused the same line.
