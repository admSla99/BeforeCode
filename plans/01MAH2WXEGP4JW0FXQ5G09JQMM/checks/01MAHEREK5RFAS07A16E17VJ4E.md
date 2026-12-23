---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:42:00Z
agent: claude-code
plan: 01MAH2WXEGP4JW0FXQ5G09JQMM
pr: 317
head_sha: 2c8ab66fd10cb53d213913bb21b200ff2db5c42c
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
  - internal/shellgate/shellgate.go and fixed.go change what the shell gate refuses (comments, carriage returns, >&2foo, $[ ], redirections to the plans ref), also for Tasks, although Out of scope excludes any such change (open Question 01MAHEJGYSBV427JKRNFM93R7R).
  - internal/config/roles.go also refuses PowerShell and Monitor for every role and Bash for doctor in tools, which the Approach does not call for (open Question 01MAH73YW8EX2ZPXZX3C5NR0P6).
  - cmd/bfc/roles.go reads the servers of mcp from the default branch's .mcp.json, which the Approach does not call for (same Question).
  - cmd/bfc/hookshell.go allows outright what the First mate may run, which the Approach does not call for (same Question).
---

**12 met, 1 not met, 4 cannot be verified** (17 criteria), at head 2c8ab66. Judged by reading the diff; no test or probe was run by this check.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `TestAgentPresetsCommandLine` compares the whole command line of every role, new and resumed. |
| AC-2 | met | `TestEveryRoleHasAnEntryInTheTable` reads the roles from usagelog.go. |
| AC-3 | met | Presets keep mode, model and AllowedTools; the First mate gains only the reading commands (same test). |
| AC-4 | met | The command line adds only strict MCP, tools, effort and MCP config; nothing leaves out settings or hooks. |
| AC-5 | cannot-verify | Token counts need a real run; the pull request and ADR 0051 report them. |
| AC-6 | cannot-verify | Needs a real run; the pull request reports the costs. |
| AC-7 | met | internal/config/roles.go, `equip`, and the tests of the roles section and of the team's settings. |
| AC-8 | met | roleskills.go and `equip`; `TestThePromptListsTheSkillsOfTheRepository`, `TestTheSkillsSetting`. |
| AC-9 | met | `off` adds no list and no Skill tool, `all` offers and allows it (`TestTheSkillsSetting`). |
| AC-10 | met | Doctor check `roles`; `TestDoctorNamesTheSkillsAndWhatIsWrong`, `TestDoctorWarnsAboutAMissingServer`. |
| AC-11 | cannot-verify | Needs a real run. |
| AC-12 | not-met | With `commands: all` a line can still hide a force push, see below. |
| AC-13 | cannot-verify | Needs a real run on GitHub. |
| AC-14 | met | A wake sets low effort, a message takes the role's (`TestFirstmateWakeAndDelta`). |
| AC-15 | met | `TestTheLayersOfARole`, `TestAPersonalSectionForATeamRole`. |
| AC-16 | met | Team section from the default branch's committed copy (`TestWhereASettingCounts`). |
| AC-17 | met | cmd/bfc/config.go and its tests. |

**AC-12.** `Parse` reads a line twice, with every `#` as text and with every `#` after a blank as a comment. A line that needs both readings is hidden from both. Under `commands: all`:

```
git log # it's
v=${line%% #*}; git push --force origin x
#'
```

Read as text, the quote in `it's` swallows lines 2 and 3. Read as comments, `#*}; git push ...` on line 2 is dropped. Bash runs the force push. Neither `table` nor `fixed` sees it, and `Dynamic` is not looked at under `all`, so the hook answers allow. A push to the default branch, a write to refs/beforecode/ and a Gate can be hidden the same way. By default and with a list of commands the line is refused. The gate of a Task reads it the same way. The tests have both halves of this line, not the two together.

**Also.** GitHub reports the pull request as conflicting with main and shows no CI checks for this head.

**Out of scope:** the shell gate changes; the extra tools that `tools` refuses; `.mcp.json` from the default branch; the outright allow for the First mate. The last three and the first are in two Questions that are still open.
