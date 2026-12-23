---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:22:04Z
agent: claude-code
plan: 01MAH2WXEGP4JW0FXQ5G09JQMM
pr: 317
head_sha: ab382d60d1db955d8b3687a9a1012f72f450d1d9
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: 8ddd21b5f008ec9c18323d19ce54677978b981eb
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
  AC-11: cannot-verify
  AC-12: not-met
  AC-13: cannot-verify
  AC-14: met
  AC-15: met
  AC-16: met
  AC-17: met
out_of_scope:
  - '`internal/config/roles.go` also refuses PowerShell and Monitor for every role and Bash for `doctor` in `tools`, which the Approach does not call for (asked in the open Question 01MAH73YW8EX2ZPXZX3C5NR0P6).'
  - '`cmd/bfc/roles.go` reads the servers of `mcp` from the default branch''s `.mcp.json`, which the Approach does not call for (same Question).'
  - '`cmd/bfc/hookshell.go` allows outright what the First mate may run, which the Approach does not call for (same Question).'
---

**12 met, 1 not met, 4 cannot be verified.**

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `TestAgentPresetsCommandLine` compares the whole command line of every role, new and resumed; every session starts through `sessions.start`. |
| AC-2 | met | `TestEveryRoleHasAnEntryInTheTable` reads the roles from `usagelog.go` and compares them with `roleTable`. |
| AC-3 | met | The preset test pins permission mode, model and `AllowedTools`; only the First mate's reading commands are new. |
| AC-4 | met | No flag leaves out settings or hooks; the real run that saw the hooks fire is only a claim in the Handoff. |
| AC-5 | cannot-verify | The token numbers are in the pull request and ADR 0051, but need a real run; no Task has a reading of it. |
| AC-6 | cannot-verify | The completed Task, passing review and costs come from a real run with no reading. |
| AC-7 | met | `roles_test.go` covers version 12 and the errors that name the key; `TestTheTeamsSettingsReachTheSession` covers effort, tools and only the named servers. |
| AC-8 | met | `equip` ends each turn's prompt with the list; `TestThePromptListsTheSkillsOfTheRepository`, `TestTheSkillsSetting`. |
| AC-9 | met | `off` adds no list and no Skill tool, `all` offers and allows it; `TestTheSkillsSetting`. |
| AC-10 | met | The `roles` check of `bfc doctor` names skills and warns about missing or broken ones; two tests cover it. |
| AC-11 | cannot-verify | The `firstmate` skill text is there, but the learn, implement, merge and follow run needs a running system. |
| AC-12 | not-met | Without a `roles` section, `git log >&2foo` is allowed outright and bash writes the file `2foo`, though a redirection to a file must be refused: `internal/shellgate/shellgate.go` takes `>&` and a digit as a descriptor. The rest of the criterion is covered by tests. |
| AC-13 | cannot-verify | The answers about the last CI run and a plan's cost come from a real run with no reading. |
| AC-14 | met | A wake sets low effort and a message keeps the role's; `TestFirstmateWakeAndDelta`. |
| AC-15 | met | `TestTheLayersOfARole` and `TestAPersonalSectionForATeamRole`. |
| AC-16 | met | The team's section is read from the default branch's committed copy; `TestWhereASettingCounts`. |
| AC-17 | met | `TestConfigShowsEveryRoleWithTheLayerOfEachValue` and `TestConfigSetRefuses`. |

Out-of-scope changes (all three are in the pull request's description and wait on the open Question 01MAH73YW8EX2ZPXZX3C5NR0P6):

- `internal/config/roles.go` also refuses PowerShell and Monitor for every role and Bash for `doctor` in `tools`.
- `cmd/bfc/roles.go` reads the servers of `mcp` from the default branch's `.mcp.json`.
- `cmd/bfc/hookshell.go` allows outright what the First mate may run.

The AC-12 gap was reproduced at the head commit with a temporary test that is not in the worktree: the First mate's shell hook answered `allow` for `git log >&2foo`. The lexer gap is older than this pull request (advice of Change review round 4).
