---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-16T18:54:26Z
agent: claude-code
task: T-2
done: true
---

The PreToolUse hook allows edits of files that match claude.exempt, in any plan state and without one.

## Changed
- cmd/bfc/hook.go: needsPlan takes the config and asks cfg.Exempted(slash path, caseInsensitiveFS) after exemptDirs; top-level files (README.md) are matched too; the repository root itself still needs a plan. The fast path reads the config before needsPlan, so an exempt edit costs only the store.Locate git start; with an unreadable config only .beforecode/ and .claude/ are exempt. checkEdit checks exemptDirs first, then the config error, enforce and claude.exempt.
- cmd/bfc/hook_test.go: four tests (see below).
- Commit after 2e68cc3 on bfc-94vc-edit-chosen-paths-without-a-plan.

## Acceptance criteria
- AC-1: TestHookAllowsExemptPathsWithoutAPlan (docs/guide.md allowed, cmd/bfc/main.go blocked with today's reason).
- AC-2: TestHookAllowsExemptPathsInEveryPlanState (draft, in-review, approved, in-progress, done, closed).
- AC-4: TestHookAllowsExemptPathsWithoutAPlan, Notes/ vs notes/a.txt, allowed only on Windows and macOS.
- AC-6 (hook part): .beforecode/ and .claude/ stay exempt in the same test; the existing hook tests pass unchanged.
- AC-7: TestHookWithExemptPathsAndEnforceOrABrokenConfig, which also checks that an invalid entry blocks with claude.exempt and bfc doctor in the reason, while .beforecode/config.yaml can still be fixed.
- AC-11: TestHookAllowsAnExemptEditWithOneGitStart.

## Tests
go vet ./cmd/bfc; go test -count=1 ./cmd/bfc -run TestHook: pass.

## Left
none

## Questions
none
