---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T13:09:33Z
agent: claude-code
plan: 01MAH2WXEGP4JW0FXQ5G09JQMM
pr: 317
head_sha: 4884aac32a717164040d06c4f47837c4e1cd0b3c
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
  - internal/shellgate/shellgate.go and fixed.go change what the shell gate refuses, also for Tasks (comments, carriage returns, >&file, $[ ], $'...', words of redirections, writes to the plans ref), although Out of scope excludes any such change (open Question 01MAHEJGYSBV427JKRNFM93R7R).
  - internal/config/roles.go also refuses PowerShell and Monitor for every role and Bash for doctor in tools, which neither the approach nor a criterion calls for (open Question 01MAH73YW8EX2ZPXZX3C5NR0P6).
  - cmd/bfc/roles.go reads the servers of mcp from the default branch's committed .mcp.json rather than the repository's file, which the approach does not call for (same Question).
  - cmd/bfc/hookshell.go allows outright what the First mate may run, which the approach does not call for (same Question).
---

**13 met, 0 not met, 4 cannot verify** (head 4884aac). Read from the diff; no test was run for this check, and the CI test jobs were still pending.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | The adapter always passes --strict-mcp-config, sessions.start applies the table, and TestAgentPresetsCommandLine compares each role's whole command line, new and resumed. |
| AC-2 | met | TestEveryRoleHasAnEntryInTheTable reads the roles from usagelog.go and checks them against roleTable both ways. |
| AC-3 | met | The same test keeps permission mode, model and AllowedTools of each preset; only the First mate's list gains the reading commands. |
| AC-4 | met | The command line adds nothing that leaves out the developer's or the repository's settings, so the hooks stay in force. |
| AC-5 | cannot-verify | Needs real sessions; the pull request reports 16,401 (First mate) and 14,399 (Task) tokens and lists every role before and after. |
| AC-6 | cannot-verify | Needs a real run; the pull request reports a completed Task, a passing review and $0.0491 against $0.2355 for the First mate. |
| AC-7 | met | config version 12 parses roles with errors that name the key, equip adds and allows tools and only the named servers; tested in internal/config and TestTheTeamsSettingsReachTheSession. |
| AC-8 | met | roleSkills and skillList end the prompt of every start with the skills of both directories; TestThePromptListsTheSkillsOfTheRepository and TestTheSkillsSetting cover it. |
| AC-9 | met | off adds no list and no Skill tool, all offers and allows Skill (TestTheSkillsSetting). |
| AC-10 | met | The doctor check roles names each role's skills and warns about missing skills and servers and broken SKILL.md files; sessions start without them. |
| AC-11 | cannot-verify | Needs a real run with a plan, the runner and a merge; only the skill text and the pull request's report show it. |
| AC-12 | met | The First mate's hook holds the prefix list, the config's commands or all, and the fixed denials; firstmatecommands_test.go and the shellgate tests cover the cases, including a push that ends with a redirection. |
| AC-13 | cannot-verify | Needs a real run against GitHub; only the pull request reports it. |
| AC-14 | met | firstmateTask sets low for a wake and equip keeps it; a message gets the role's effort. |
| AC-15 | met | settingsOf lets the personal key win for the four personal roles; a personal section for another role is an error that says it is a team setting (TestTheLayersOfARole, TestAPersonalSectionForATeamRole). |
| AC-16 | met | The team's section is read from the default branch's committed copy and the personal file from the common git directory (TestWhereASettingCounts). |
| AC-17 | met | bfc config shows every role with each value's layer, also as JSON; set and unset change only the personal file and refuse bad values, team roles and agents. |

**Out of scope**

- The shell gate now refuses different lines, also for Tasks, which the plan excludes (open Question 01MAHEJGYSBV427JKRNFM93R7R).
- tools also refuses PowerShell, Monitor and, for doctor, Bash (open Question 01MAH73YW8EX2ZPXZX3C5NR0P6).
- The servers of mcp come from the default branch's .mcp.json (same Question).
- The hook allows outright what the First mate may run (same Question).
