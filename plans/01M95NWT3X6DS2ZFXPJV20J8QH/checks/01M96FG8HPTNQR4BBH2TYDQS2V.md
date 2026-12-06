---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T20:07:39Z
agent: claude-code
plan: 01M95NWT3X6DS2ZFXPJV20J8QH
pr: 157
head_sha: c2d838203824d12d2e7b42358eba96905d3ea2bb
base_sha: 1c106ddced0d27d50cdd423c979382b94fce9857
plan_blob: efe53919e84c8c2502d9d139435649ba30bf471f
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: met
  AC-10: not-met
  AC-11: met
  AC-12: not-met
  AC-13: met
  AC-14: met
  AC-15: met
  AC-16: met
out_of_scope: []
---

14 met, 2 not met, 0 cannot verify. Checked by the session that wrote the code, not an independent one.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | requireCheck returns before gh without check.required; TestDoneWithoutACheckSectionDoesNotStartGh. |
| AC-2 | met | config.Parse names check.run (manual or auto) and check.required (true or false); TestParseRejectsInvalidFilesNamingTheProblem. |
| AC-3 | met | Refusal names the pull request and --skip-check; TestARequiredCheckHoldsBackDone. |
| AC-4 | met | Stale and other-head problems from core.CheckRequirement; TestARequiredCheckOfAnOlderPlanDoesNotCount, TestARequiredCheckHoldsBackDone. |
| AC-5 | met | Findings and cannot-verify refuse until bfc acknowledge; TestARequiredCheckHoldsBackDone. |
| AC-6 | met | Closed pull requests skipped, no pull requests pass; TestARequiredCheckSkipsClosedPullRequestsAndPlansWithout. |
| AC-7 | met | Missing gh refuses with the reason, --skip-check works; TestSkipCheckMarksAPlanDoneWithTheReason, TestPlanPullRequestsWithoutGh. |
| AC-8 | met | skip_check on done, reason as Message, bfc show line, old Event reads; TestSkipCheckMarksAPlanDoneWithTheReason, TestADoneEventCarriesSkipCheck. |
| AC-9 | met | --skip-check with -m refused; TestSkipCheckRefusesAnotherNoteAndAnEmptyReason. |
| AC-10 | not-met | internal/tui/app.go starts Pending after any run that ended without an error; it does not require every Task to be completed, so a run that ended with a Paused Task still checks the plan's existing pull requests. |
| AC-11 | met | offerChecks only when !--yes and a terminal, rule evaluated again; TestDoneOffersTheMissingCheckOnATerminal, TestDoneStartsNoCheckWithoutAYes. |
| AC-12 | not-met | The key is v, not k (k is up on the tasks and discussion tabs); behaviour otherwise as stated. Recorded as Question 01M95VYN6R5QXR45J155GKBHN0 and in ADR 0023. |
| AC-13 | met | d lists problems and asks for the reason, empty cancels, ActionDoneSkipCheck writes the skip; TestDoneAsksForTheReasonToSkipTheCheck, TestTheTUIDoneKeepsTheRequiredCheck. |
| AC-14 | met | bfc runs only gh auth status and gh pr list; checkTools hold only Bash(gh pr view:*); TestPlanPullRequestsFollowTheRuleOfCheckFind, TestACheckTurnOnlyReadsAndRecords. |
| AC-15 | met | doctor check gh warns when missing or logged out; TestDoctorChecksGhForThePlanCheck. |
| AC-16 | met | ADR 0023, design.md, CONTEXT.md, ADR 0003 version 5 and CLAUDE.md updated. |

No out-of-scope changes. The index schema bump (internal/index, not in Affected areas) serves AC-8: without it bfc show would lose the skipped check.
