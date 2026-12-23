---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:35:00Z
agent: claude-code
model: opus
round: 2
verdict: blocking
head_sha: efcedd1acdf4ba9cc32199b1e55f9333fd876340
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: 8ddd21b5f008ec9c18323d19ce54677978b981eb
findings:
  - severity: blocking
    file: cmd/bfc/hookshell.go
    line: 264
    text: 'The path check is skipped for every command of the First mate whose first word is `bfc`, on the ground that its bfc commands take IDs and texts and no path. That holds for the words of `firstmateCommands`, but not for the other bfc commands that `commands: all` or a configured prefix lets through. `bfc export <id> -o ../x` or `-o ~/notes.md` writes a file (cmd/bfc/export.go:54), and `bfc check find --body-file <path>` takes a file path. With `commands: all`, `table` does not refuse bfc, `fixed` skips the words, and the hook answers `allow`, so the First mate writes outside the worktree. A Task is refused the same line. This breaks AC-12 (`all` lets it run what a Task may) and the Approach and ADR 0051, which say the fixed denials hold in every case except the Gates. Skip the check only when the second word is one of `firstmateCommands`, and add a test that `bfc export bfc-7k2m -o ../x` is refused with `commands: all`.'
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 264
    text: The skip also covers the file of an input redirection, because the lexer makes it a word of the same command and does not set Redirect for `<`. So `bfc edit <id> --plan --stdin < ../secret` passes in every configuration, and the content goes into a plan that is synced. The hook did not check this before the plan either, and the First mate has the Read tool, so it is no new right. It does contradict the statement in ADR 0051 that what its bfc commands name is text. Judge the target of `<` as a path, or say so in the ADR.
---

The blocking finding of round 1 is fixed: a Grill or write-plan session inside the First mate gets no allow decision any more, and a test covers it. The fix commit also exempts every bfc command of the First mate from the path check, though some bfc commands do take file paths. With `commands: all`, or a configured prefix such as `bfc export`, the First mate can therefore write outside the worktree, which a Task may not do.
