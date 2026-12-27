---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-27T20:09:16Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go test -count=3 -v ./internal/room
    result: passed
    rejects: false
    output: |-
      === RUN   TestAC2Fits
      === PAUSE TestAC2Fits
      === RUN   TestParseLinux
      === PAUSE TestParseLinux
      === RUN   TestParseMacOS
      === PAUSE TestParseMacOS
      === CONT  TestAC1ReadThisComputer
          room_test.go:20: 1 logical processors, 0.98 idle, 3.37 of 5.76 GiB available: room for 1
      --- PASS: TestAC1ReadThisComputer (1.00s)
      === CONT  TestParseMacOS
      --- PASS: TestParseMacOS (0.00s)
      === CONT  TestParseLinux
      --- PASS: TestParseLinux (0.00s)
      === CONT  TestAC2Fits
      --- PASS: TestAC2Fits (0.00s)
      === CONT  TestAC1ReadFails
      --- PASS: TestAC1ReadFails (0.00s)
      === RUN   TestAC1ReadThisComputer
      === PAUSE TestAC1ReadThisComputer
      === RUN   TestAC1ReadFails
      === PAUSE TestAC1ReadFails
      === RUN   TestAC2Fits
      === PAUSE TestAC2Fits
      === RUN   TestParseLinux
      === PAUSE TestParseLinux
      === RUN   TestParseMacOS
      === PAUSE TestParseMacOS
      === CONT  TestAC1ReadThisComputer
          room_test.go:20: 1 logical processors, 0.98 idle, 3.37 of 5.76 GiB available: room for 1
      --- PASS: TestAC1ReadThisComputer (1.00s)
      === CONT  TestParseMacOS
      --- PASS: TestParseMacOS (0.00s)
      === CONT  TestParseLinux
      --- PASS: TestParseLinux (0.00s)
      === CONT  TestAC2Fits
      --- PASS: TestAC2Fits (0.00s)
      === CONT  TestAC1ReadFails
      --- PASS: TestAC1ReadFails (0.00s)
      PASS
      ok  	github.com/admSla99/BeforeCode/internal/room	3.009s
  - command: go test -count=1 -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/c.json -run Parse ./internal/room
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestParseLinux (0.00s)
          room_test.go:94: got {idle:850 total:1040}, 2 processors, <nil>
      --- FAIL: TestParseMacOS (0.00s)
          room_test.go:125: idle share 0.9, <nil>, want 0.75
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/room	0.022s
      FAIL
  - command: go test -count=1 -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/b.json -run AC2 ./internal/room
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAC2Fits (0.00s)
          room_test.go:84: processors decide: 10 fit, want 8
          room_test.go:84: just under a whole one: 6 fit, want 4
          room_test.go:84: exactly a whole one: 6 fit, want 5
          room_test.go:84: memory decides, a tenth stays free: 6 fit, want 5
          room_test.go:84: just under, by memory: 6 fit, want 4
          room_test.go:84: one idle processor: 2 fit, want 1
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/room	0.006s
      FAIL
  - command: go test -count=1 -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/a.json -run AC1 ./internal/room
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAC1ReadThisComputer (1.00s)
          room_test.go:20: 1 logical processors, 0.89 idle, 3.31 of 5.76 GiB available: room for 1
          room_test.go:29: the window began at 0001-01-01 00:00:00 +0000 UTC, the call at 2026-12-27 20:08:54.252135698 +0000 UTC m=+0.007218329
      --- FAIL: TestAC1ReadFails (0.00s)
          room_test.go:39: a cancelled reading gave {Began:0001-01-01 00:00:00 +0000 UTC Idle:0 Processors:0 Available:0 Installed:0}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/room	1.023s
      FAIL
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: the reading on Windows and macOS, which only CI can run
    result: unchecked
    rejects: false
    output: ""
---

internal/room reads the free processors and memory of the computer and says how many Crewmates fit.

## Changed
internal/room: Read (Linux: /proc/stat and /proc/meminfo; Windows: GetSystemTimes and GlobalMemoryStatusEx; macOS: top, sysctl and vm_stat), Reading.Fits. No cgo, no new dependency. Reading.Began is when the window began; the caller takes off what started later.

## Acceptance criteria
AC-1: TestAC1ReadThisComputer, TestAC1ReadFails; shown on Linux here, Windows and macOS follow in CI.
AC-2: TestAC2Fits.

## Tests
go test ./internal/room, each test also against code it should reject; go vet for windows, darwin and freebsd.

## Left
The CI run on Windows and macOS (macos.yml on the branch) with the pull request.

## Questions
none
