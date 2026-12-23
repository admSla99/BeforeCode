---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:38:45Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: plan.md#AC-12
options: ['Yes, keep it in this pull request', 'No, move it to an issue of its own']
recommended: Yes, keep it in this pull request
---

The plan puts any change to what the shell gate refuses out of scope, but AC-12 could not be met without one. The Change review and the plan check found lines that the lexer reads differently from bash, such as a quote in a comment that hides the next line, and the hook now allows outright what the First mate may run. The pull request closes these gaps in internal/shellgate, so the gate also refuses a few such lines to a Task. Is that all right?
