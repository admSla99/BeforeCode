---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T12:57:07Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: plan.md#AC-6
---

AC-6 is met for the sum of test time (3154 s → 1882 s, −40 %), but two tests still take more than 60 s in the full run of cmd/bfc: TestHookAnswersWithin200msWith500Plans 80.6 s and TestReplyFindsTheMessageAmongManyPlans 74.9 s (alone: 47 s and 53 s). Their setup is already short (500 plans written with six git commands, packed fixture, the reply test on the shared many-plans fixture). The rest is internal/index reading each new plan with three git commands (readPlan: two ls-tree and one cat-file), about 1,500 git starts for 500 plans. Fewer git calls per bfc command is out of scope (product code). Options: (a) accept the two tests over 60 s in this plan and write a follow-up plan that reads all new plans in one batch in index.Update (recommended); (b) widen this plan to that product change; (c) something else.
