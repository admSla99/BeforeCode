---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T20:30:29Z
agent: claude-code
task: T-1
done: true
---

The shell gate reads the text of a heredoc of plain bfc commands as data, so the First mate can write an Intent, and its refusal says what passes.

## Changed
Commit 5ca9a39.
- internal/shellgate/heredoc.go (new) and Parse in shellgate.go: the text is data only when every command is a plain bfc command and its end is certain; otherwise it is judged as commands and the line is Dynamic.
- cmd/bfc/firstmate.go, hookshell.go: firstmateRefusal names what does not pass, the preset's commands and the heredoc form.
- The firstmate skill, ADR 0042 and docs/design.md.

## Acceptance criteria
- AC-1: covered by TestParseReadsTheHeredocOfABfcCommandAsData and TestFirstmateShellPreset
- AC-2: covered by TestParseJudgesTheHeredocOfAnyOtherCommandAsCommands and TestShellHookRunsABfcHeredocWithoutTheReviewer
- AC-3: covered by TestParseJudgesAnUncertainHeredocAsCommands
- AC-4: covered by TestShellHookRunsABfcHeredocWithoutTheReviewer
- AC-5: covered by TestFirstmateRefusalSaysWhatPasses
- AC-6: covered by TestPrimeFirstmatePrintsTheSkillAndTheDevelopersContext
- AC-7: a real First mate turn quoted the whole message in the Intent; the pull request records it

## Tests
go build ./... and go vet of both packages pass. The tests of internal/shellgate and the First mate, prime and shell gate tests of cmd/bfc pass; the new ones passed 3 times in a row. Each new or edited test failed against the old code or a broken guard. The full suite and golangci-lint are left to CI.

## Left
none

## Questions
none
