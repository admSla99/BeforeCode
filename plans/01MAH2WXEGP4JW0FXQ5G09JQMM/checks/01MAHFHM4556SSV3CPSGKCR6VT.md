---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:55:45Z
agent: claude-code
plan: 01MAH2WXEGP4JW0FXQ5G09JQMM
pr: 317
head_sha: d37a4eb8b192481ff19af5f2d7911ce20649a644
base_sha: bea2c63ff3498396ea8784fe7c4e8b6424dc9874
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
  AC-12: met
  AC-13: cannot-verify
  AC-14: met
  AC-15: met
  AC-16: met
  AC-17: met
out_of_scope:
  - internal/shellgate/shellgate.go and fixed.go change what the shell gate refuses (comments, carriage returns, >&file, $[ ], redirections before a command and to the plans ref), also for Tasks, although Out of scope excludes any such change (open Question 01MAHEJGYSBV427JKRNFM93R7R).
  - internal/config/roles.go also refuses PowerShell and Monitor for every role and Bash for doctor in tools, which the Approach does not call for (open Question 01MAH73YW8EX2ZPXZX3C5NR0P6).
  - cmd/bfc/roles.go reads the servers of mcp from the default branch's .mcp.json, which the Approach does not call for (same Question).
  - cmd/bfc/hookshell.go allows outright what the First mate may run, which the Approach does not call for (same Question).
---

**13 met, 0 not met, 4 cannot verify** at head d37a4eb.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | TestAgentPresetsCommandLine compares the whole command line of all ten roles and the wake, new and resumed. |
| AC-2 | met | TestEveryRoleHasAnEntryInTheTable reads the roles from usagelog.go and checks them against roleTable. |
| AC-3 | met | Without roles the presets keep mode, model and AllowedTools; only the First mate gains the reading commands. |
| AC-4 | met | No command line leaves out settings or hooks; --strict-mcp-config limits only MCP servers. |
| AC-5 | cannot verify | ADR 0051 and the pull request give the token numbers of a real run, which the diff cannot reproduce. |
| AC-6 | cannot verify | The costs come from a real run reported by the Handoff and the pull request. |
| AC-7 | met | Version 12 parsing, checkTool and equip do what it says, with errors that name the key; tests cover them. |
| AC-8 | met | equip appends the skill list of the session's directory to each prompt, without beforecode; a skill added between turns is tested. |
| AC-9 | met | off adds no list and no Skill tool; all offers and allows Skill. |
| AC-10 | met | The roles check of bfc doctor names skills and warns about a missing skill or server and a broken SKILL.md; the session starts without them. |
| AC-11 | cannot verify | It needs a real run with a merge; only the report of one is in the pull request. |
| AC-12 | met | The First mate's list, judgeFirstmate and the fixed denials cover the three cases; TestTheFirstMateReadsWithCommands and TestTheCommandsThatTheConfigAdds pass here, and each possible comment is now judged both ways. |
| AC-13 | cannot verify | It needs a real run against GitHub. |
| AC-14 | met | A wake sets effort low and a message takes the role's effort, tested in TestFirstmateWakeAndDelta. |
| AC-15 | met | settingsOf layers built in, team and personal; a personal section for a team role is an error and the role keeps the team's. |
| AC-16 | met | The team section is read from the default branch's commit and the personal file from the common git directory; TestWhereASettingCounts covers both. |
| AC-17 | met | bfc config shows every role with layers, also as JSON; set and unset refuse invalid values, team roles and agents. |

**Out of scope**

- The shell gate refuses other lines than before, also for Tasks (Question 01MAHEJGYSBV427JKRNFM93R7R, open).
- tools also refuses PowerShell, Monitor and, for doctor, Bash (Question 01MAH73YW8EX2ZPXZX3C5NR0P6, open).
- mcp servers come from the default branch's .mcp.json (same Question).
- The hook allows outright what the First mate may run (same Question).
