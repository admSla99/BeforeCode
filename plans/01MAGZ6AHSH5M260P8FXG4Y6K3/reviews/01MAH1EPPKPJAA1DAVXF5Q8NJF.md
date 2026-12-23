---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:49:29Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 7073d9eebf58db6c8da2c57a109c4773d2e6ab2e
base_sha: 9ce78bec07d079b0bc663fe5e0e7aa9d064d4fce
plan_blob: 48231c11bbeb6617cc27e66b019768038c2da52e
findings:
  - severity: blocking
    file: cmd/bfc/usagelog.go
    line: 111
    text: AC-5 is not met on real stop paths. The line is appended in a goroutine only after the adapter's channel closes, and nothing waits for that goroutine when bfc ends. In the TUI, pressing q while the AI answers a Question calls stopTurn and returns tea.Quit at once (internal/tui/detail.go:350-352), and ctrl+c quits without even cancelling (detail.go:282), so the process normally exits before the killed session is logged. bfc answer, bfc check run, bfc grill and bfc doctor install no interrupt handler (only firstmate.go:140 and run.go:74 do), so Ctrl-C ends them without a line too. These sessions are missing from the not-reported count, so the sum looks complete, which the plan wanted to avoid. TestASessionWithoutAReportIsLoggedAsNotReported only cancels a context in a process that lives on, so it cannot catch this. Wait for pending lines before the process exits, and test a quit during a running thread turn.
  - severity: blocking
    file: cmd/bfc/usagelog.go
    line: 112
    text: The 5 second timer for the held Result or Error runs for every caller, although the comment on lastEventWait says it is for a caller that cancelled. Before this change the adapter's send waited for the reader as long as the context was live. Now a caller that is still handling the previous Event 5 seconds after the session ended, for example because its write to a paused terminal or a full pipe blocks, never gets the last Event and just sees the channel close. A lost Error makes checkTurn.run, implementWork.session and streamTurn treat a failed turn as one without an error; a lost Result gives an empty answer, or makes the First mate fail with 'ended without a result'. That breaks AC-7's promise that roles end as they do today. Start the timer only once ctx is done, and add a test with a slow reader that did not cancel.
  - severity: advice
    file: cmd/bfc/usagelog.go
    line: 153
    text: If a crash leaves a cut line without a newline at the end of the log, the next session's line is appended to that fragment. Both then count as one unreadable line, so a complete record is lost. Starting the write with a newline when the file does not end with one would keep it; read already skips empty lines.
  - severity: advice
    file: cmd/bfc/usagelog_test.go
    line: 112
    text: The pull-request subtest checks only that the last line has the role pull-request. It does not check the usage, the duration or that there is exactly one such line, which AC-4 asks for each role. A pull-request session logged twice or as not reported would pass.
---

The adapter reads the usage of a turn correctly, every role starts through the log, and the sums of bfc usage match the criteria. Two defects in usageLog.start remain: some ways to stop a session end the process before its line is written (AC-5), and the final Result or Error is silently dropped for a caller that did not cancel but is busy for 5 seconds.
