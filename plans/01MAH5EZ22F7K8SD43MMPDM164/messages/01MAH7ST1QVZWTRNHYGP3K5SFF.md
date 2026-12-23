---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:40:24Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: plan.md#AC-2
options: [Keep it, Remove it and follow plan.md as written]
recommended: Keep it
---

Deviation from plan.md: AC-1 asks that a CSS comment runs, and the plan does not say what a pattern of the shell is, so rm -rf /* would run. The pull request (#315) also takes for a path: a first part that is a pattern (*, ?, [..], {a,b}) for a known system directory, or on Linux and macOS for a name in /; the root as /. and /./x; and the mounts /:/mnt and /etc:/mnt. The /* or /** of a comment is no path when it is the first word of its command and a later word ends with */. A comment behind other words of its line stays refused, as on main. Keep this?
