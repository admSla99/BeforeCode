---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T08:21:19Z
agent: claude-code
task: T-4
done: true
---

The thread-turn adapter tuiThread and the tui.ThreadTurns interface

## Changed
- internal/tui/thread.go (new): ThreadTurns.Turn(ctx, questionID) (<-chan ThreadEvent, error); ThreadEvent{Text, Tool, Err, Answered}. A turn that ends without Err or Answered wrote no answer; a turn stopped by cancelling ctx just closes.
- internal/tui/app.go: AppOptions.Thread (not used by any screen yet; T-5 hands it to the detail).
- cmd/bfc/tuithread.go (new): tuiThread runs Claude Code (claude.command from the config) in the clone's root, a new session every turn, allow list threadTools = Bash(bfc prime:*), Bash(bfc show:*), Bash(bfc reply:*), Read, Grep, Glob, prompt "Answer Question <ULID> on plan <id>: run `bfc prime thread <ULID>` and follow it." Streams text and tool lines; an agent Error becomes Err with its first line; at the end it reads the plan's Messages and sends Answered when core.AnswerOf finds the answer. The adapter writes nothing; the agent's bfc reply is written by the clone (git author, agent claude-code).
- cmd/bfc/tui.go: opts.Thread = &tuiThread{cmd}.
- Commit on the branch, after 08e4fa6.

## Acceptance criteria
- AC-5 (adapter part): TestThreadTurnRunsClaudeCodeWithTheAllowList (prompt, allow list, no --resume, runs in the clone, text streams). The Discussion part is T-5.
- AC-6 (adapter part): TestThreadTurnFailsAndStops (first error line; stop writes nothing and reports no answer); "ends without a reply" = no Answered, shown by T-5.
- AC-7 (adapter part): TestThreadTurnReportsTheAgentsReply (fake agent runs the real bfc reply with CLAUDECODE=1: author ada, agent claude-code, Answered, Question no longer open).
- TestThreadTurnNeedsAMessage: an unknown ULID starts no turn.

## Tests
go build ./..., go test ./... (874 passed), golangci-lint run (no issues).

## Left
none for T-4. T-5: give AppOptions.Thread to the detail screen, and tui.Plans.Reply needs the addressees (T-1 left it out) for r on an AI Message.

## Questions
none
