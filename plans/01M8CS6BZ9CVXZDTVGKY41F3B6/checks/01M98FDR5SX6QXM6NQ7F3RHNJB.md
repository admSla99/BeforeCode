---
author:
  name: sla2mlv
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T14:44:46Z
agent: claude-code
plan: 01M8CS6BZ9CVXZDTVGKY41F3B6
pr: 161
head_sha: 150e09d8587d4d422e0450769f71efb555d4a475
base_sha: 522bf3ff4eacbce841a2e269021643e4910a104a
plan_blob: 39d0f7c1628b4941e0cd7259a1f407a7d314a01b
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: cannot-verify
  AC-6: cannot-verify
  AC-7: met
  AC-8: met
  AC-9: met
  AC-10: met
  AC-11: met
  AC-12: met
out_of_scope: []
---

10 met, 0 not met, 2 cannot be verified (AC-5, AC-6: hand checks on a test repository).

| Criterion | Status | Reason |
|---|---|---|
| AC-1 | met | `core.CheckImplement` drops the Current plan condition and `tuiPlans.Detail` sets `CanImplement` on another plan; `ErrNotCurrentPlan` and its hint are gone; `TestImplementOfferedOnAnotherPlan`, `TestDetailOffersImplementWithTheBranch`. |
| AC-2 | met | `pressTasks` appends `; the agent switches to <branch> (<kind>)` from `ImplementBranch`/`ImplementBranchKind`, filled by `implementBranch` (`local`, `from <remote>`, `new`); the Current plan keeps the old notice (`TestImplementCopiesThePromptOfAnotherPlan`, `TestImplementCopiesThePrompt`). Note: at 80 columns a typical `<Short ID>-<slug>` branch name (up to 57 characters) cuts the notice with an ellipsis before the kind; the test uses a short branch name. |
| AC-3 | met | `implementLines` adds `Switches to <branch> (<kind>) first.` above the command line from `ImplementRun.Branch`; `planBranch` is called without `FetchBranches`; tests check that nothing is fetched, no branch is made or switched (`TestDetailNamesTheRemotesBranchWithoutFetching`, `TestImplementPrepareNamesTheBranchOfAnotherPlan`, golden `TestImplementConfirmationOnAnotherPlan`). |
| AC-4 | met | `promptBody` gains the `bfc prime` / `bfc start <id>` / uncommitted changes / `git push -u` paragraph before the Claim steps; `TestPromptsStartThePlan` checks both `implementPrompt` and `runPrompt`. |
| AC-5 | cannot-verify | Needs a hand check with a fresh Claude Code session on a test repository. |
| AC-6 | cannot-verify | Needs a hand check of a real `i` run on a test repository. |
| AC-7 | met | `runStart` calls `refuseUncommitted` (`HasUncommittedChanges`, `git status --porcelain --untracked-files=normal`) inside an agent when the plan's branch is not current, before any switch; the error names the plan and says commit or stash or ask the person; tests cover modified, staged, untracked and ignored-only trees. |
| AC-8 | met | The check runs only when `insideAgent` is set and `b.name != current`; `TestStartInsideAnAgentOnThePlansBranchSucceedsWithChanges` plus the unchanged person tests (`TestStartCarriesUncommittedChanges`, `TestStartShowsGitsRefusalAndChangesNothing`). |
| AC-9 | met | A `planBranch` error goes to `ImplementHint` with `CanImplement` false; the tab renders it line by line; `TestDetailOffersImplementWithTheBranch` (several branches) and `TestImplementNotOffered` (golden). |
| AC-10 | met | Step 1 of `.beforecode/skills/implement-task/SKILL.md` adds the three statements; checked in `TestImplementTaskSkillIsBuiltIn`. |
| AC-11 | met | `docs/adr/0024-agent-starts-the-plan.md` supersedes ADR 0020 decision 4; ADR 0020 status line and ADR 0009 point to it; `docs/design.md` and `CONTEXT.md` describe `p`/`i` on another plan and the refusal. |
| AC-12 | met | The diff adds no build or lint issue; at the head commit `go build ./...`, `CGO_ENABLED=0 go build ./...`, `go test ./...`, `go test -race ./internal/tui` and `golangci-lint run` passed locally. |

No out-of-scope changes.
