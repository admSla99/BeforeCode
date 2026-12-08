---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:49:53Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: plan.md#AC-5
---

Deviation, recorded for review: heading anchors in the Desktop app use desktop/frontend/src/lib/slug.ts, a port of core.Headings' slug rule, instead of the github-slugger package. github-slugger strips a different set of characters (symbols, some Unicode categories) and would drift from core.Headings, which Messages use as plan.md#<anchor>. A shared fixture (anchors.fixture.json) is checked by a Go test in internal/core and by the frontend test, so the two cannot drift. No reply is needed unless you want github-slugger anyway.
