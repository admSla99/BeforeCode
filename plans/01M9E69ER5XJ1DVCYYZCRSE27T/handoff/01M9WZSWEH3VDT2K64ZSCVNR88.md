---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:55:49Z
agent: claude-code
task: T-2
done: true
---

Demo recording: scripts/demo/record.sh regenerates docs/assets/demo.gif and five screenshots with VHS in Docker.

## Changed
- scripts/demo/record.sh: builds bfc for linux/<docker arch> with CGO_ENABLED=0 into a temp dir, builds scripts/demo/Dockerfile (ghcr.io/charmbracelet/vhs:v2.0.0 plus git), runs setup.sh and every scripts/demo/*.tape inside it. Handles Git Bash paths (pwd -W, MSYS_NO_PATHCONV) and runs as the caller's uid on Linux.
- scripts/demo/setup.sh <dir>: bare remote plus a "shop" clone, required_approvals 0, check.run manual; plans: Payments via Stripe (in-progress, T-1 completed by Tom with a Handoff, T-2 claimed), Rate-limit the public API (approved), Export invoices as PDF (in-review), Dark mode for the shop (draft, Grill round 1 answered, one open Question in round 2), Search across orders (draft). Gates run there on the fictional plans, outside any agent.
- scripts/demo/demo.tape: Inbox, tab to plan list, Payments via Stripe plan.md and intent.md, tasks tab, Handoff of T-1, back; 900x600 at 16px (about 87x26), 23.5 s, 487 KB.
- scripts/demo/screenshots.tape: docs/assets/screenshot-{inbox,plans,plan,tasks,grill}.png.
- scripts/demo/README.md: the command and how it works.
- Commit: scripts/demo: record the demo GIF and screenshots with VHS.

## Acceptance criteria
- AC-5: covered; record.sh ran three times from this checkout and regenerated every asset; GIF 487 KB, shows plan list, plan detail and the tasks tab.
- AC-6: covered; only Jana and Tom at example.com (grep for other addresses finds none).

## Tests
- bash scripts/demo/record.sh on Windows with Docker Desktop: pass. Looked at frames of the GIF and at the screenshots. No Go code changed.

## Left
none. T-4 embeds docs/assets/demo.gif and the screenshot-*.png in the README.

## Questions
- 01M9WZSB7A27RWNDCF6QAS4DY3 to the author: the Linux build sits in record.sh, not setup.sh (setup runs in the container without Go), and the Dockerfile adds git to the VHS image.
