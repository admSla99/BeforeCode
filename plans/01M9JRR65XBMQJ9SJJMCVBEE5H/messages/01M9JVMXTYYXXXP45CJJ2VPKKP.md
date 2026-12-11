---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T15:30:48Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: intent.md
options: ['The release job smoke-tests each Desktop archive: unpack, check the bundled bfc version equals the tag, start the app headless', The release job only checks the bundled bfc version equals the tag; starting the app and reviewing a plan is a manual check, An install-script test against a fake release (like internal/install) plus a manual check of the first release]
recommended: The release job only checks the bundled bfc version equals the tag; starting the app and reviewing a plan is a manual check
---

How is "someone with neither bfc nor Go installed downloads it, starts the app and reviews a plan" verified?
