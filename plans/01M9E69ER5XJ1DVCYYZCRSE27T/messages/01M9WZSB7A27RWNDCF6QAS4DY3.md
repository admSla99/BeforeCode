---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:55:32Z
agent: claude-code
to: [188631245+admSla99@users.noreply.github.com]
ref: plan.md#AC-5
---

T-2 departs from plan.md in two small ways. (1) The Linux build of bfc is in scripts/demo/record.sh, not setup.sh: setup.sh runs inside the VHS container, which has no Go, so record.sh builds bfc on the host and mounts it. (2) scripts/demo/Dockerfile adds git to the VHS image (ghcr.io/charmbracelet/vhs:v2.0.0 has none), and setup.sh takes submit and approve on the fictional demo plans inside that container. One command, scripts/demo/record.sh, still regenerates everything, as AC-5 asks. Is this fine?
