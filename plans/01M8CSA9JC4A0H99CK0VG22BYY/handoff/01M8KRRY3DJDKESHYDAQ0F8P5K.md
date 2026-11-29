---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T13:44:07Z
agent: claude-code
task: T-5
done: true
---

e2e: a real v0.1.0 bfc updates itself to v0.2.0 from a local fake release server; a wrong checksum leaves v0.1.0

## Changed
e2e/update_test.go (new): builds bfc as v0.1.0 and v0.2.0 once (next to bfcBin, removed by TestMain), serves v0.2.0 through updatetest, copies v0.1.0 into a temp dir and runs it with BFC_RELEASES_URL. TestUpdateReplacesRunningBinary (update, then --version prints bfc v0.2.0, then a second update says already installed) and TestUpdateChecksumMismatchKeepsBinary.

## Acceptance criteria
AC-3: covered by TestUpdateReplacesRunningBinary; CI runs go test ./... on Linux, macOS and Windows, which includes e2e. Passed locally on Windows (running .exe replaced).
AC-7: covered for the real binary by TestUpdateChecksumMismatchKeepsBinary.

## Tests
go test ./e2e (6 passed), go test ./... (737 passed), golangci-lint run (0 issues).

## Left
none. Next: T-6 (doctor fix text and "update bfc" errors).

## Questions
none
