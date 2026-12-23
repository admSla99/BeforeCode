---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:24:06Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: plan.md#AC-2
options: [Keep it, Remove it and follow plan.md as written]
recommended: Keep it
---

Second deviation from plan.md, with the one about patterns: a word whose first part holds a variable or a substitution, such as rm -rf "/$DIR" or /$(ls)/x, is a path again, as on main. The rule of the plan takes it for text, but with DIR unset it is rm -rf /. The price: a text such as /${id} stays refused. Keep this?
