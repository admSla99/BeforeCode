---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:28:28Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: plan.md#AC-7
options: ['Yes, keep all three', 'No, change one of them']
recommended: Yes, keep all three
---

Three additions to the Approach, found while implementing; none needs a change of a criterion. 1) `tools` also refuses PowerShell and Monitor for every role and Bash for `doctor`: their commands run beside the shell gate, which judges only Bash. 2) The servers that `mcp` names come from the default branch's committed `.mcp.json`, like the team's section, so that a checked-out branch cannot give the First mate another server under the same name. 3) The shell hook allows outright what the First mate may run, as it does for a Task: in the real run a personal hook had rewritten `gh run view` to `rtk gh run view`, and Claude Code then refused it. Is that all right?
