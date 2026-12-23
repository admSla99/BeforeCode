---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T13:03:16Z
agent: claude-code
plan: 01MAH2WXEGP4JW0FXQ5G09JQMM
pr: 317
head_sha: 99359a1eab2744949a06f1f9bcfd50921f160a17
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
  - internal/shellgate/shellgate.go and fixed.go change what the shell gate refuses, also for Tasks (comments, carriage returns, >&file, $[ ], redirections before a word of a command, writes to the plans ref), although Out of scope excludes any such change (open Question 01MAHEJGYSBV427JKRNFM93R7R).
  - internal/config/roles.go also refuses PowerShell and Monitor for every role and Bash for doctor in tools, which the Approach does not call for (open Question 01MAH73YW8EX2ZPXZX3C5NR0P6).
  - cmd/bfc/roles.go reads the servers of mcp from the default branch's .mcp.json, which the Approach does not call for (same Question).
  - cmd/bfc/hookshell.go allows outright what the First mate may run, which the Approach does not call for (same Question).
---

13 met, 0 not met, 4 cannot verify, 4 out-of-scope changes. Judged by reading the diff; no tests were run. CI at the time of the check: Lint passed, the test jobs were still running.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | roleTable and sessions.start give every session --strict-mcp-config, --tools and --effort; TestAgentPresetsCommandLine compares each role, new and resumed. |
| AC-2 | met | TestEveryRoleHasAnEntryInTheTable reads the roles from usagelog.go. |
| AC-3 | met | The presets keep permission mode, model and AllowedTools; only the First mate gets the reading commands, and equip adds only what the config names. |
| AC-4 | met | The command line has nothing that leaves out settings or hooks; the real run is only claimed. |
| AC-5 | cannot-verify | Needs real sessions; the PR and ADR 0051 give the numbers of every role (First mate 16,401, Task 14,399), with no recorded reading. |
| AC-6 | cannot-verify | Needs a real run and its cost; only claimed in the PR and the Handoff of T-5. |
| AC-7 | met | Version 12 roles are parsed with errors that name the key; effort replaces, tools and mcp add and are allowed, only named servers are passed. |
| AC-8 | met | equip ends the prompt with name, description and path from both directories, without beforecode, read again each turn; tested. |
| AC-9 | met | off adds no list and no Skill tool; all offers and allows Skill; TestTheSkillsSetting. |
| AC-10 | met | The doctor check roles names the skills and warns about a missing skill or server and a broken SKILL.md; equip leaves out what is missing. |
| AC-11 | cannot-verify | Needs a real run with a merge; the diff has the rule in the firstmate skill. |
| AC-12 | met | firstmateRefusal and judgeFirstmate with the fixed denials, tested by default, with added prefixes and with all. A search pattern that starts with / (grep '/login') is refused as a path outside the worktree. |
| AC-13 | cannot-verify | Needs a real run against GitHub; only claimed. |
| AC-14 | met | firstmateTask sets low for a wake, a message takes the role's effort; TestFirstmateWakeAndDelta. |
| AC-15 | met | settingsOf applies team then personal per key; a personal section of a team role is an error and that role keeps the team's; tested. |
| AC-16 | met | The team section is read from the default branch's committed copy, the personal file from the common git directory; TestWhereASettingCounts. |
| AC-17 | met | bfc config shows every role with the layer of each value, also as JSON; set and unset change only the personal file and refuse as required; tested. |

**Out-of-scope changes**

- internal/shellgate changes what the gate refuses, also for Tasks (Question 01MAHEJGYSBV427JKRNFM93R7R, open).
- internal/config/roles.go also refuses PowerShell and Monitor, and Bash for doctor, in tools (Question 01MAH73YW8EX2ZPXZX3C5NR0P6, open).
- cmd/bfc/roles.go reads the mcp servers from the default branch's .mcp.json (same Question).
- cmd/bfc/hookshell.go allows outright what the First mate may run (same Question).
