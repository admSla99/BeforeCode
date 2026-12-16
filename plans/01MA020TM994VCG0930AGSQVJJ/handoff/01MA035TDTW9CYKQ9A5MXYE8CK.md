---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-16T18:52:30Z
agent: claude-code
task: T-1
done: true
---

Config version 7 with claude.exempt, its validation and the glob matcher Config.Exempted.

## Changed
- internal/config/config.go: Version 7, Config.Exempt, claude.exempt read from a YAML node (must be a list of strings), "claude.exempt needs version 7" under older versions, each entry checked, Render writes the key with a comment only when set.
- internal/config/exempt.go: Config.Exempted(rel, foldCase) with *, ?, [...] per segment (path.Match), ** across segments, trailing / = only under the directory; a pattern without / also covers a directory; checkExempt refuses empty, absolute (/ or drive letter), backslash, .. and invalid globs.
- Config holds a slice now, so it is no longer comparable: tests use reflect.DeepEqual.
- Commit 2e68cc3.

## Acceptance criteria
- AC-3: covered by TestExemptedMatchesTheGlobsOfClaudeExempt.
- AC-4: the matcher part is covered (foldCase cases in the same test); the OS choice comes with the hook in T-2.
- AC-5: config part covered by TestParseRejectsInvalidFilesNamingTheProblem (exempt cases); doctor reports a config error through its config check as before.
- AC-10: TestRenderWritesTheExemptPathsOnlyWhenSet, the init test in cmd/bfc/init_test.go (version 7, no exempt), and the "newer version" case now uses version 8.

## Tests
go build ./...; go test -count=1 ./internal/config ./internal/doctor; go test -count=1 ./cmd/bfc -run 'Init|Config': all pass.

## Left
none

## Questions
none
