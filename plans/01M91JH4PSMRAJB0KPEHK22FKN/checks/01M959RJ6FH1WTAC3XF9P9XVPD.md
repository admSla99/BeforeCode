---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T09:08:05Z
agent: claude-code
plan: 01M91JH4PSMRAJB0KPEHK22FKN
pr: 155
head_sha: 24814cf1c855fcefc118d56499e286ed14494112
base_sha: 98a6ad640bf65e010e36a3515686ade8491e0c37
plan_blob: d2e94b527bda7b75123590cb76387d4818ed2dff
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: not-met
  AC-10: met
  AC-11: met
out_of_scope: []
---

10 met, 1 not met, 0 cannot verify; no out-of-scope changes.

| Criterion | Status | Reason |
|---|---|---|
| AC-1 | met | `bfc reply --to` in cmd/bfc/ask.go uses newMessage/addressee like bfc ask; TestReplyToAsksInTheThread shows reply_to, to: [ai], --json to, open in show --json until an agent reply; TestReplyToChecksTheAddressees the refusal. |
| AC-2 | met | cmd/bfc/primethread.go prints skill, Short ID/title/state, ref text, the Thread oldest first with author and open/answered, `bfc reply <ULID>`; capped at 8 kB (a Thread over 4 kB drops its oldest middle replies with a note); note and exit 0 otherwise; four tests in primethread_test.go. |
| AC-3 | met | gatherSkill reads the repository's .beforecode/skills/answer-thread first; TestPrimeThreadUsesTheRepositorysSkill. |
| AC-4 | met | writeQuestionsToAI in cmd/bfc/prime.go; TestPrimeListsTheQuestionsToAI covers listing and removal once answered. |
| AC-5 | met | tuiThread uses threadTools (the six tools) and a prompt naming `bfc prime thread <ULID>` (TestThreadTurnRunsClaudeCodeWithTheAllowList); the detail starts the turn after a Question to ai and streams it under the Thread (TestAppAITurnStartsAfterAQuestionToAI). |
| AC-6 | met | Esc cancels and writes nothing (TestAppAITurnEscStopsIt, TestThreadTurnFailsAndStops); first error line and Enter retry (TestAppAITurnFailsAndEnterRetries); no-reply message and Enter asks again (TestAppAITurnWithoutAReply). |
| AC-7 | met | The agent's bfc reply runs in the clone (TestThreadTurnReportsTheAgentsReply: author ada, agent claude-code, answered); the reply shows under the Question as '(through claude-code)' and the app syncs (TestAppAITurnAnswered, TestAppAITurnAnsweredSyncs). |
| AC-8 | met | canAskAI shows and accepts `A` only on an open Question to ai with no turn running; TestAppAskAIKeyOnAnOpenQuestionToAI. |
| AC-9 | not-met | The criterion names `r`; the Discussion replies with Enter (r is request changes on the detail). Behaviour otherwise matches: 'Question to ai: ', to: [ai], a turn starts (TestAppReplyToTheAIAsksItAgain). Departure recorded in Question 01M957XR2X0XV9T4B9B3DVY539 and ADR 0022; plan.md still says r. |
| AC-10 | met | Goldens TestAppAITurnStartsAfterAQuestionToAI, TestAppAITurnFailed, TestAppAITurnAnswered are 80x24 with the help line on the bottom row. |
| AC-11 | met | docs/adr/0022-ai-answers-in-threads.md records the Context decisions; docs/design.md describes bfc prime thread, bfc reply --to and the turn. |

No out-of-scope changes. core.Section, core.Thread and Plans.Ask returning the ULID are helpers the criteria need.
