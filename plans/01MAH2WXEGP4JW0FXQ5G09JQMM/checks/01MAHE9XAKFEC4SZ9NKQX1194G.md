---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:34:03Z
agent: claude-code
plan: 01MAH2WXEGP4JW0FXQ5G09JQMM
pr: 317
head_sha: 854027b6dcdac02e4569736588972d72ee2722ea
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
  - internal/shellgate/shellgate.go changes what the shell gate refuses (comments, carriage returns, >&2foo), also for Tasks, although Out of scope excludes any such change.
  - internal/config/roles.go also refuses PowerShell and Monitor for every role and Bash for doctor in tools, which the Approach does not call for (open Question 01MAH73YW8EX2ZPXZX3C5NR0P6).
  - cmd/bfc/roles.go reads the servers of mcp from the default branch's .mcp.json, which the Approach does not call for (same Question).
  - cmd/bfc/hookshell.go allows outright what the First mate may run, which the Approach does not call for (same Question).
---

**12 met, 1 not met, 4 could not be verified** (head 854027b). AC-12 was judged by reading the code; nothing was executed to confirm it.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | The adapter always passes --strict-mcp-config; TestAgentPresetsCommandLine compares the whole line of each role, new and resumed. |
| AC-2 | met | TestEveryRoleHasAnEntryInTheTable reads the roles from usagelog.go. |
| AC-3 | met | Modes, models and AllowedTools are unchanged in the preset test, apart from the First mate's reading commands. |
| AC-4 | met | Nothing on the command line leaves out settings or hooks; the Handoff reports a real run, without a recorded reading. |
| AC-5 | cannot-verify | A measurement of a real run. The pull request reports 16,401 and 14,399 with the other roles; no Evidence reading records it. |
| AC-6 | cannot-verify | A real run; the reported costs cannot be checked from the diff. |
| AC-7 | met | Version 12 parsing, the errors that name the key, and equip with only the named servers, with tests. |
| AC-8 | met | equip ends the prompt with the list at every start; without beforecode; tested. |
| AC-9 | met | off adds no list and no Skill tool; all offers and allows Skill; tested. |
| AC-10 | met | The doctor check roles names skills and warns about missing or broken ones; equip leaves out what is missing. |
| AC-11 | cannot-verify | A real run with a merge. |
| AC-12 | not-met | Three gaps in internal/shellgate/shellgate.go, see below. |
| AC-13 | cannot-verify | A real run against GitHub. |
| AC-14 | met | firstmateTask sets low effort for a wake; a message takes the role's effort; tested. |
| AC-15 | met | settingsOf layers the three; team roles never read the personal file, and a personal section for one is an error that says it is a team setting. |
| AC-16 | met | The team section is read from the default branch's ref, the personal file from the common git directory; tested. |
| AC-17 | met | bfc config prints every role with layers, also as JSON; set and unset write only the personal file and refuse inside an agent. |

**AC-12, the three gaps:**

1. **Substitution passes in the default configuration.** The lexer does not treat the old arithmetic form $[ ] as an expansion. In `git log $[a['$(touch x)']]` it reads the single quotes as quoting, so the line is neither Dynamic nor Redirect, passes the First mate's list and gets an outright allow. By the Bash manual, arithmetic is expanded as if in double quotes, so the inner command would run (the manual was checked for $(( )); $[ ] is its old form).
2. **A # inside ${...} hides the rest of the line.** `v=${line%% #*}; git push --force origin x` is read as ending in a comment. With commands: all no fixed denial sees the push, and the same holds for a Task.
3. **>&file splits the command.** `git push >&log --force` is read as two commands. With commands: all the force push passes.

CI at the time of the check: Lint, Ubuntu tests and the other Windows packages passed; the four Windows cmd/bfc shards were still running.

**Out of scope:** the shell gate change that the plan excludes, and the three additions of the open Question 01MAH73YW8EX2ZPXZX3C5NR0P6.
