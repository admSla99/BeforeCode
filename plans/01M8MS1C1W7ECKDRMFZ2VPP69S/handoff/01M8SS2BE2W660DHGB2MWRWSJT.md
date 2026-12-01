---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T21:44:42Z
agent: claude-code
task: T-1
done: true
---

Test harness for the install scripts in internal/install: fake release server and script runner.

## Changed
- internal/install/release_test.go: fakeRelease (wraps internal/update/updatetest: /releases/latest redirect, archives for host OS/arch, checksums.txt with bad-sum / missing-line / missing-archive options), fakeBinary (sh script on Unix, testdata/fakebfc built once with a BFCTAG overlay on a Windows host; prints "bfc <tag>" for `bfc version`), run (env merged on top of os.Environ, never t.Setenv; returns exit code and combined output), hasSh, exeName.
- internal/install/testdata/fakebfc/main.go: the fake bfc.exe.
- internal/install/harness_test.go: tests of the harness.
- Commit: "Test harness for the install scripts: fake release and script runner (bfc-7eck T-1)".

## Acceptance criteria
- None directly; T-1 is the harness that the AC-1..AC-10 tests in T-2 and T-3 use.

## Tests
- go test ./internal/install (3 pass on Windows), go build ./..., golangci-lint run ./internal/install/...: clean.

## Left
- none. Note for T-2: on a Windows host, run install.sh under Git Bash with a fake `uname` on PATH reporting Linux, so the sh tests can run locally; Linux/macOS use the real uname.

## Questions
none
