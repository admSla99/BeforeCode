---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:02:11Z
agent: claude-code
task: T-1
done: true
checks:
  - command: bash /tmp/m302/shards.sh
    result: failed
    rejects: false
    output: |-
      641 tests of cmd/bfc in 3 parts
      PASS
      --- FAIL: TestBareBfcPrintsUsageWhenNotInATerminal (0.01s)
      FAIL
      --- FAIL: TestUsageListsCommands (0.02s)
      FAIL
  - command: go test -count=1 ./internal/agent/... ./internal/doctor
    result: passed
    rejects: false
    output: |-
      ?   	github.com/admSla99/BeforeCode/internal/agent	[no test files]
      ok  	github.com/admSla99/BeforeCode/internal/agent/claude	3.171s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	3.053s
  - command: bash /tmp/m302/mut.sh t1.py no-strict-mcp no-effort-flag no-tools-is-default role-missing not-equipped wake-at-role-effort message-at-low prepare-hides-tools
    result: failed
    rejects: true
    output: |-
      C:\Users\Adam\AppData\Local\Programs\Python\Python312\python.exe: can't open file 'C:\\tmp\\m302\\mut.py': [Errno 2] No such file or directory
      C:\Users\Adam\AppData\Local\Programs\Python\Python312\python.exe: can't open file 'C:\\tmp\\m302\\mut.py': [Errno 2] No such file or directory
      C:\Users\Adam\AppData\Local\Programs\Python\Python312\python.exe: can't open file 'C:\\tmp\\m302\\mut.py': [Errno 2] No such file or directory
      C:\Users\Adam\AppData\Local\Programs\Python\Python312\python.exe: can't open file 'C:\\tmp\\m302\\mut.py': [Errno 2] No such file or directory
      no-strict-mcp: BAD MUTATION
      role-missing: BAD MUTATION
      no-tools-is-default: BAD MUTATION
      no-effort-flag: BAD MUTATION
      C:\Users\Adam\AppData\Local\Programs\Python\Python312\python.exe: can't open file 'C:\\tmp\\m302\\mut.py': [Errno 2] No such file or directory
      C:\Users\Adam\AppData\Local\Programs\Python\Python312\python.exe: can't open file 'C:\\tmp\\m302\\mut.py': [Errno 2] No such file or directory
      C:\Users\Adam\AppData\Local\Programs\Python\Python312\python.exe: can't open file 'C:\\tmp\\m302\\mut.py': [Errno 2] No such file or directory
      wake-at-role-effort: BAD MUTATION
      C:\Users\Adam\AppData\Local\Programs\Python\Python312\python.exe: can't open file 'C:\\tmp\\m302\\mut.py': [Errno 2] No such file or directory
      message-at-low: BAD MUTATION
      prepare-hides-tools: BAD MUTATION
      not-equipped: BAD MUTATION
  - command: bash /tmp/m302/sub.sh 'AgentPresets|Role|Offered|Effort|Firstmate|Prepare|Unknown|BareBfc|UsageLists|EverySession'
    result: passed
    rejects: false
    output: |-
      42 tests of cmd/bfc match AgentPresets|Role|Offered|Effort|Firstmate|Prepare|Unknown|BareBfc|UsageLists|EverySession
      PASS
      PASS
      PASS
  - command: bash /tmp/m302/mut.sh t1.py no-strict-mcp no-effort-flag no-tools-is-default role-missing not-equipped wake-at-role-effort message-at-low prepare-hides-tools
    result: passed
    rejects: true
    output: "no-effort-flag: rejected by TestACommandLineNamesTheEffort \nno-tools-is-default: rejected by TestOfferedToolsCommandLine \nno-strict-mcp: rejected by TestACommandLineNamesTheEffort TestACommandLineNamesTheModel TestAModelIsPassedAsTheModelFlag TestAPermissionModeIsPassedBeforeTheTools TestAResumedTurnPassesTheSessionToolsAndDirectoryAndReportsTheToolUse TestOfferedToolsCommandLine TestTheCommandLineIsWhatRunStarts \nrole-missing: rejected by TestASessionOfAnUnknownRoleDoesNotStart TestEveryRoleHasAnEntryInTheTable \nnot-equipped: rejected by TestAgentPresetsCommandLine \nprepare-hides-tools: rejected by TestImplementPrepareShowsTheCommandAndTheLog \nwake-at-role-effort: rejected by TestAgentPresetsCommandLine TestFirstmateWakeAndDelta \nmessage-at-low: rejected by TestFirstmateWakeAndDelta "
  - command: go test -count=3 ./internal/agent/claude ./cmd/bfc -run 'AgentPresets|EveryRole|UnknownRole|OfferedTools|Effort|PrepareShows|WakeAndDelta'
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/agent/claude	2.131s
      ok  	github.com/admSla99/BeforeCode/cmd/bfc	20.604s
---

Every session starts lean: --strict-mcp-config, and the tools and effort of its role from one table

## Changed
- `internal/agent`: `Task.Effort` and `agent.NoTools`; the Claude adapter passes `--strict-mcp-config` always and `--effort` when it is set.
- `cmd/bfc/roles.go`: `roleTable` with the tools and the effort of the 10 roles; `usageLog.start`, which every session goes through, gives each Task its role's settings, and refuses a role the table does not know.
- A wake of the First mate runs at low effort, a message at the effort of the role.
- `i` in the TUI shows the command line with these settings.

## Acceptance criteria
- AC-1: covered, `TestAgentPresetsCommandLine` for each role, new and resumed.
- AC-2: covered, `TestEveryRoleHasAnEntryInTheTable` reads the roles from usagelog.go.
- AC-3: covered for permission mode, model and AllowedTools by `TestAgentPresetsCommandLine`.
- AC-14: covered, `TestFirstmateWakeAndDelta` and `TestAgentPresetsCommandLine`.
- AC-4: the command line has nothing that leaves out settings or hooks (`TestAgentPresetsCommandLine` compares it whole); the real run comes with T-5.

## Tests
The tests of `internal/agent/claude`, `internal/doctor` and of the roles in `cmd/bfc` pass; each new or edited one fails on a broken copy. A run of all 641 tests of `cmd/bfc` had two failures caused by my script, which gave the pattern as an argument of its own (`TestBareBfcPrintsUsageWhenNotInATerminal`, `TestUsageListsCommands` read the arguments of the process); both pass when run correctly.

## Left
none

## Questions
none
