---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-30T21:45:35Z
agent: claude-code
task: T-1
done: true
---

core.CheckImplement says whether an agent may be started on a plan; agent.Task.PermissionMode reaches claude as --permission-mode.

## Changed
- internal/core/implement.go: CheckImplement(st, plan, current, insideAgent) and ErrNotCurrentPlan. Order: person (ErrGateForPeople), approved/in-progress, an open or Paused Task (NextTask), then the Current plan, so errors.Is(err, ErrNotCurrentPlan) means only bfc start is missing (for the AC-2 hint "run bfc start <id> first", which the error text contains).
- internal/agent/agent.go: Task.PermissionMode. internal/agent/claude/claude.go: args adds --permission-mode <mode> after --resume, before --allowedTools.
- Commit 8223881.

## Acceptance criteria
- AC-1, AC-2: partly; the rule is in core.CheckImplement (internal/core/implement_test.go TestCheckImplement). The adapter and the tasks tab come in T-3.
- AC-6: partly; --permission-mode acceptEdits is passed (claude_test.go TestAPermissionModeIsPassedBeforeTheTools). The confirmation comes in T-2/T-3.

## Tests
go build ./..., go test ./internal/core ./internal/agent/... (200 passed), golangci-lint run on both: no issues.

## Left
none

## Questions
none
