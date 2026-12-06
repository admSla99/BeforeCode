---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T22:01:13Z
agent: claude-code
plan: 01M95NWT3X6DS2ZFXPJV20J8QH
pr: 157
head_sha: a8a49bd2695065274a8d05594374176c3267460e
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
  AC-10: met
  AC-11: met
  AC-12: not-met
  AC-13: met
  AC-14: met
  AC-15: met
  AC-16: met
out_of_scope: []
---

**15 met, 1 not met, 0 cannot verify.**

| Criterion | Status | Reason |
|---|---|---|
| AC-1 | met | `requireCheck` (cmd/bfc/done.go) returns before `gh` unless `check.required`; warnings unchanged; TestDoneWithoutACheckSectionDoesNotStartGh. |
| AC-2 | met | `checkRequired` in internal/config/config.go: "check.run must be manual or auto", "check.required must be true or false"; tested. |
| AC-3 | met | `core.CheckRequirement` reports "pull request #n has no plan check" for open/merged PRs; `checkRefusal` adds the `--skip-check` hint. |
| AC-4 | met | Stale check and `sameCommit(HeadSHA, pr.Head)` against `headRefOid` from `gh pr list` are problems. |
| AC-5 | met | Findings (incl. out-of-scope) and `Unverified` without an Acknowledgement are problems; an Acknowledgement clears them; TestARequiredCheckHoldsBackDone. |
| AC-6 | met | `PullRequestClosed` is skipped; no PRs gives no problems; TestARequiredCheckSkipsClosedPullRequestsAndPlansWithout. |
| AC-7 | met | `errGhMissing` and "gh is not logged in" become the refusal with the hint; `--skip-check` bypasses `requireCheck`. |
| AC-8 | met | `runDone`/`writeDone` set `SkipCheck` on the done Event with the reason as Message, no `gh`; `bfc show` prints "done without a plan check: <reason>"; field optional (TestADoneEventCarriesSkipCheck). |
| AC-9 | met | `--skip-check` with `-m` returns an error in done.go RunE. |
| AC-10 | met | After a successful run the app calls `Checker.Pending`, which (since a8a49bd) returns PRs only under `run: auto` with every Task completed; `checkTurn` uses a new session, `checkTools` only, log `.git/beforecode/check/<plan>-<ULID>.log`. |
| AC-11 | met | `offerChecks` runs only when `!yes && stdinIsTerminal` and `AutoCheck()`, asks y/N per PR, runs on yes, then `checkProblems` again. |
| AC-12 | not-met | The plan detail binds the check to `v`, not `k` as the criterion says (internal/tui/keys.go). The deviation was accepted in Discussion 01M95VYN6R5QXR45J155GKBHN0, but plan.md AC-12 was not updated. Otherwise met: shown only when `CheckablePRs` (filled under `run: auto` only) is not empty. |
| AC-13 | met | `d` with `CheckProblems` lists them and asks for a reason; empty cancels; a reason sends `ActionDoneSkipCheck` → `writeDone(..., true)`. |
| AC-14 | met | The only `gh` calls are `auth status` and `pr list` (pullrequests.go, doctor.go); `checkTools` holds only `Bash(gh pr view:*)` of gh. |
| AC-15 | met | `checkGh` in internal/doctor warns when gh is missing or `gh auth status` fails, under required or auto; TestDoctorChecksGhForThePlanCheck. |
| AC-16 | met | ADR 0023 added; design.md, CONTEXT.md (Required check, Skipped check), ADR 0003 version 5 and CLAUDE.md updated. |

No out-of-scope changes.
