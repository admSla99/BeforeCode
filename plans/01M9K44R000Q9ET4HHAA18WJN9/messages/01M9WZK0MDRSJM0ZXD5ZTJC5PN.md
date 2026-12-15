---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:52:04Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: plan.md#AC-4
---

Deviation in T-1, for the record: the claude adapter starts Claude Code with os.Environ() plus Options.Env, so newCheckTurn could not drop CLAUDECODE by filtering the env it hands over. I added claude.Options.Unset (internal/agent/claude, not listed under Affected areas): names left out of the process's environment, from bfc's own and from Env, case-insensitive on Windows. newCheckTurn passes Unset: [CLAUDECODE]. Tested by TestUnsetVariablesDoNotReachClaudeCode and TestCheckRunInsideClaudeCode. Nothing else depends on it; say so if you want it done differently.
