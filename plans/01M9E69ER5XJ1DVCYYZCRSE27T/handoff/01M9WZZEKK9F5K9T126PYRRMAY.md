---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:58:52Z
agent: claude-code
task: T-4
done: true
---

README rewritten: logo, tagline, badges, demo GIF, why, Mermaid flow, five-command quick start, screenshots, docs, contributing, license.

## Changed
- README.md: centred <picture> logo (logo-dark.svg for prefers-color-scheme: dark), tagline "Plan before code: a terminal app where your team writes, grills, approves and shares plans for AI coding agents, stored in Git.", badges (ci.yml workflow, shields release, license, go-mod Go version), demo GIF, one-line status, "Why BeforeCode" (4 points), "How it works" (Mermaid flowchart LR: Intent, Grill, plan.md, review and approval with a changes-requested loop, implementation with Claim and Handoff, plan check, Done), "Quick start" (install, bfc init, bfc setup claude, bfc new, bfc; Windows one-liner below), screenshot table (plans, Grill, tasks, Inbox), Documentation (guide, Desktop app, CONTEXT, design and ADRs), Contributing (CONTRIBUTING, CODE_OF_CONDUCT, SECURITY, CLAUDE.md), License.
- docs/guide.md: shows screenshot-plan.png under "Start using BeforeCode".
- Commit: docs: rewrite the README around the logo, the demo and a quick start.

## Acceptance criteria
- AC-1: covered; all four badge URLs answer 200 (CI passing, release v0.6.0, Apache-2.0, Go 1.27.0) and every image path exists. Check on GitHub after the push.
- AC-2: covered; the Mermaid block rendered as a diagram with mermaid 11 in headless Chrome (node "done" renamed "finished" to avoid keywords).
- AC-3: covered; five commands, each exists in bfc --help. Note: plan.md says v0.4.0, the latest release is v0.6.0; these commands exist in both.
- AC-4: README links to docs/guide.md in the quick start and the Documentation list.

## Tests
- Badge URLs with curl, local links checked by a script, Mermaid rendered in Chrome. No Go code changed.

## Left
- CODE_OF_CONDUCT.md and SECURITY.md are linked from the README and come in T-5.

## Questions
none
