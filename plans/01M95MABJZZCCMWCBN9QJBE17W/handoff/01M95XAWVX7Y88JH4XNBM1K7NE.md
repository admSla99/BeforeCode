---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T14:50:09Z
agent: claude-code
task: T-1
done: true
---

core.WorkOf builds the work part of the Inbox v2 for one person, from PlanWork.

## Changed
- internal/core/work.go: Work (Yours, Ready, Paused, Alone), YourPlan (Done/Now/Next TaskViews in plan.md order), WorkTask, PausedTask (first line of the latest Handoff note); WorkOf(p, plans).
- internal/core/waiting.go: PlanWork gets Labels, Plan (plan.md) and Handoffs.
- Only approved/in-progress plans (HasWork) give work; Yours = plans where p holds a claimed Task; Now lists every claimed Task. Alone (footer hint "Working alone") = no non-final plan has another author or Claim holder.
- Commit 8c231a8 (branch also fast-forwarded to origin/main 1c106dd first).

## Acceptance criteria
- AC-3: data covered by TestWorkOf (Done, Now with holders/agent, Next in order); rendering is T-3.
- AC-4: data covered by TestWorkOf (Ready, Paused with holder and note); rendering is T-3.
- AC-1 hint/empty: TestWorkOfAlone, TestWorkOfEmpty.

## Tests
go build ./..., go test ./... (909 passed), golangci-lint run: no issues.

## Left
none. T-2 must fill PlanWork.Labels, Plan and Handoffs in the adapter (readHandoffs) and call core.WorkOf.

## Questions
none
