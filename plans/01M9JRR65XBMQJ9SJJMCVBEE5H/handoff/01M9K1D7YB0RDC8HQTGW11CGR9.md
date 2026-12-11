---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T17:11:28Z
agent: claude-code
task: T-9
done: true
---

The Desktop app records the bfc it uses in <UserConfigDir>/bfc/desktop.json at start-up

## Changed
desktop/internal/bfccli/record.go: DesktopFile(configDir) and Record(configDir, bfc): absolute path, added once, other entries kept, written through a temp file and rename; a file that is not valid JSON is left alone and reported. desktop/main.go: recordBfc after bfccli.New, only when a bfc was found; errors are logged, never stop the start. Format {"bfc": ["<abs path>", ...]} for T-7 (bfc doctor). Commit 4d976eb.

## Acceptance criteria
AC-20 (Desktop half): covered by TestRecordAddsThePathOnce; also TestRecordKeepsOtherEntries, TestRecordMakesThePathAbsolute, TestRecordLeavesABrokenFile. The doctor half (dropping missing entries) is T-7.

## Tests
desktop: go test ./... pass; golangci-lint no issues.

## Left
none

## Questions
none
